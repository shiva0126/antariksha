package api

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/example/panchang/corpus"
	"github.com/example/panchang/engine"
)

// The library: the checked passages of the public-domain classics (Brihat
// Jataka, Brihat Samhita), searchable by word, book and topic, or filtered
// to the passages that apply to one chart. Only rows with rights
// public_domain are served; Astrisk's own interpretive entries are not
// book passages and never appear here.

type LibraryPassage struct {
	Title string `json:"title"`
	Book  string `json:"book"`  // source id, e.g. brihat-jataka-iyer-1885
	Work  string `json:"work"`  // "Brihat Jataka"
	Ref   string `json:"ref"`   // chapter.verse
	Verse string `json:"verse"` // the translation's own words
	Plain string `json:"plain"` // Astrisk's plain summary
	Topic string `json:"topic"`
	Key   string `json:"key"`
}

// libraryTopics are the doc types a member can filter by, in display order.
var libraryTopics = []string{engine.DocGrahaInHouse, engine.DocGrahaInSign, engine.DocYoga, engine.DocNakshatra, engine.DocDasha, engine.DocTransit, engine.DocDignity}

type libraryCache struct {
	mu      sync.Mutex
	entries []LibraryPassage
	loaded  time.Time
}

// SetLibrary fixes the passages (tests, and servers without a database).
func (s *Server) SetLibrary(entries []corpus.Entry) {
	s.lib.mu.Lock()
	defer s.lib.mu.Unlock()
	s.lib.entries, s.lib.loaded = libraryFrom(entries), time.Now().Add(100*365*24*time.Hour)
}

func libraryFrom(entries []corpus.Entry) []LibraryPassage {
	var out []LibraryPassage
	for _, e := range entries {
		if e.Rights != "public_domain" || e.Language != "" && e.Language != "en" {
			continue
		}
		out = append(out, toPassage(e.Title, e.Body, e.SourceID, e.Source, e.Ref, e.DocType, e.Key))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Book != out[j].Book {
			return out[i].Book < out[j].Book
		}
		return refLess(out[i].Ref, out[j].Ref)
	})
	return out
}

func toPassage(title, body, sourceID, source, ref, docType, key string) LibraryPassage {
	verse, plain := body, ""
	if i := strings.Index(body, "\n[In plain words: "); i >= 0 {
		verse, plain = body[:i], strings.TrimSuffix(strings.TrimPrefix(body[i:], "\n[In plain words: "), "]")
	}
	work := source
	if i := strings.Index(work, ", tr."); i >= 0 {
		work = work[:i]
	}
	work = strings.TrimPrefix(strings.TrimPrefix(work, "The "), "the ")
	work = strings.TrimSuffix(work, " of Varaha Mihira")
	if i := strings.Index(title, " — "); i >= 0 {
		title = title[:i]
	}
	return LibraryPassage{Title: title, Book: sourceID, Work: work, Ref: ref, Verse: strings.TrimSpace(verse), Plain: plain, Topic: docType, Key: key}
}

// refLess orders "8.12" before "13.2" before "104.4".
func refLess(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		x, ex := strconv.Atoi(pa[i])
		y, ey := strconv.Atoi(pb[i])
		if ex != nil || ey != nil {
			if pa[i] != pb[i] {
				return pa[i] < pb[i]
			}
			continue
		}
		if x != y {
			return x < y
		}
	}
	return len(pa) < len(pb)
}

