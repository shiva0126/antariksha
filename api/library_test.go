package api

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/example/panchang/corpus"
)

type libraryOut struct {
	Total    int              `json:"total"`
	Passages []LibraryPassage `json:"passages"`
	Books    []struct{ ID, Title string }
}

func libraryServer(t *testing.T) *Server {
	t.Helper()
	entries, _, err := corpus.Build(corpus.BuildOptions{RawDir: "../corpus/raw", AllowMissingRaw: true})
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(realEngine(t), NoCache{}, nil)
	s.SetLibrary(entries)
	if all, _ := s.libraryPassages(context.Background()); len(all) == 0 {
		t.Skip("book scans are not on disk")
	}
	return s
}

func getLibrary(t *testing.T, s *Server, q string) libraryOut {
	t.Helper()
	code, _, body := do(t, s, "GET", "/api/library?"+q, "")
	if code != 200 {
		t.Fatal(code, body)
	}
	var out libraryOut
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLibrarySearchesOnlyTheBooks(t *testing.T) {
	s := libraryServer(t)
	all := getLibrary(t, s, "")
	if all.Total < 100 || len(all.Passages) != 50 || len(all.Books) < 2 {
		t.Fatalf("total %d, page %d, books %v", all.Total, len(all.Passages), all.Books)
	}
	for _, p := range all.Passages {
		if p.Ref == "" || p.Verse == "" || strings.Contains(p.Verse, "[In plain words") {
			t.Fatalf("bad passage %+v", p)
		}
	}
	jup := getLibrary(t, s, "q=jupiter+10th")
	if jup.Total == 0 || !strings.Contains(strings.ToLower(jup.Passages[0].Title), "jupiter") {
		t.Fatalf("jupiter 10th: %+v", jup.Passages)
	}
	// A synonym: "marriage" finds 7th-house passages.
	if m := getLibrary(t, s, "q=marriage"); m.Total == 0 {
		t.Fatal("marriage found nothing")
	}
	samhita := getLibrary(t, s, "book=brihat-samhita-iyer-1884")
	for _, p := range samhita.Passages {
		if p.Book != "brihat-samhita-iyer-1884" || p.Topic != "transit" {
			t.Fatalf("book filter leaked %+v", p)
		}
	}
	if n := getLibrary(t, s, "q=zzzqqq"); n.Total != 0 {
		t.Fatal("nonsense matched")
	}
}

func TestLibraryForMyChart(t *testing.T) {
	s := libraryServer(t)
	mine := getLibrary(t, s, "mine=1&"+birthQ)
	all := getLibrary(t, s, "")
	if mine.Total == 0 || mine.Total >= all.Total {
		t.Fatalf("mine %d of %d", mine.Total, all.Total)
	}
	// Exactly one Moon-sign passage applies to a chart.
	moonSigns := 0
	for _, p := range mine.Passages {
		if strings.HasPrefix(p.Key, "moon_in_") && p.Topic == "graha_in_sign" {
			moonSigns++
		}
	}
	found := moonSigns == 1
	if !found {
		t.Fatalf("the Moon's sign passage is missing: %+v", mine.Passages)
	}
}
