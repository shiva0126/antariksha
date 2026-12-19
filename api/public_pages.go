package api

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/example/panchang/engine"
)

// Public, crawlable pages: today's panchang per city, the festival calendar
// and a daily reading for each Moon sign. They are plain server-rendered
// HTML (no sign-in, no script), the entry points search engines and shared
// links lead to; each links into the app for a personal chart.

type publicCity struct {
	Slug, Name string
	Lat, Lon   float64
}

var publicCities = []publicCity{
	{"bengaluru", "Bengaluru", 12.9716, 77.5946}, {"mumbai", "Mumbai", 19.0760, 72.8777}, {"delhi", "Delhi", 28.6139, 77.2090},
	{"chennai", "Chennai", 13.0827, 80.2707}, {"hyderabad", "Hyderabad", 17.3850, 78.4867}, {"kolkata", "Kolkata", 22.5726, 88.3639},
	{"pune", "Pune", 18.5204, 73.8567}, {"ahmedabad", "Ahmedabad", 23.0225, 72.5714}, {"jaipur", "Jaipur", 26.9124, 75.7873},
	{"lucknow", "Lucknow", 26.8467, 80.9462}, {"varanasi", "Varanasi", 25.3176, 82.9739}, {"ujjain", "Ujjain", 23.1765, 75.7885},
	{"mysuru", "Mysuru", 12.2958, 76.6394}, {"mangaluru", "Mangaluru", 12.9141, 74.8560}, {"udupi", "Udupi", 13.3409, 74.7421},
	{"hubballi", "Hubballi", 15.3647, 75.1240}, {"belagavi", "Belagavi", 15.8497, 74.4977}, {"kalaburagi", "Kalaburagi", 17.3297, 76.8343},
	{"kochi", "Kochi", 9.9312, 76.2673}, {"thiruvananthapuram", "Thiruvananthapuram", 8.5241, 76.9366}, {"madurai", "Madurai", 9.9252, 78.1198},
	{"coimbatore", "Coimbatore", 11.0168, 76.9558}, {"visakhapatnam", "Visakhapatnam", 17.6868, 83.2185}, {"vijayawada", "Vijayawada", 16.5062, 80.6480},
	{"nagpur", "Nagpur", 21.1458, 79.0882}, {"indore", "Indore", 22.7196, 75.8577}, {"bhopal", "Bhopal", 23.2599, 77.4126},
	{"patna", "Patna", 25.5941, 85.1376}, {"bhubaneswar", "Bhubaneswar", 20.2961, 85.8245}, {"guwahati", "Guwahati", 26.1445, 91.7362},
	{"surat", "Surat", 21.1702, 72.8311}, {"chandigarh", "Chandigarh", 30.7333, 76.7794},
}

func cityBySlug(slug string) (publicCity, bool) {
	for _, c := range publicCities {
		if c.Slug == slug {
			return c, true
		}
	}
	return publicCity{}, false
}

var ist = func() *time.Location {
	z, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return time.FixedZone("IST", 5*3600+1800)
	}
	return z
}()

const publicOrigin = "https://astrisk.space"