// libraryPassages loads the book rows from the corpus table, refreshed
// every ten minutes.
func (s *Server) libraryPassages(ctx context.Context) ([]LibraryPassage, error) {
	s.lib.mu.Lock()
	defer s.lib.mu.Unlock()
	if time.Since(s.lib.loaded) < 10*time.Minute && s.lib.entries != nil {
		return s.lib.entries, nil
	}
	pc, ok := s.cache.(PostgresCache)
	if !ok {
		return nil, fmt.Errorf("the library is unavailable")
	}
	rows, err := pc.Pool.Query(ctx, `SELECT doc_type,key,COALESCE(title,''),body,source_id,source,ref FROM astro_corpus WHERE rights='public_domain' AND language='en'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var es []corpus.Entry
	for rows.Next() {
		e := corpus.Entry{Rights: "public_domain", Language: "en"}
		if err := rows.Scan(&e.DocType, &e.Key, &e.Title, &e.Body, &e.SourceID, &e.Source, &e.Ref); err != nil {
			return nil, err
		}
		es = append(es, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	s.lib.entries, s.lib.loaded = libraryFrom(es), time.Now()
	return s.lib.entries, nil
}

// librarySynonyms widen everyday words to the terms the passages use.
var librarySynonyms = map[string][]string{
	"marriage": {"7th", "wife", "husband", "venus"}, "married": {"7th", "wife"}, "wife": {"7th"}, "husband": {"7th"},
	"career": {"10th", "work"}, "job": {"10th"}, "work": {"10th"},
	"money": {"2nd", "11th", "wealth"}, "wealth": {"2nd", "11th"}, "children": {"5th", "sons", "son"},
	"mother": {"4th"}, "father": {"9th"}, "home": {"4th"}, "health": {"6th", "disease"},
	"sun": {"surya"}, "moon": {"chandra"}, "mars": {"kuja", "mangal"}, "mercury": {"budha"},
	"jupiter": {"guru"}, "venus": {"shukra"}, "saturn": {"shani", "sade"},
}

func libraryScore(p LibraryPassage, words []string) int {
	hay := strings.ToLower(p.Title + " " + p.Plain + " " + p.Verse + " " + p.Key)
	title := strings.ToLower(p.Title + " " + p.Key)
	score := 0
	for _, w := range words {
		hit := 0
		for _, v := range append([]string{w}, librarySynonyms[w]...) {
			switch {
			case strings.Contains(title, v):
				hit = max(hit, 3)
			case strings.Contains(hay, v):
				hit = max(hit, 1)
			}
		}
		if hit == 0 {
			return 0 // every word must match, directly or by a synonym
		}
		score += hit
	}
	return score
}

// library answers GET /api/library?q=&book=&topic=&mine=1&offset=
// (with birth parameters when mine=1).
func (s *Server) library(w http.ResponseWriter, r *http.Request) {
	all, err := s.libraryPassages(r.Context())
	if err != nil {
		problem(w, 503, err)
		return
	}
	q := r.URL.Query()
	book, topic := q.Get("book"), q.Get("topic")
	var mine map[string]bool
	if q.Get("mine") == "1" {
		in, err := s.chartInput(q)
		if err != nil {
			problem(w, 400, err)
			return
		}
		c, err := s.engine.BirthChart(in)
		if err != nil {
			problem(w, 400, err)
			return
		}
		f, err := engine.Facts(c, time.Now())
		if err != nil {
			problem(w, 500, err)
			return
		}
		mine = map[string]bool{}
		for _, k := range engine.CorpusKeys(f) {
			mine[k.DocType+":"+k.Key] = true
		}
	}
	text := strings.ToLower(strings.TrimSpace(q.Get("q")))
	if len(text) > 100 {
		problem(w, 400, fmt.Errorf("search text is too long"))
		return
	}
	words := strings.Fields(strings.NewReplacer(",", " ", ".", " ", "?", " ").Replace(text))
	type hit struct {
		p     LibraryPassage
		score int
	}
	var hits []hit
	books := map[string]string{}
	for _, p := range all {
		books[p.Book] = p.Work
		if (book != "" && p.Book != book) || (topic != "" && p.Topic != topic) || (mine != nil && !mine[p.Topic+":"+p.Key]) {
			continue
		}
		sc := 1
		if len(words) > 0 {
			if sc = libraryScore(p, words); sc == 0 {
				continue
			}
		}
		hits = append(hits, hit{p, sc})
	}
	if len(words) > 0 {
		sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	offset = max(0, min(offset, len(hits)))
	end := min(offset+50, len(hits))
	out := make([]LibraryPassage, 0, end-offset)
	for _, h := range hits[offset:end] {
		out = append(out, h.p)
	}
	type bookInfo struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	var bl []bookInfo
	for id, t := range books {
		bl = append(bl, bookInfo{id, t})
	}
	sort.Slice(bl, func(i, j int) bool { return bl[i].ID < bl[j].ID })
	writeJSON(w, 200, map[string]any{"total": len(hits), "offset": offset, "passages": out, "books": bl, "topics": libraryTopics})
}
