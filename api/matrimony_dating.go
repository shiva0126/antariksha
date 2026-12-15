package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Dating-style discovery for a marriage-minded audience (see
// reports/Dating style matrimony discovery.md): a like-back is a match, a
// small set of daily picks with reasons, a free "likes you" list, interests
// that expire unanswered, and safety in place of a paywall. Everything is
// free: no paid likes, boosts, reveals or horoscope reports.

// matrimonyMinAge is the matrimony floor for everyone: the legal marriage age
// for men, applied to all so the rule is simple and never lets a profile be
// shown for a marriage that could not lawfully take place. The wider
// community stays 18+.
const matrimonyMinAge = 21

// openMatchLimit: with this many matches waiting on your reply, new likes
// pause until you answer some (Hinge's "your turn" limit).
const openMatchLimit = 8

var consentPurposes = map[string]bool{"publish": true, "intent": true, "community_details": true, "horoscope": true, "photos": true}

const consentNotice = "matrimony-consents-v1"

// recordConsents stores each purpose separately; a purpose set to false is
// withdrawn (kept as a record of when).
func recordConsents(ctx context.Context, tx pgx.Tx, id string, c map[string]bool) error {
	for purpose, given := range c {
		var err error
		if given {
			_, err = tx.Exec(ctx, `INSERT INTO matrimony_consents(account_id,purpose,notice_version) VALUES($1,$2,$3) ON CONFLICT(account_id,purpose) DO UPDATE SET given_at=CASE WHEN matrimony_consents.withdrawn_at IS NULL THEN matrimony_consents.given_at ELSE now() END,notice_version=$3,withdrawn_at=NULL`, id, purpose, consentNotice)
		} else {
			_, err = tx.Exec(ctx, `UPDATE matrimony_consents SET withdrawn_at=now() WHERE account_id=$1 AND purpose=$2 AND withdrawn_at IS NULL`, id, purpose)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) adultMatrimony(w http.ResponseWriter, r *http.Request, id string) bool {
	var ok bool
	err := s.membersDB().QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM member_settings WHERE account_id=$1 AND community AND birth_date <= CURRENT_DATE - make_interval(years => $2))`, id, matrimonyMinAge).Scan(&ok)
	if err != nil || !ok {
		problem(w, 403, fmt.Errorf("matrimony is for members aged %d and over; enable community with your date of birth first", matrimonyMinAge))
		return false
	}
	return true
}

func (s *Server) matrimonyDatingRoutes() {
	s.memberRoute("GET /api/matrimony/consents", s.matrimonyConsents)
	s.memberRoute("GET /api/matrimony/likes", s.matrimonyLikes)
	s.memberRoute("GET /api/matrimony/picks", s.matrimonyPicks)
	s.mux.HandleFunc("GET /api/grievance", s.grievanceContact)
	s.memberRoute("PUT /api/matrimony/feedback", s.matrimonyFeedback)
	s.memberRoute("GET /api/admin/matrimony-stats", s.matrimonyStats)
}

func (s *Server) matrimonyConsents(w http.ResponseWriter, r *http.Request, id string) {
	s.memberRows(w, r, `SELECT purpose,notice_version,given_at,withdrawn_at FROM matrimony_consents WHERE account_id=$1 ORDER BY purpose`, id)
}

// contactRules are a member's limits on who may send them interests.
type contactRules struct {
	VerifiedOnly  bool `json:"verified_only"`  // photo-reviewed or phone-verified senders only
	HoroscopeOnly bool `json:"horoscope_only"` // senders who share horoscope matching
}

// sendInterest likes a profile. A like on someone who already liked you is a
// match at once; like-backs don't count against the daily budget.
func (s *Server) sendInterest(w http.ResponseWriter, r *http.Request, id, target, note string) {
	ctx := r.Context()
	tx, err := s.membersDB().Begin(ctx)
	if err != nil {
		problem(w, 500, fmt.Errorf("interest could not be sent"))
		return
	}
	defer tx.Rollback(ctx)
	var visible bool
	if tx.QueryRow(ctx, `SELECT matrimony_visible($1,$2)`, target, id).Scan(&visible) != nil || !visible {
		problem(w, 404, fmt.Errorf("item unavailable or permission denied"))
		return
	}
	var theirs string
	_ = tx.QueryRow(ctx, `SELECT status FROM matrimony_interests WHERE sender=$1 AND recipient=$2 AND (status<>'pending' OR expires_at>now()) FOR UPDATE`, target, id).Scan(&theirs)
	switch theirs {
	case "accepted":
		writeJSON(w, 200, map[string]any{"ok": true, "matched": true})
		return
	case "pending":
		if _, err = tx.Exec(ctx, `UPDATE matrimony_interests SET status='accepted',responded_at=now() WHERE sender=$1 AND recipient=$2`, target, id); err == nil {
			err = tx.Commit(ctx)
		}
		if err != nil {
			problem(w, 500, fmt.Errorf("interest could not be sent"))
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "matched": true})
		return
	}
	// The recipient's own rules on who may send interests.
	var rulesRaw []byte
	var senderVerified, senderHoro bool
	_ = tx.QueryRow(ctx, `SELECT t.contact_rules, (me.verified_at IS NOT NULL OR EXISTS(SELECT 1 FROM member_phone ph WHERE ph.account_id=$1 AND ph.verified)), me.horoscope_visible
 FROM matrimony_profiles t, matrimony_profiles me WHERE t.account_id=$2 AND me.account_id=$1`, id, target).Scan(&rulesRaw, &senderVerified, &senderHoro)
	var rules contactRules
	_ = json.Unmarshal(rulesRaw, &rules)
	switch {
	case rules.VerifiedOnly && !senderVerified:
		problem(w, 403, fmt.Errorf("this member accepts interests only from verified members; get your photos reviewed in My matrimony profile"))
		return
	case rules.HoroscopeOnly && !senderHoro:
		problem(w, 403, fmt.Errorf("this member accepts interests only from members who share horoscope matching"))
		return
	}
	// A daily budget limits mass messaging; real interest is individual.
	var sent, waiting int
	if tx.QueryRow(ctx, `SELECT count(*) FROM matrimony_interests WHERE sender=$1 AND created_at>now()-interval '1 day'`, id).Scan(&sent) != nil || sent >= dailyInterestLimit {
		problem(w, 429, fmt.Errorf("you can send %d interests a day; please try again tomorrow", dailyInterestLimit))
		return
	}
	// Matches waiting on your reply: accepted, and either silent or with the
	// other person's message last.
	_ = tx.QueryRow(ctx, `SELECT count(*) FROM matrimony_interests i, LATERAL (SELECT CASE WHEN i.sender=$1 THEN i.recipient ELSE i.sender END peer) p
 WHERE i.status='accepted' AND (i.sender=$1 OR i.recipient=$1) AND NOT member_blocked($1,p.peer)
 AND COALESCE((SELECT m.sender FROM member_messages m WHERE (m.sender=$1 AND m.recipient=p.peer) OR (m.sender=p.peer AND m.recipient=$1) ORDER BY m.id DESC LIMIT 1),p.peer)=p.peer`, id).Scan(&waiting)
	if waiting >= openMatchLimit {
		problem(w, 429, fmt.Errorf("%d matches are waiting for your reply; answer or unmatch some before liking more", waiting))
		return
	}
	tag, err := tx.Exec(ctx, `INSERT INTO matrimony_interests(sender,recipient,note) VALUES($1,$2,$3)
 ON CONFLICT(sender,recipient) DO UPDATE SET
  status=CASE WHEN matrimony_interests.status='expired' OR (matrimony_interests.status='pending' AND matrimony_interests.expires_at<=now()) THEN 'pending' ELSE matrimony_interests.status END,
  note=CASE WHEN matrimony_interests.status IN ('expired','pending') THEN EXCLUDED.note ELSE matrimony_interests.note END,
  created_at=CASE WHEN matrimony_interests.status='expired' OR matrimony_interests.expires_at<=now() THEN now() ELSE matrimony_interests.created_at END,
  expires_at=CASE WHEN matrimony_interests.status='expired' OR matrimony_interests.expires_at<=now() THEN now()+INTERVAL '30 days' ELSE matrimony_interests.expires_at END`, id, target, note)
	if err != nil || tag.RowsAffected() == 0 || tx.Commit(ctx) != nil {
		problem(w, 400, fmt.Errorf("request could not be saved"))
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "matched": false})
}

// cautionWords mark messages that ask for money, payments or a move off the
// app: the commonest openings of matrimony fraud (MHA advisory, Dec 2025).
var cautionWords = regexp.MustCompile(`(?i)\b(upi|gpay|google ?pay|paytm|phone ?pe|bank|ifsc|account number|crypto|bitcoin|usdt|invest(ment)?|trading|customs|airport|parcel|gift|courier|western union|money|loan|transfer|whatsapp|telegram|otp|visa fee|rupees|rs\.?|₹|\$)`)

func (s *Server) chatMessages(w http.ResponseWriter, r *http.Request, id, peer string) {
	rows, err := s.membersDB().Query(r.Context(), `SELECT * FROM (SELECT id,body,created_at,sender=$1 mine,read_at FROM member_messages WHERE (sender=$1 AND recipient=$2) OR (sender=$2 AND recipient=$1) ORDER BY id DESC LIMIT 100) recent ORDER BY id`, id, peer)
	if err != nil {
		problem(w, 500, fmt.Errorf("messages unavailable"))
		return
	}
	defer rows.Close()
	type msg struct {
		ID      int64      `json:"id"`
		Body    string     `json:"body"`
		At      time.Time  `json:"created_at"`
		Mine    bool       `json:"mine"`
		ReadAt  *time.Time `json:"read_at"`
		Caution bool       `json:"caution"`
	}
	out := []msg{}
	for rows.Next() {
		var m msg
		if rows.Scan(&m.ID, &m.Body, &m.At, &m.Mine, &m.ReadAt) == nil {
			m.Caution = !m.Mine && cautionWords.MatchString(m.Body)
			out = append(out, m)
		}
	}
	writeJSON(w, 200, out)
}

// matrimonyLikes is everyone who likes you and is waiting for an answer,
// most compatible first. Free, and never used to rank anyone.
func (s *Server) matrimonyLikes(w http.ResponseWriter, r *http.Request, id string) {
	if !s.adultMatrimony(w, r, id) {
		return
	}
	all, myHoro, needs, err := s.loadCandidates(r.Context(), id, id)
	if err != nil {
		problem(w, 500, fmt.Errorf("likes unavailable"))
		return
	}
	notes := map[string]string{}
	expires := map[string]time.Time{}
	rows, err := s.membersDB().Query(r.Context(), `SELECT sender,note,expires_at FROM matrimony_interests WHERE recipient=$1 AND status='pending' AND expires_at>now()`, id)
	if err == nil {
		for rows.Next() {
			var k, n string
			var e time.Time
			if rows.Scan(&k, &n, &e) == nil {
				notes[k], expires[k] = n, e
			}
		}
		rows.Close()
	}
	type like struct {
		candidate
		Note    string    `json:"note"`
		Expires time.Time `json:"expires_at"`
	}
	out := []like{}
	for _, c := range all {
		if e, ok := expires[c.ID]; ok {
			out = append(out, like{c, notes[c.ID], e})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	writeJSON(w, 200, map[string]any{"items": out, "horoscope_enabled": myHoro, "needs_profile": needs})
}

// ---- daily picks -------------------------------------------------------------

const picksPerDay = 8

// exposureCap keeps any one profile from filling everyone's picks on a day:
// balance attention instead of rewarding popularity.
const exposureCap = 20

// choosePicks takes the best-scoring open candidates, keeping the last two
// places for profiles ranked without the horoscope, so the kundali is never a
// hidden filter.
func choosePicks(all []candidate, exposure map[string]int) []candidate {
	var open []candidate
	for _, c := range all {
		if c.Saved == "skipped" || c.Interest != "" || exposure[c.ID] >= exposureCap {
			continue
		}
		open = append(open, c)
	}
	sort.SliceStable(open, func(i, j int) bool { return open[i].score > open[j].score })
	byScore := picksPerDay - 2
	var picks []candidate
	taken := map[string]bool{}
	for _, c := range open {
		if len(picks) == byScore {
			break
		}
		picks, taken[c.ID] = append(picks, c), true
	}
	rest := []candidate{}
	for _, c := range open {
		if !taken[c.ID] {
			rest = append(rest, c)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool { return rest[i].nonAstro > rest[j].nonAstro })
	for _, c := range rest {
		if len(picks) == picksPerDay {
			break
		}
		c.pickSource = "beyond_horoscope"
		picks = append(picks, c)
	}
	return picks
}

// ensurePicks writes today's picks for owner if they are not there yet.
func (s *Server) ensurePicks(ctx context.Context, owner string) error {
	day := time.Now().In(istZone).Format("2006-01-02")
	var n int
	if err := s.membersDB().QueryRow(ctx, `SELECT count(*) FROM matrimony_daily_picks WHERE owner=$1 AND day=$2`, owner, day).Scan(&n); err != nil || n > 0 {
		return err
	}
	all, _, needs, err := s.loadCandidates(ctx, owner, owner)
	if err != nil || needs {
		return err
	}
	exposure := map[string]int{}
	rows, err := s.membersDB().Query(ctx, `SELECT candidate,count(*) FROM matrimony_daily_picks WHERE day=$1 GROUP BY candidate`, day)
	if err == nil {
		for rows.Next() {
			var c string
			var k int
			if rows.Scan(&c, &k) == nil {
				exposure[c] = k
			}
		}
		rows.Close()
	}
	picks := choosePicks(all, exposure)
	// Up to two profiles a family helper suggested go first, labelled.
	fam := map[string]bool{}
	if rows, err := s.membersDB().Query(ctx, `SELECT DISTINCT candidate FROM matrimony_shortlist WHERE owner=$1 AND delegate_allowed(owner,delegate)`, owner); err == nil {
		for rows.Next() {
			var c string
			if rows.Scan(&c) == nil {
				fam[c] = true
			}
		}
		rows.Close()
	}
	var family []candidate
	for _, c := range all {
		if fam[c.ID] && c.Interest == "" && c.Saved != "skipped" && len(family) < 2 {
			c.pickSource = "family"
			family = append(family, c)
		}
	}
	if len(family) > 0 {
		rest := picks[:0:0]
		for _, c := range picks {
			if !fam[c.ID] {
				rest = append(rest, c)
			}
		}
		picks = append(family, rest...)
		if len(picks) > picksPerDay {
			picks = picks[:picksPerDay]
		}
	}
	tx, err := s.membersDB().Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for i, c := range picks {
		src := c.pickSource
		if src == "" {
			src = "compatibility"
		}
		if _, err = tx.Exec(ctx, `INSERT INTO matrimony_daily_picks(owner,day,candidate,rank,source,reasons) VALUES($1,$2,$3,$4,$5,to_jsonb($6::text[])) ON CONFLICT DO NOTHING`, owner, day, c.ID, i, src, c.Reasons); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// matrimonyPicks is today's small set, in order, with each pick's current
// state (liked, matched, skipped) so the card stack can resume.
func (s *Server) matrimonyPicks(w http.ResponseWriter, r *http.Request, id string) {
	if !s.adultMatrimony(w, r, id) {
		return
	}
	ctx := r.Context()
	if err := s.ensurePicks(ctx, id); err != nil {
		s.logger.Error("daily picks", "error", err)
		problem(w, 500, fmt.Errorf("today's picks are unavailable"))
		return
	}
	all, myHoro, needs, err := s.loadCandidates(ctx, id, id)
	if err != nil {
		problem(w, 500, fmt.Errorf("today's picks are unavailable"))
		return
	}
	day := time.Now().In(istZone).Format("2006-01-02")
	rank := map[string]int{}
	source := map[string]string{}
	rows, err := s.membersDB().Query(ctx, `SELECT candidate,rank,source FROM matrimony_daily_picks WHERE owner=$1 AND day=$2`, id, day)
	if err == nil {
		for rows.Next() {
			var c, src string
			var k int
			if rows.Scan(&c, &k, &src) == nil {
				rank[c], source[c] = k, src
			}
		}
		rows.Close()
	}
	type pick struct {
		candidate
		Source string `json:"source"`
	}
	out := []pick{}
	for _, c := range all {
		if _, ok := rank[c.ID]; ok {
			out = append(out, pick{c, source[c.ID]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return rank[out[i].ID] < rank[out[j].ID] })
	tomorrow := time.Now().In(istZone).Truncate(24 * time.Hour).Add(24 * time.Hour)
	writeJSON(w, 200, map[string]any{"items": out, "day": day, "next_at": tomorrow, "horoscope_enabled": myHoro, "needs_profile": needs})
}

var istZone = func() *time.Location {
	z, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return time.FixedZone("IST", 5*3600+1800)
	}
	return z
}()

// matrimonyHousekeeping expires unanswered interests, prunes old picks and
// keeps creator IP records only for the account's life plus a year.
func (s *Server) matrimonyHousekeeping(ctx context.Context) error {
	db := s.membersDB()
	for _, q := range []string{
		`UPDATE matrimony_interests SET status='expired' WHERE status='pending' AND expires_at<=now()`,
		`DELETE FROM matrimony_daily_picks WHERE day < CURRENT_DATE - 14`,
		`UPDATE member_ip_log l SET account_deleted_at=now() WHERE account_deleted_at IS NULL AND NOT EXISTS(SELECT 1 FROM member_accounts a WHERE a.id=l.account_id)`,
		`DELETE FROM member_ip_log WHERE account_deleted_at < now() - INTERVAL '1 year'`,
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

// ---- reports and grievances -----------------------------------------------

// Report categories that hide the profile at once, pending review: the IT
// Rules (2026) give two hours to act on impersonation and intimate images.
var urgentReport = map[string]bool{"impersonation": true, "intimate_images": true, "underage": true}

var reportCategories = map[string]bool{"impersonation": true, "intimate_images": true, "harassment": true, "scam": true, "underage": true, "fake": true, "married": true, "other": true}

func (s *Server) reportMatrimony(w http.ResponseWriter, r *http.Request, id string) {
	var in struct {
		Reason   string `json:"reason"`
		Category string `json:"category"`
	}
	if !memberInput(w, r, &in) {
		return
	}
	if in.Category == "" {
		in.Category = "other"
	}
	if !reportCategories[in.Category] || len(in.Reason) > 1000 || (in.Category == "other" && strings.TrimSpace(in.Reason) == "") {
		problem(w, 400, fmt.Errorf("choose what happened; for 'other', describe it in up to 1000 characters"))
		return
	}
	subject := r.PathValue("subject")
	due := "7 days"
	if urgentReport[in.Category] {
		due = "2 hours"
	}
	// Anyone you can see, or were ever in contact with (also after an unmatch
	// or a block), can be reported.
	var reported string
	var reportID int64
	err := s.membersDB().QueryRow(r.Context(), `INSERT INTO matrimony_reports(reporter,subject,reason,category,due_at,auto_hidden)
 SELECT $1,$2,$3,$4,now()+$5::interval,$6 WHERE $2<>$1 AND (matrimony_visible($2,$1)
   OR EXISTS(SELECT 1 FROM matrimony_interests WHERE (sender=$1 AND recipient=$2) OR (sender=$2 AND recipient=$1))
   OR EXISTS(SELECT 1 FROM member_messages WHERE (sender=$1 AND recipient=$2) OR (sender=$2 AND recipient=$1)))
   AND NOT EXISTS(SELECT 1 FROM matrimony_reports WHERE reporter=$1 AND subject=$2 AND status='open')
 RETURNING subject,id`, id, subject, in.Reason, in.Category, due, urgentReport[in.Category]).Scan(&reported, &reportID)
	if err != nil {
		problem(w, 404, fmt.Errorf("item unavailable or permission denied"))
		return
	}
	if urgentReport[in.Category] {
		_, _ = s.membersDB().Exec(r.Context(), `UPDATE matrimony_profiles SET hidden=true WHERE account_id=$1`, reported)
		// Every moderator is alerted at once (email and phone).
		_, _ = s.membersDB().Exec(r.Context(), `INSERT INTO member_notifications(recipient,actor,kind,subject) SELECT id,id,'report',$1 FROM member_accounts WHERE role IN ('moderator','superadmin') AND NOT suspended ON CONFLICT DO NOTHING`, fmt.Sprint(reportID))
	}
	writeJSON(w, 200, map[string]any{"ok": true, "respond_within": due, "hidden_pending_review": urgentReport[in.Category]})
}

// grievanceContact is the Grievance Officer the IT Rules and the matrimonial
// site advisory require, from GRIEVANCE_NAME and GRIEVANCE_EMAIL.
func (s *Server) grievanceContact(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{
		"name":        envOr("GRIEVANCE_NAME", "Grievance Officer, Astrisk"),
		"email":       os.Getenv("GRIEVANCE_EMAIL"),
		"acknowledge": "within 24 hours",
		"resolve":     "within 7 days; reports of impersonation or intimate images are acted on within 2 hours",
		"cybercrime":  "Financial fraud: call 1930 or report at cybercrime.gov.in",
	})
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// queueDailyPicks prepares today's picks for every published profile and
// tells each member with at least one pick (email and phone, by their alert
// settings). It returns how many members were told.
func (s *Server) queueDailyPicks(ctx context.Context) (int, error) {
	rows, err := s.membersDB().Query(ctx, `SELECT p.account_id FROM matrimony_profiles p JOIN member_settings c ON c.account_id=p.account_id
 WHERE p.active AND NOT p.hidden AND c.community AND c.birth_date <= CURRENT_DATE - make_interval(years => $1)`, matrimonyMinAge)
	if err != nil {
		return 0, err
	}
	var owners []string
	for rows.Next() {
		var o string
		if rows.Scan(&o) == nil {
			owners = append(owners, o)
		}
	}
	rows.Close()
	day := time.Now().In(istZone).Format("2006-01-02")
	told := 0
	for _, o := range owners {
		if err := s.ensurePicks(ctx, o); err != nil {
			s.logger.Error("daily picks", "owner", o, "error", err)
			continue
		}
		tag, err := s.membersDB().Exec(ctx, `INSERT INTO member_notifications(recipient,actor,kind,subject)
 SELECT $1,$1,'picks',$2 WHERE EXISTS(SELECT 1 FROM matrimony_daily_picks WHERE owner=$1 AND day=$2::date) ON CONFLICT DO NOTHING`, o, day)
		if err == nil {
			told += int(tag.RowsAffected())
		}
	}
	return told, nil
}

// matrimonyFeedback records, privately, how a match is going.
func (s *Server) matrimonyFeedback(w http.ResponseWriter, r *http.Request, id string) {
	var in struct {
		Peer   string `json:"peer"`
		Rating string `json:"rating"`
	}
	if !memberInput(w, r, &in) {
		return
	}
	if in.Rating != "going_well" && in.Rating != "talking" && in.Rating != "not_right" {
		problem(w, 400, fmt.Errorf("rating must be going_well, talking or not_right"))
		return
	}
	s.memberExec(w, r, `INSERT INTO matrimony_feedback(account_id,peer,rating) SELECT $1,$2,$3
 WHERE EXISTS(SELECT 1 FROM matrimony_interests WHERE status IN ('accepted','declined') AND ((sender=$1 AND recipient=$2) OR (sender=$2 AND recipient=$1)))
 ON CONFLICT(account_id,peer) DO UPDATE SET rating=$3,created_at=now()`, id, in.Peer, in.Rating)
}

// matrimonyStats is how matrimony is doing over the last 30 days, judged by
// mutual conversations, for moderators and superadmins.
func (s *Server) matrimonyStats(w http.ResponseWriter, r *http.Request, id string) {
	if !s.isModerator(r, id) {
		problem(w, 403, fmt.Errorf("moderator access required"))
		return
	}
	s.memberRows(w, r, `SELECT
 (SELECT count(*) FROM matrimony_profiles WHERE active AND NOT hidden) published_profiles,
 (SELECT count(*) FROM matrimony_interests WHERE created_at > now()-interval '30 days') likes,
 (SELECT count(*) FROM matrimony_interests WHERE status='accepted' AND COALESCE(responded_at,created_at) > now()-interval '30 days') matches,
 (SELECT count(*) FROM matrimony_interests i WHERE i.status='accepted' AND COALESCE(i.responded_at,i.created_at) > now()-interval '30 days'
   AND EXISTS(SELECT 1 FROM member_messages m WHERE m.sender=i.sender AND m.recipient=i.recipient)
   AND EXISTS(SELECT 1 FROM member_messages m WHERE m.sender=i.recipient AND m.recipient=i.sender)) conversations,
 (SELECT count(DISTINCT owner) FROM matrimony_daily_picks WHERE day > CURRENT_DATE - 30) members_with_picks,
 (SELECT count(*) FROM matrimony_feedback WHERE rating='going_well' AND created_at > now()-interval '30 days') going_well,
 (SELECT count(*) FROM matrimony_feedback WHERE rating='talking' AND created_at > now()-interval '30 days') still_talking,
 (SELECT count(*) FROM matrimony_feedback WHERE rating='not_right' AND created_at > now()-interval '30 days') not_right,
 (SELECT count(*) FROM matrimony_reports WHERE status='open') open_reports,
 (SELECT count(*) FROM matrimony_reports WHERE status='open' AND due_at < now()) overdue_reports`)
}
