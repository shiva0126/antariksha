package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicPagesNeedNoSignIn(t *testing.T) {
	s := NewServer(realEngine(t), NoCache{}, nil)
	get := func(path string, want int) string {
		t.Helper()
		code, _, body := doHandler(t, s, path)
		if code != want {
			t.Fatalf("%s: %d %s", path, code, body[:min(200, len(body))])
		}
		return body
	}
	// A known date: Ganesh Chaturthi on 14 September 2026 (validated against Drik Panchang).
	day := get("/panchang/bengaluru/2026-09-14", 200)
	for _, want := range []string{"Bengaluru panchang", "Rahu kaal", "Ganesh Chaturthi", `rel="canonical"`, "Choghadiya"} {
		if !strings.Contains(day, want) {
			t.Errorf("day page lacks %q", want)
		}
	}
	get("/panchang/atlantis", 404)
	get("/panchang/bengaluru/not-a-date", 404)
	if idx := get("/panchang", 200); !strings.Contains(idx, "/panchang/mysuru") {
		t.Error("city index lacks Mysuru")
	}
	if r := get("/rashifal", 200); strings.Count(r, "Moon sign</h2>") != 12 {
		t.Errorf("rashifal has %d signs", strings.Count(r, "Moon sign</h2>"))
	}
	if sm := get("/sitemap.xml", 200); !strings.Contains(sm, "/panchang/udupi/") || !strings.Contains(sm, "/festivals/") {
		t.Error("sitemap incomplete")
	}
	if rb := get("/robots.txt", 200); !strings.Contains(rb, "Disallow: /api/") || !strings.Contains(rb, "Sitemap:") {
		t.Error(rb)
	}
}

// doHandler requests a path through the full handler, signed out.
func doHandler(t *testing.T, s *Server, path string) (int, map[string]any, string) {
	t.Helper()
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Code, nil, w.Body.String()
}

func TestPublicFestivalCalendar(t *testing.T) {
	s := NewServer(realEngine(t), NoCache{}, nil)
	code, _, body := doHandler(t, s, "/festivals/2026")
	if code != 200 || !strings.Contains(body, "Diwali") || !strings.Contains(body, "Ganesh Chaturthi") {
		t.Fatalf("%d %s", code, body[:min(400, len(body))])
	}
}

func TestPublicCalendarFeed(t *testing.T) {
	s := NewServer(realEngine(t), NoCache{}, nil)
	code, _, body := doHandler(t, s, "/calendar/mysuru.ics")
	if code != 200 || !strings.HasPrefix(body, "BEGIN:VCALENDAR") || !strings.Contains(body, "BEGIN:VEVENT") || !strings.Contains(body, "/panchang/mysuru/") {
		t.Fatalf("%d %s", code, body[:min(300, len(body))])
	}
	if code, _, _ := doHandler(t, s, "/calendar/atlantis.ics"); code != 404 {
		t.Fatal(code)
	}
}
