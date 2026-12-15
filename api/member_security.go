package api

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func secureMemberCookie(r *http.Request) bool {
	return r.TLS != nil || os.Getenv("COOKIE_SECURE") == "true"
}
func (s *Server) securityRoutes() {
	s.memberRoute("GET /api/me/security", s.memberSecurity)
	s.memberRoute("POST /api/me/password", s.changePassword)
	s.memberRoute("GET /api/me/sessions", s.listSessions)
	s.memberRoute("POST /api/me/sessions/{session}/revoke", s.revokeSession)
	s.memberRoute("GET /api/me/admin-totp", s.totpStatus)
	s.memberRoute("POST /api/me/admin-totp", s.manageTOTP)
	s.memberRoute("POST /api/me/recovery-key", s.recoveryKey)
	s.memberRoute("POST /api/me/logout-all", s.logoutAll)
	s.memberRoute("GET /api/me/export", s.exportMember)
	s.memberRoute("POST /api/me/phone/start", s.phoneStart)
	s.memberRoute("POST /api/me/phone/check", s.phoneCheck)
	s.mux.Handle("POST /api/auth/recover", s.limit(s.accountGuard(s.recoverMember), 5))
}
func (s *Server) memberSecurity(w http.ResponseWriter, r *http.Request, id string) {
	var sessions int
	var recovery, verified bool
	_ = s.membersDB().QueryRow(r.Context(), `SELECT count(*) FROM member_sessions WHERE account_id=$1 AND expires_at>now()`, id).Scan(&sessions)
	_ = s.membersDB().QueryRow(r.Context(), `SELECT recovery_hash IS NOT NULL FROM member_accounts WHERE id=$1`, id).Scan(&recovery)
	_ = s.membersDB().QueryRow(r.Context(), `SELECT verified FROM member_phone WHERE account_id=$1`, id).Scan(&verified)
	var emailVerified bool
	_ = s.membersDB().QueryRow(r.Context(), `SELECT email_verified_at IS NOT NULL FROM member_accounts WHERE id=$1`, id).Scan(&emailVerified)
	writeJSON(w, 200, map[string]any{"sessions": sessions, "recovery_key_created": recovery, "phone_verified": verified, "phone_available": phoneReady(), "moderator": s.isModerator(r, id), "email_verified": emailVerified, "email_delivery_available": s.mailer != nil})
}
func (s *Server) passwordOK(r *http.Request, id, password string) bool {
	var hash string
	err := s.membersDB().QueryRow(r.Context(), `SELECT password_hash FROM member_accounts WHERE id=$1`, id).Scan(&hash)
	return err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
func (s *Server) recoveryKey(w http.ResponseWriter, r *http.Request, id string) {
	var in struct {
		Password string `json:"password"`
	}
	if !memberInput(w, r, &in) {
		return
	}
	if !s.passwordOK(r, id, in.Password) {
		problem(w, 401, fmt.Errorf("password required"))
		return
	}
	token := randomToken()
	_, err := s.membersDB().Exec(r.Context(), `UPDATE member_accounts SET recovery_hash=$1 WHERE id=$2`, sessionHash(token), id)
	if err != nil {
		problem(w, 500, fmt.Errorf("recovery unavailable"))
		return
	}
	writeJSON(w, 200, map[string]string{"recovery_key": token})
}
func (s *Server) recoverMember(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Handle   string `json:"handle"`
		Key      string `json:"key"`
		Password string `json:"password"`
	}
	if !memberInput(w, r, &in) {
		return
	}
	if len(in.Key) != 64 || len(in.Password) < 12 || len(in.Password) > 72 {
		problem(w, 400, fmt.Errorf("recovery key and 12–72 byte password required"))
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		problem(w, 500, fmt.Errorf("recovery unavailable"))
		return
	}
	tx, err := s.membersDB().Begin(r.Context())
	if err != nil {
		problem(w, 500, fmt.Errorf("recovery unavailable"))
		return
	}
	defer tx.Rollback(r.Context())
	var id string
	err = tx.QueryRow(r.Context(), `UPDATE member_accounts SET password_hash=$1,recovery_hash=NULL WHERE (lower(email)=$2 OR (email IS NULL AND handle=$2)) AND recovery_hash=$3 RETURNING id`, string(hash), strings.ToLower(strings.TrimSpace(in.Handle)), sessionHash(in.Key)).Scan(&id)
	if err != nil {
		problem(w, 401, fmt.Errorf("invalid recovery details"))
		return
	}
	_, err = tx.Exec(r.Context(), `DELETE FROM member_sessions WHERE account_id=$1`, id)
	if err == nil {
		_, err = tx.Exec(r.Context(), `DELETE FROM member_email_tokens WHERE account_id=$1`, id)
	}
	if err != nil || tx.Commit(r.Context()) != nil {
		problem(w, 500, fmt.Errorf("recovery unavailable"))
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
func (s *Server) logoutAll(w http.ResponseWriter, r *http.Request, id string) {
	s.memberExec(w, r, `DELETE FROM member_sessions WHERE account_id=$1`, id)
}
func (s *Server) exportMember(w http.ResponseWriter, r *http.Request, id string) {
	// Explicit allowlists exclude password hashes, tokens and other members' private messages.
	s.memberRows(w, r, `SELECT a.handle,a.email,a.birth_date,a.birth_time,a.profile,a.created_at,
 COALESCE((SELECT profiles FROM member_chart_store WHERE account_id=a.id),'[]') saved_charts,
 (SELECT profile FROM member_characters WHERE account_id=a.id) private_character,
 COALESCE((SELECT json_agg(json_build_object('id',d.id,'relationship',d.relationship,'details',d.details,'status',d.status,'created_at',d.created_at)) FROM matrimony_drafts d WHERE d.creator=a.id OR d.recipient=a.id),'[]') biodata_drafts,
 COALESCE((SELECT json_agg(json_build_object('id',p.id,'alt',p.alt,'published',p.published,'draft_id',p.draft_id)) FROM matrimony_photos p WHERE p.owner=a.id),'[]') matrimony_photos,
 COALESCE((SELECT json_agg(json_build_object('kind',n.kind,'created_at',n.created_at,'read_at',n.read_at,'dismissed',n.dismissed)) FROM member_notifications n WHERE n.recipient=a.id),'[]') notifications,
 COALESCE((SELECT json_agg(g) FROM matrimony_delegates g WHERE g.owner=a.id OR g.delegate=a.id),'[]') family_assistance_grants,
 COALESCE((SELECT json_agg(l) FROM matrimony_shortlist l WHERE l.owner=a.id OR l.delegate=a.id),'[]') family_shortlists,
 COALESCE((SELECT json_agg(json_build_object('purpose',k.purpose,'notice_version',k.notice_version,'given_at',k.given_at,'withdrawn_at',k.withdrawn_at)) FROM matrimony_consents k WHERE k.account_id=a.id),'[]') matrimony_consents,
 COALESCE((SELECT json_agg(json_build_object('to',i.recipient,'from',i.sender,'status',i.status,'note',CASE WHEN i.sender=a.id THEN i.note END,'created_at',i.created_at)) FROM matrimony_interests i WHERE i.sender=a.id OR i.recipient=a.id),'[]') matrimony_interests,
 COALESCE((SELECT json_agg(json_build_object('subject',r.subject,'category',r.category,'reason',r.reason,'status',r.status,'created_at',r.created_at)) FROM matrimony_reports r WHERE r.reporter=a.id),'[]') reports_made,
 COALESCE((SELECT json_agg(json_build_object('event',l.event,'ip',l.ip,'created_at',l.created_at)) FROM member_ip_log l WHERE l.account_id=a.id),'[]') account_ip_records,
 (SELECT to_jsonb(n)-'account_id' FROM member_nominees n WHERE n.account_id=a.id) nominee,
 (SELECT to_jsonb(s)-'account_id' FROM member_settings s WHERE s.account_id=a.id) settings,
 COALESCE((SELECT json_agg(json_build_object('id',p.id,'caption',p.caption,'audience',p.audience,'created_at',p.created_at)) FROM community_posts p WHERE p.owner=a.id),'[]') posts,
 COALESCE((SELECT json_agg(json_build_object('id',c.id,'body',c.body,'post_id',c.post_id)) FROM community_comments c WHERE c.owner=a.id),'[]') comments,
 COALESCE((SELECT json_agg(json_build_object('body',m.body,'created_at',m.created_at)) FROM member_messages m WHERE m.sender=a.id),'[]') sent_messages,
 (SELECT details FROM matrimony_profiles WHERE account_id=a.id) matrimony,
 COALESCE((SELECT json_agg(json_build_object('name',f.name,'people',(SELECT json_agg(json_build_object('name',p.name,'note',p.note)) FROM family_people p WHERE p.group_id=f.id))) FROM family_groups f WHERE f.owner=a.id),'[]') owned_families
 FROM member_accounts a WHERE a.id=$1`, id)
}

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

func phoneKey() []byte {
	key, _ := hex.DecodeString(os.Getenv("CONTACT_ENCRYPTION_KEY"))
	if len(key) != 32 {
		return nil
	}
	return key
}
func phoneReady() bool {
	return phoneKey() != nil && os.Getenv("TWILIO_ACCOUNT_SID") != "" && os.Getenv("TWILIO_AUTH_TOKEN") != "" && regexp.MustCompile(`^VA[0-9a-fA-F]{32}$`).MatchString(os.Getenv("TWILIO_VERIFY_SERVICE_SID"))
}
func phoneDigest(phone string) string {
	h := hmac.New(sha256.New, phoneKey())
	h.Write([]byte("phone-lookup:" + phone))
	return hex.EncodeToString(h.Sum(nil))
}
func encryptPhone(phone string) ([]byte, error) {
	b, err := aes.NewCipher(phoneKey())
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, []byte(phone), []byte("member-phone-v1")), nil
}
func decryptPhone(raw []byte) (string, error) {
	b, err := aes.NewCipher(phoneKey())
	if err != nil {
		return "", err
	}
	g, err := cipher.NewGCM(b)
	if err != nil || len(raw) < g.NonceSize() {
		return "", fmt.Errorf("invalid phone ciphertext")
	}
	plain, err := g.Open(nil, raw[:g.NonceSize()], raw[g.NonceSize():], []byte("member-phone-v1"))
	return string(plain), err
}
func verifyPhoneProvider(r *http.Request, path string, values url.Values) (string, error) {
	req, err := http.NewRequestWithContext(r.Context(), "POST", "https://verify.twilio.com/v2/Services/"+os.Getenv("TWILIO_VERIFY_SERVICE_SID")+"/"+path, strings.NewReader(values.Encode()))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(os.Getenv("TWILIO_ACCOUNT_SID"), os.Getenv("TWILIO_AUTH_TOKEN"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", fmt.Errorf("verification provider unavailable")
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return "", fmt.Errorf("verification provider rejected request")
	}
	var out struct {
		Status string `json:"status"`
	}
	err = json.NewDecoder(res.Body).Decode(&out)
	return out.Status, err
}
func (s *Server) phoneStart(w http.ResponseWriter, r *http.Request, id string) {
	if !phoneReady() {
		problem(w, 503, fmt.Errorf("SMS verification requires configured provider credentials and an encryption key"))
		return
	}
	var in struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
		Consent  bool   `json:"consent"`
	}
	if !memberInput(w, r, &in) {
		return
	}
	if !in.Consent || !phonePattern.MatchString(in.Phone) || !s.passwordOK(r, id, in.Password) {
		problem(w, 400, fmt.Errorf("international phone number, password and SMS consent required"))
		return
	}
	encrypted, err := encryptPhone(in.Phone)
	if err != nil {
		problem(w, 500, fmt.Errorf("phone encryption unavailable"))
		return
	}
	// Persist cooldown before contacting the paid provider, including failed attempts.
	budget, err := s.membersDB().Exec(r.Context(), `INSERT INTO member_sms_budget(account_id,day,sends) VALUES($1,CURRENT_DATE,1) ON CONFLICT(account_id,day) DO UPDATE SET sends=member_sms_budget.sends+1 WHERE member_sms_budget.sends<5`, id)
	if err != nil || budget.RowsAffected() != 1 {
		problem(w, 429, fmt.Errorf("daily SMS limit reached"))
		return
	}
	tag, err := s.membersDB().Exec(r.Context(), `INSERT INTO member_phone(account_id,phone_hash,ciphertext,sent_at) VALUES($1,$2,$3,now()) ON CONFLICT(account_id) DO UPDATE SET phone_hash=$2,ciphertext=$3,verified=false,attempts=0,sent_at=now() WHERE member_phone.sent_at<now()-interval '10 minutes'`, id, phoneDigest(in.Phone), encrypted)
	if err != nil || tag.RowsAffected() != 1 {
		problem(w, 429, fmt.Errorf("verification unavailable; wait 10 minutes before retrying"))
		return
	}
	status, err := verifyPhoneProvider(r, "Verifications", url.Values{"To": {in.Phone}, "Channel": {"sms"}})
	if err != nil || status != "pending" {
		problem(w, 502, fmt.Errorf("SMS could not be sent; check provider configuration"))
		return
	}
	writeJSON(w, 200, map[string]bool{"sent": true})
}
func (s *Server) phoneCheck(w http.ResponseWriter, r *http.Request, id string) {
	if !phoneReady() {
		problem(w, 503, fmt.Errorf("SMS verification unavailable"))
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	if !memberInput(w, r, &in) {
		return
	}
	if !regexp.MustCompile(`^[0-9]{4,10}$`).MatchString(in.Code) {
		problem(w, 400, fmt.Errorf("invalid code"))
		return
	}
	var raw []byte
	var digest string
	err := s.membersDB().QueryRow(r.Context(), `UPDATE member_phone SET attempts=attempts+1 WHERE account_id=$1 AND NOT verified AND attempts<5 AND sent_at>now()-interval '10 minutes' RETURNING ciphertext,phone_hash`, id).Scan(&raw, &digest)
	if err != nil {
		problem(w, 400, fmt.Errorf("verification expired or attempts exhausted"))
		return
	}
	phone, err := decryptPhone(raw)
	if err != nil {
		problem(w, 500, fmt.Errorf("phone unavailable"))
		return
	}
	status, err := verifyPhoneProvider(r, "VerificationCheck", url.Values{"To": {phone}, "Code": {in.Code}})
	if err != nil || status != "approved" {
		problem(w, 400, fmt.Errorf("code incorrect or expired"))
		return
	}
	s.memberExec(w, r, `UPDATE member_phone SET verified=true WHERE account_id=$1 AND phone_hash=$2 AND NOT verified`, id, digest)
}
