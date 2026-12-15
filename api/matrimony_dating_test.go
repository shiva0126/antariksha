package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The dating-style flow: 21+ matrimony, looking-for, a like-back is a match,
// likes-you, daily picks, read receipts and scam cautions, reports after an
// unmatch with urgent auto-hide, expiry of unanswered interests, consents and
// the public grievance contact.
func TestMatrimonyDatingFlow(t *testing.T) {
	dsn := os.Getenv("ACCOUNT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires isolated migrated database")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	s := NewServer(realEngine(t), PostgresCache{Pool: pool}, nil)
	type member struct {
		id, handle string
		cookie     *http.Cookie
	}
	request := func(u member, method, path string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, "http://example.com"+path, bytes.NewReader(raw))
		r.Header.Set("Origin", "http://example.com")
		r.Header.Set("Content-Type", "application/json")
		if u.cookie != nil {
			r.AddCookie(u.cookie)
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int) string {
		t.Helper()
		if w.Code != status {
			t.Fatalf("want %d got %d: %s", status, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	place := map[string]any{"name": "Bengaluru, Karnataka", "lat": 12.97, "lon": 77.59, "tz": "Asia/Kolkata"}
	profile := func(kind string, consents map[string]bool) map[string]any {
		return map[string]any{"active": true, "consents": consents, "details": map[string]any{"display_name": kind, "profile_kind": kind, "city": "Bengaluru", "min_age": 21, "max_age": 60}}
	}
	all := map[string]bool{"publish": true, "intent": true, "community_details": true, "horoscope": true, "photos": true}
	join := func(prefix, dob, tob, kind string) member {
		h := prefix + "_" + randomToken()[:8]
		w := request(member{}, "POST", "/api/auth/register", map[string]any{"handle": h, "name": prefix, "email": h + "@example.com", "password": "matrimony-dating-password", "birth_date": dob, "birth_time": tob, "consent": true, "birth_place": place})
		check(w, 201)
		u := member{handle: h, cookie: w.Result().Cookies()[0]}
		var me struct{ ID string }
		_ = json.Unmarshal(request(u, "GET", "/api/me", nil).Body.Bytes(), &me)
		u.id = me.ID
		t.Cleanup(func() { pool.Exec(ctx, `DELETE FROM member_accounts WHERE id=$1`, u.id) })
		check(request(u, "PUT", "/api/community/settings", map[string]any{"community": true, "birth_date": dob, "avatar": "sun", "interests": []string{"music"}}), 200)
		if kind != "" {
			check(request(u, "PUT", "/api/matrimony/me", profile(kind, all)), 200)
		}
		return u
	}
	groom := join("rohan", "1994-11-02", "06:40", "groom")
	bride := join("ananya", "1996-05-14", "10:15", "bride")
	groom2 := join("kiran", "1993-02-10", "14:20", "groom")
	groom3 := join("arjun", "1992-08-21", "09:05", "groom")
	bride2 := join("meera", "1997-03-03", "08:00", "bride")

	// 21+ for matrimony; the community itself stays 18+.
	young := join("dev", "2006-01-01", "10:00", "")
	check(request(young, "PUT", "/api/matrimony/me", profile("groom", all)), 403)
	// Publishing needs both the marriage-intent declaration and the publish
	// consent.
	check(request(bride2, "PUT", "/api/matrimony/me", profile("bride", map[string]bool{"publish": true})), 400)
	var consents int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM matrimony_consents WHERE account_id=$1 AND withdrawn_at IS NULL`, bride.id).Scan(&consents)
	if consents != 5 {
		t.Fatalf("consents %d", consents)
	}
	// IP of registration is kept.
	var ips int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM member_ip_log WHERE account_id=$1`, bride.id).Scan(&ips)
	if ips < 1 {
		t.Fatal("registration IP not recorded")
	}

	// Looking for: brides do not see brides.
	if body := check(request(bride, "GET", "/api/matrimony/discover", nil), 200); strings.Contains(body, bride2.id) || !strings.Contains(body, groom.id) {
		t.Fatalf("looking-for gate: %s", body[:min(400, len(body))])
	}

	// A like-back is a match at once.
	if body := check(request(bride, "POST", "/api/matrimony/interests", map[string]string{"action": "send", "target": groom.id, "note": "Hello"}), 200); !strings.Contains(body, `"matched":false`) {
		t.Fatal(body)
	}
	if body := check(request(groom, "POST", "/api/matrimony/interests", map[string]string{"action": "send", "target": bride.id}), 200); !strings.Contains(body, `"matched":true`) {
		t.Fatal(body)
	}
	var rows int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM matrimony_interests WHERE (sender=$1 AND recipient=$2) OR (sender=$2 AND recipient=$1)`, bride.id, groom.id).Scan(&rows)
	if rows != 1 {
		t.Fatalf("a like-back made %d interest rows", rows)
	}

	// Likes you: a pending like, with its note, free to see.
	check(request(groom2, "POST", "/api/matrimony/interests", map[string]string{"action": "send", "target": bride.id, "note": "Namaste"}), 200)
	if body := check(request(bride, "GET", "/api/matrimony/likes", nil), 200); !strings.Contains(body, groom2.id) || !strings.Contains(body, "Namaste") || strings.Contains(body, groom.id) {
		t.Fatalf("likes: %s", body[:min(400, len(body))])
	}

	// Daily picks: only open grooms for the bride (not her match, not the
	// groom waiting for her answer), and stable within the day.
	picks := check(request(bride, "GET", "/api/matrimony/picks", nil), 200)
	if !strings.Contains(picks, groom3.id) || strings.Contains(picks, groom.id) || strings.Contains(picks, groom2.id) || strings.Contains(picks, bride2.id) {
		t.Fatalf("picks: %s", picks[:min(600, len(picks))])
	}
	var stored int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM matrimony_daily_picks WHERE owner=$1`, bride.id).Scan(&stored)
	check(request(bride, "GET", "/api/matrimony/picks", nil), 200)
	var again int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM matrimony_daily_picks WHERE owner=$1`, bride.id).Scan(&again)
	if stored == 0 || again != stored {
		t.Fatalf("picks stored %d then %d", stored, again)
	}

	// Chat: unread counts, read receipts and a caution on money requests.
	check(request(groom, "POST", "/api/matrimony/messages/"+bride.id, map[string]string{"body": "Please send the customs fee by UPI"}), 200)
	if body := check(request(bride, "GET", "/api/matrimony/interests", nil), 200); !strings.Contains(body, `"unread":1`) {
		t.Fatalf("unread: %s", body)
	}
	if body := check(request(bride, "GET", "/api/matrimony/messages/"+groom.id, nil), 200); !strings.Contains(body, `"caution":true`) {
		t.Fatalf("caution: %s", body)
	}
	if body := check(request(groom, "GET", "/api/matrimony/messages/"+bride.id, nil), 200); strings.Contains(body, `"read_at":null`) || strings.Contains(body, `"caution":true`) {
		t.Fatalf("read receipt / own caution: %s", body)
	}

	// Reports work after an unmatch; impersonation hides the profile at once.
	check(request(bride, "POST", "/api/matrimony/interests", map[string]string{"action": "unmatch", "target": groom.id}), 200)
	if body := check(request(bride, "POST", "/api/matrimony/report/"+groom.id, map[string]string{"category": "impersonation", "reason": "Uses someone else's photos"}), 200); !strings.Contains(body, `"hidden_pending_review":true`) {
		t.Fatal(body)
	}
	var hidden bool
	_ = pool.QueryRow(ctx, `SELECT hidden FROM matrimony_profiles WHERE account_id=$1`, groom.id).Scan(&hidden)
	if !hidden {
		t.Fatal("impersonation report did not hide the profile")
	}
	check(request(bride, "POST", "/api/matrimony/report/"+groom3.id, map[string]string{"category": "bogus"}), 400)
	check(request(young, "POST", "/api/matrimony/report/"+groom3.id, map[string]string{"category": "scam"}), 404)

	// Unanswered interests expire; the sender may try again later.
	_, _ = pool.Exec(ctx, `UPDATE matrimony_interests SET expires_at=now()-interval '1 minute' WHERE sender=$1 AND recipient=$2`, groom2.id, bride.id)
	if err := s.matrimonyHousekeeping(ctx); err != nil {
		t.Fatal(err)
	}
	var status string
	_ = pool.QueryRow(ctx, `SELECT status FROM matrimony_interests WHERE sender=$1 AND recipient=$2`, groom2.id, bride.id).Scan(&status)
	if status != "expired" {
		t.Fatalf("status %s", status)
	}
	if body := check(request(bride, "GET", "/api/matrimony/likes", nil), 200); strings.Contains(body, groom2.id) {
		t.Fatal("expired like still listed")
	}
	check(request(groom2, "POST", "/api/matrimony/interests", map[string]string{"action": "send", "target": bride.id, "note": "Trying again"}), 200)
	_ = pool.QueryRow(ctx, `SELECT status FROM matrimony_interests WHERE sender=$1 AND recipient=$2`, groom2.id, bride.id).Scan(&status)
	if status != "pending" {
		t.Fatalf("re-sent status %s", status)
	}

	// Withdrawing the publish consent is recorded.
	withdrawn := map[string]bool{"publish": false, "intent": true, "community_details": true, "horoscope": true, "photos": true}
	p := profile("bride", withdrawn)
	p["active"] = false
	check(request(bride, "PUT", "/api/matrimony/me", p), 200)
	var w bool
	_ = pool.QueryRow(ctx, `SELECT withdrawn_at IS NOT NULL FROM matrimony_consents WHERE account_id=$1 AND purpose='publish'`, bride.id).Scan(&w)
	if !w {
		t.Fatal("withdrawal not recorded")
	}

	// Photo privacy: shown clearly only to matches; others get a blur.
	upload := func(u member) string {
		var buf bytes.Buffer
		mp := multipart.NewWriter(&buf)
		f, _ := mp.CreateFormFile("photo", "me.png")
		img := image.NewRGBA(image.Rect(0, 0, 64, 64))
		for y := 0; y < 64; y++ {
			for x := 0; x < 64; x++ {
				img.Set(x, y, color.RGBA{uint8(x * 4), uint8(y * 4), uint8((x * y) % 255), 255})
			}
		}
		_ = png.Encode(f, img)
		_ = mp.WriteField("consent", "true")
		_ = mp.Close()
		r := httptest.NewRequest("POST", "http://example.com/api/matrimony/photos", &buf)
		r.AddCookie(u.cookie)
		r.Header.Set("Origin", "http://example.com")
		r.Header.Set("Content-Type", mp.FormDataContentType())
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		var out struct{ ID string }
		_ = json.Unmarshal([]byte(check(w, 201)), &out)
		return out.ID
	}
	photo := upload(bride2)
	p2 := profile("bride", all)
	p2["photo_ids"], p2["photo_visibility"], p2["contact_rules"] = []string{photo}, "matched", map[string]bool{"verified_only": true}
	check(request(bride2, "PUT", "/api/matrimony/me", p2), 200)
	if w := request(groom3, "GET", "/api/matrimony/photos/"+photo, nil); w.Code != 200 || w.Header().Get("X-Photo-Blurred") != "1" {
		t.Fatalf("photo before a match: %d blurred=%q", w.Code, w.Header().Get("X-Photo-Blurred"))
	}
	if body := check(request(groom3, "GET", "/api/matrimony/discover", nil), 200); !strings.Contains(body, `"photos_blurred":true`) {
		t.Fatal("card does not say the photos are blurred")
	}
	// Who may send interests: verified members only.
	check(request(groom3, "POST", "/api/matrimony/interests", map[string]string{"action": "send", "target": bride2.id}), 403)
	// A matching photo on another account is flagged for moderators.
	upload(groom3)
	var flagged int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM matrimony_reports WHERE subject=$1 AND reporter IS NULL AND category='fake'`, groom3.id).Scan(&flagged)
	if flagged != 1 {
		t.Fatalf("duplicate photo flags %d", flagged)
	}
	// After a match the photo is clear.
	p2["contact_rules"] = map[string]bool{}
	check(request(bride2, "PUT", "/api/matrimony/me", p2), 200)
	check(request(groom3, "POST", "/api/matrimony/interests", map[string]string{"action": "send", "target": bride2.id}), 200)
	check(request(bride2, "POST", "/api/matrimony/interests", map[string]string{"action": "send", "target": groom3.id}), 200)
	if w := request(groom3, "GET", "/api/matrimony/photos/"+photo, nil); w.Code != 200 || w.Header().Get("X-Photo-Blurred") != "" {
		t.Fatalf("photo after a match: %d blurred=%q", w.Code, w.Header().Get("X-Photo-Blurred"))
	}

	// Community filter: a family name matches its sub-groups; "caste no bar"
	// profiles are included unless the search is strict.
	g3 := profile("groom", all)
	g3["details"].(map[string]any)["community"] = "Lingayat – Panchamasali"
	check(request(groom3, "PUT", "/api/matrimony/me", g3), 200)
	g2 := profile("groom", all)
	g2["details"].(map[string]any)["caste_no_bar"] = true
	check(request(groom2, "PUT", "/api/matrimony/me", g2), 200)
	body := check(request(bride2, "GET", "/api/matrimony/discover?community=lingayat", nil), 200)
	if !strings.Contains(body, groom3.id) || !strings.Contains(body, groom2.id) || strings.Contains(body, groom.id) {
		t.Fatalf("community filter: %s", body[:min(300, len(body))])
	}
	if body := check(request(bride2, "GET", "/api/matrimony/discover?community=lingayat&community_strict=1", nil), 200); strings.Contains(body, groom2.id) {
		t.Fatal("strict community filter kept a caste-no-bar profile")
	}

	// Private feedback on a match; stats are for moderators only.
	check(request(groom3, "PUT", "/api/matrimony/feedback", map[string]string{"peer": bride2.id, "rating": "going_well"}), 200)
	check(request(groom3, "PUT", "/api/matrimony/feedback", map[string]string{"peer": groom2.id, "rating": "going_well"}), 404)
	check(request(groom3, "GET", "/api/admin/matrimony-stats", nil), 403)

	// A nominee (DPDP s.14) is saved, validated and exported.
	check(request(bride2, "PUT", "/api/me/nominee", map[string]string{"name": "Asha", "email": "asha@example.com", "relation": "sister"}), 200)
	check(request(bride2, "PUT", "/api/me/nominee", map[string]string{"name": "", "email": "nope"}), 400)
	if body := check(request(bride2, "GET", "/api/me/export", nil), 200); !strings.Contains(body, "asha@example.com") {
		t.Fatal("nominee missing from the export")
	}

	// The grievance contact is public.
	if body := check(request(member{}, "GET", "/api/grievance", nil), 200); !strings.Contains(body, "2 hours") {
		t.Fatal(body)
	}
}