var publicLayout = template.Must(template.New("layout").Funcs(template.FuncMap{"lower": strings.ToLower}).Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}} · Astrisk</title><meta name="description" content="{{.Description}}">
<link rel="canonical" href="{{.Canonical}}"><meta property="og:title" content="{{.Title}}"><meta property="og:description" content="{{.Description}}">
<meta property="og:url" content="{{.Canonical}}"><meta property="og:image" content="` + publicOrigin + `/icon-512.png"><meta property="og:type" content="website">
<link rel="icon" href="/astrisk.svg"><link rel="stylesheet" href="/legal/legal.css"></head><body><main>
<nav><a href="/">Astrisk</a><a href="/panchang">Panchang</a><a href="/rashifal">Rashifal</a><a href="/festivals/{{.Year}}">Festivals {{.Year}}</a></nav>
{{.Body}}
<div class="box"><p><b>Your own chart, free:</b> kundali, dashas, today's transits, horoscope matching and answers from the classical books. <a href="/">Open Astrisk →</a></p></div>
<p class="muted">Computed with the Swiss Ephemeris, Lahiri ayanamsa. For reflection, not certainty. <a href="/legal/privacy.html">Privacy</a> · <a href="/legal/terms.html">Terms</a> · <a href="/legal/disclaimer.html">Disclaimer</a></p>
</main></body></html>`))

type publicPage struct {
	Title, Description, Canonical string
	Year                          int
	Body                          template.HTML
}

func renderPublic(w http.ResponseWriter, p publicPage) {
	if p.Year == 0 {
		p.Year = time.Now().In(ist).Year()
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=900")
	_ = publicLayout.Execute(w, p)
}

func esc(s string) string { return template.HTMLEscapeString(s) }

func (s *Server) publicRoutes() {
	s.mux.HandleFunc("GET /panchang", s.publicPanchangIndex)
	s.mux.HandleFunc("GET /panchang/{city}", s.publicPanchang)
	s.mux.HandleFunc("GET /panchang/{city}/{date}", s.publicPanchang)
	s.mux.HandleFunc("GET /rashifal", s.publicRashifal)
	s.mux.HandleFunc("GET /festivals/{year}", s.publicFestivals)
	s.mux.HandleFunc("GET /sitemap.xml", s.sitemap)
	s.mux.HandleFunc("GET /robots.txt", robots)
	s.mux.HandleFunc("GET /calendar/{file}", s.publicCalendar)
}

func (s *Server) publicPanchangIndex(w http.ResponseWriter, r *http.Request) {
	today := time.Now().In(ist).Format("2 January 2006")
	var b strings.Builder
	fmt.Fprintf(&b, "<h1>Panchang today, %s</h1><p>Tithi, nakshatra, yoga, karana, sunrise, rahu kaal and choghadiya for your city.</p><ul>", esc(today))
	for _, c := range publicCities {
		fmt.Fprintf(&b, `<li><a href="/panchang/%s">%s panchang today</a></li>`, c.Slug, esc(c.Name))
	}
	b.WriteString("</ul>")
	renderPublic(w, publicPage{Title: "Panchang today for Indian cities", Description: "Today's panchang for " + today + ": tithi, nakshatra, rahu kaal and choghadiya for Indian cities.", Canonical: publicOrigin + "/panchang", Body: template.HTML(b.String())})
}

func (s *Server) publicPanchang(w http.ResponseWriter, r *http.Request) {
	c, ok := cityBySlug(r.PathValue("city"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	d := time.Now().In(ist)
	if v := r.PathValue("date"); v != "" {
		t, err := time.ParseInLocation("2006-01-02", v, ist)
		if err != nil || t.Year() < 1900 || t.Year() > 2100 {
			http.NotFound(w, r)
			return
		}
		d = t
	}
	day, err := s.get(r.Context(), time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, ist), engine.Location{Lat: c.Lat, Lon: c.Lon, TZ: "Asia/Kolkata"})
	if err != nil {
		http.Error(w, "panchang unavailable", http.StatusServiceUnavailable)
		return
	}
	date := d.Format("Monday, 2 January 2006")
	var b strings.Builder
	fmt.Fprintf(&b, `<h1>%s panchang, %s</h1>`, esc(c.Name), esc(date))
	if len(day.Festivals) > 0 {
		fmt.Fprintf(&b, `<p class="box"><b>Today:</b> %s</p>`, esc(strings.Join(day.Festivals, ", ")))
	}
	b.WriteString(`<table><tbody>`)
	row := func(k, v string) { fmt.Fprintf(&b, "<tr><th scope=\"row\">%s</th><td>%s</td></tr>", esc(k), esc(v)) }
	limb := func(l engine.Limb) string {
		if l.EndsAt == "" {
			return l.Name
		}
		return l.Name + " until " + l.EndsAt
	}
	row("Vaara", day.Vaara)
	row("Tithi", limb(day.Tithi)+" ("+day.Paksha+" paksha)")
	row("Lunar month", day.LunarMonth+" (amanta)")
	row("Nakshatra", limb(day.Nakshatra))
	row("Yoga", limb(day.Yoga))
	row("Karana", limb(day.Karana))
	row("Sunrise / sunset", day.Sunrise+" / "+day.Sunset)
	if day.Moonrise != "" {
		row("Moonrise / moonset", day.Moonrise+" / "+day.Moonset)
	}
	row("Rahu kaal", day.RahuKaal.Start+" – "+day.RahuKaal.End)
	row("Yamaganda", day.Yamaganda.Start+" – "+day.Yamaganda.End)
	row("Gulika kaal", day.Gulika.Start+" – "+day.Gulika.End)
	if day.Bhadra != nil {
		row("Bhadra (Vishti karana)", day.Bhadra.Start+" – "+day.Bhadra.End)
	}
	if day.Abhijit.Start != "" {
		row("Abhijit muhurta", day.Abhijit.Start+" – "+day.Abhijit.End)
	}
	b.WriteString(`</tbody></table>`)
	if len(day.Choghadiya) > 0 {
		b.WriteString(`<h2>Choghadiya</h2><ul>`)
		for _, ch := range day.Choghadiya {
			fmt.Fprintf(&b, "<li>%s: %s – %s</li>", esc(ch.Name), esc(ch.Start), esc(ch.End))
		}
		b.WriteString(`</ul>`)
	}
	prev, next := d.AddDate(0, 0, -1).Format("2006-01-02"), d.AddDate(0, 0, 1).Format("2006-01-02")
	fmt.Fprintf(&b, `<p><a href="/panchang/%s/%s">← Previous day</a> · <a href="/panchang/%s/%s">Next day →</a></p>`, c.Slug, prev, c.Slug, next)
	share := fmt.Sprintf("%s panchang %s: %s, %s nakshatra, rahu kaal %s–%s %s", c.Name, d.Format("2 Jan"), day.Tithi.Name, day.Nakshatra.Name, day.RahuKaal.Start, day.RahuKaal.End, canonicalFor(c.Slug, d))
	fmt.Fprintf(&b, `<p><a href="https://wa.me/?text=%s">Share on WhatsApp</a></p>`, template.URLQueryEscaper(share))
	fmt.Fprintf(&b, `<p><a href="webcal://astrisk.space/calendar/%s.ics">Add %s festivals to your calendar</a> (Google, Apple or Outlook; updates daily).</p>`, c.Slug, esc(c.Name))
	b.WriteString(`<p class="muted">Times are local (IST) for ` + esc(c.Name) + `. Other cities: <a href="/panchang">all cities</a>.</p>`)
	canonical := canonicalFor(c.Slug, d)
	renderPublic(w, publicPage{
		Title:       fmt.Sprintf("%s panchang %s: tithi, nakshatra, rahu kaal", c.Name, d.Format("2 January 2006")),
		Description: fmt.Sprintf("%s panchang for %s: %s, %s nakshatra, rahu kaal %s–%s, sunrise %s.", c.Name, date, day.Tithi.Name, day.Nakshatra.Name, day.RahuKaal.Start, day.RahuKaal.End, day.Sunrise),
		Canonical:   canonical, Year: d.Year(), Body: template.HTML(b.String()),
	})
}

// publicRashifal reads today's Moon transit for each Moon sign, from the
// natal Moon as Brihat Samhita 104 does, quoting the book's plain summary.
func (s *Server) publicRashifal(w http.ResponseWriter, r *http.Request) {
	now := time.Now().In(ist)
	sky, err := s.engine.BirthChart(engine.ChartInput{Date: now.Format("2006-01-02"), Time: "06:00", Lat: 23.1765, Lon: 75.7885, TZ: "Asia/Kolkata"})
	if err != nil {
		http.Error(w, "rashifal unavailable", http.StatusServiceUnavailable)
		return
	}
	var moon engine.Graha
	for _, g := range sky.Grahas {
		if g.ID == "moon" {
			moon = g
		}
	}
	book := map[int]LibraryPassage{}
	if all, err := s.libraryPassages(r.Context()); err == nil {
		for _, p := range all {
			if strings.HasPrefix(p.Key, "moon_transit_") {
				if h, err := strconv.Atoi(strings.TrimPrefix(p.Key, "moon_transit_")); err == nil {
					book[h] = p
				}
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h1>Rashifal for %s</h1><p>The Moon is in <b>%s</b> (%s nakshatra) this morning. Below, its passage is read from each Moon sign (rashi), as Brihat Samhita chapter 104 does. For a reading of your whole chart, open Astrisk.</p>`, esc(now.Format("2 January 2006")), esc(moon.Rashi), esc(moon.Nakshatra))
	moonSign := engine.RashiIndex(moon.Rashi)
	for i, name := range engine.RashiNames() {
		h := (moonSign-i+12)%12 + 1
		verdict := "a mixed day"
		if fav, known := engine.GocharaFavourable("moon", h); known {
			verdict = map[bool]string{true: "a supportive day", false: "a day to go gently"}[fav]
		}
		fmt.Fprintf(&b, `<h2 id="%s">%s Moon sign</h2><p>The Moon passes your %s house: %s.`, strings.ToLower(name), esc(name), ordinalNum(h), verdict)
		if p, ok := book[h]; ok && p.Plain != "" {
			fmt.Fprintf(&b, ` The book: %s <span class="muted">(%s %s)</span>`, esc(p.Plain), esc(p.Work), esc(p.Ref))
		}
		b.WriteString(`</p>`)
	}
	renderPublic(w, publicPage{Title: "Rashifal today for all 12 Moon signs", Description: "Today's Moon transit read for each rashi (Mesha to Meena) from Brihat Samhita, free.", Canonical: publicOrigin + "/rashifal", Body: template.HTML(b.String())})
}

var festivalPages sync.Map // year -> rendered list

func (s *Server) publicFestivals(w http.ResponseWriter, r *http.Request) {
	y, err := strconv.Atoi(r.PathValue("year"))
	if err != nil || y < 1950 || y > 2100 {
		http.NotFound(w, r)
		return
	}
	body, ok := festivalPages.Load(y)
	if !ok {
		items, err := s.festivalList(r.Context(), y)
		if err != nil {
			http.Error(w, "festival calendar unavailable", http.StatusServiceUnavailable)
			return
		}
		var b strings.Builder
		fmt.Fprintf(&b, `<h1>Hindu festivals and vrat %d</h1><p>Dates for India (Ujjain reference, IST), computed for the observance's traditional time of day.</p><ul>`, y)
		for _, f := range items {
			t, _ := time.Parse("2006-01-02", f.Date)
			fmt.Fprintf(&b, "<li><b>%s</b>: %s</li>", esc(t.Format("Mon 2 Jan")), esc(f.Name))
		}
		fmt.Fprintf(&b, `</ul><p><a href="/festivals/%d">← %d</a> · <a href="/festivals/%d">%d →</a></p>`, y-1, y-1, y+1, y+1)
		body = template.HTML(b.String())
		if len(items) > 0 {
			festivalPages.Store(y, body)
		}
	}
	renderPublic(w, publicPage{Title: fmt.Sprintf("Hindu festival calendar %d", y), Description: fmt.Sprintf("Dates of Hindu festivals and vrat in %d: Diwali, Navaratri, Ekadashi, Sankranti and more.", y), Canonical: fmt.Sprintf("%s/festivals/%d", publicOrigin, y), Year: y, Body: body.(template.HTML)})
}

func (s *Server) festivalList(ctx context.Context, y int) ([]Festival, error) {
	if store, ok := s.cache.(interface {
		Festivals(context.Context, int, string) ([]Festival, error)
	}); ok {
		if items, err := store.Festivals(ctx, y, ""); err == nil && len(items) > 0 {
			return items, nil
		}
	}
	// Without the festival store, read each day's panchang at Ujjain.
	var out []Festival
	loc := engine.Location{Lat: 23.1765, Lon: 75.7885, TZ: "Asia/Kolkata"}
	for d := time.Date(y, 1, 1, 12, 0, 0, 0, ist); d.Year() == y; d = d.AddDate(0, 0, 1) {
		day, err := s.get(ctx, d, loc)
		if err != nil {
			return nil, err
		}
		for _, f := range day.Festivals {
			out = append(out, Festival{Name: f, Date: d.Format("2006-01-02")})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	now := time.Now().In(ist)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	add := func(path, freq string) {
		fmt.Fprintf(&b, "<url><loc>%s%s</loc><changefreq>%s</changefreq></url>", publicOrigin, path, freq)
	}
	add("/", "weekly")
	add("/panchang", "daily")
	add("/rashifal", "daily")
	for _, c := range publicCities {
		add("/panchang/"+c.Slug, "daily")
		for i := 0; i < 7; i++ {
			add(fmt.Sprintf("/panchang/%s/%s", c.Slug, now.AddDate(0, 0, i).Format("2006-01-02")), "monthly")
		}
	}
	for y := now.Year(); y <= now.Year()+1; y++ {
		add(fmt.Sprintf("/festivals/%d", y), "monthly")
	}
	for _, p := range []string{"privacy", "terms", "disclaimer", "grievance"} {
		add("/legal/"+p+".html", "yearly")
	}
	b.WriteString("</urlset>")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /api/\nSitemap: %s/sitemap.xml\n", publicOrigin)
}

var icsCache sync.Map // city|date -> feed

// publicCalendar is a subscribable festival and vrat feed for a city (this
// year and next), so calendar apps can remind people without an account.
func (s *Server) publicCalendar(w http.ResponseWriter, r *http.Request) {
	c, ok := cityBySlug(strings.TrimSuffix(r.PathValue("file"), ".ics"))
	if !ok || !strings.HasSuffix(r.PathValue("file"), ".ics") {
		http.NotFound(w, r)
		return
	}
	now := time.Now().In(ist)
	key := c.Slug + "|" + now.Format("2006-01-02")
	feed, ok := icsCache.Load(key)
	if !ok {
		loc := engine.Location{Lat: c.Lat, Lon: c.Lon, TZ: "Asia/Kolkata"}
		var b strings.Builder
		b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Astrisk//Panchang//EN\r\nCALSCALE:GREGORIAN\r\nX-WR-CALNAME:Hindu festivals (" + c.Name + ") · Astrisk\r\nREFRESH-INTERVAL;VALUE=DURATION:P1D\r\nX-PUBLISHED-TTL:P1D\r\n")
		stamp := time.Now().UTC().Format("20060102T150405Z")
		for d := time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, ist); d.Before(time.Date(now.Year()+1, 12, 31, 13, 0, 0, 0, ist)); d = d.AddDate(0, 0, 1) {
			day, err := s.get(r.Context(), d, loc)
			if err != nil {
				http.Error(w, "calendar unavailable", http.StatusServiceUnavailable)
				return
			}
			for _, f := range day.Festivals {
				uid := fmt.Sprintf("%s-%s-%s@astrisk.space", d.Format("20060102"), c.Slug, strings.ReplaceAll(strings.ToLower(f), " ", "-"))
				fmt.Fprintf(&b, "BEGIN:VEVENT\r\nUID:%s\r\nDTSTAMP:%s\r\nDTSTART;VALUE=DATE:%s\r\nDTEND;VALUE=DATE:%s\r\nSUMMARY:%s\r\nDESCRIPTION:%s\r\nURL:%s/panchang/%s/%s\r\nTRANSP:TRANSPARENT\r\nEND:VEVENT\r\n",
					icsEscape(uid), stamp, d.Format("20060102"), d.AddDate(0, 0, 1).Format("20060102"), icsEscape(f),
					icsEscape(fmt.Sprintf("%s paksha %s, %s month. Sunrise %s, rahu kaal %s–%s in %s.", day.Paksha, day.Tithi.Name, day.LunarMonth, day.Sunrise, day.RahuKaal.Start, day.RahuKaal.End, c.Name)),
					publicOrigin, c.Slug, d.Format("2006-01-02"))
			}
		}
		b.WriteString("END:VCALENDAR\r\n")
		feed = b.String()
		icsCache.Store(key, feed)
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(feed.(string)))
}

func canonicalFor(slug string, d time.Time) string {
	return fmt.Sprintf("%s/panchang/%s/%s", publicOrigin, slug, d.Format("2006-01-02"))
}
