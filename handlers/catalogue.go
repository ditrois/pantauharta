package handlers

import (
	"crypto/rand"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/web"
	"pantauharta/catalog"
	"pantauharta/middleware"
	"pantauharta/services"
	assets "pantauharta/web"
)

type Breadcrumb struct{ Name, URL string }
type Institution struct {
	Name, Slug string
	Count      int
}
type Page struct {
	Title, Description, Canonical, BaseURL, Active, Heading, Intro, Query, Year, Sort, InstitutionFilter string
	Nonce, Robots, CSS, JS, Social, Previous, Next, SearchPath, Updated                                  string
	AnalyticsID                                                                                          string
	Structured                                                                                           template.JS
	Breadcrumbs                                                                                          []Breadcrumb
	Cards                                                                                                []catalog.Card
	Institutions                                                                                         []Institution
	Years                                                                                                []int
	Official                                                                                             catalog.Official
	Report                                                                                               catalog.Report
	Reports                                                                                              []catalog.Report
	Featured                                                                                             *catalog.Card
	Total, ReportCount, OfficialCount, InstitutionCount, PageNumber                                      int
	IsReport                                                                                             bool
}

func base(r *web.Request, title, description, path, active string) Page {
	s := services.From(r)
	robots := "noindex, follow"
	if s.Indexable && r.URL.RawQuery == "" {
		robots = "index, follow, max-image-preview:large"
	}
	p := Page{Title: title + " — PantauHarta", Description: description, Canonical: s.BaseURL + path, BaseURL: s.BaseURL, Active: active, Robots: robots, Nonce: rand.Text(), CSS: assets.URL("style.css"), JS: assets.URL("app.mjs"), Social: s.BaseURL + "/assets/social.png", Breadcrumbs: []Breadcrumb{{"Beranda", s.BaseURL + "/"}}}
	if r.URL.RawQuery == "" {
		p.AnalyticsID = s.AnalyticsID
	}
	return p
}
func render(view string, p Page) *web.Response {
	graph := []any{map[string]any{"@type": "WebSite", "@id": p.BaseURL + "/#website", "url": p.BaseURL + "/", "name": "PantauHarta", "inLanguage": "id-ID"}, map[string]any{"@type": "WebPage", "@id": p.Canonical + "#page", "url": p.Canonical, "name": p.Title, "description": p.Description, "inLanguage": "id-ID", "isPartOf": map[string]string{"@id": p.BaseURL + "/#website"}}}
	crumbs := []any{}
	for i, b := range p.Breadcrumbs {
		crumbs = append(crumbs, map[string]any{"@type": "ListItem", "position": i + 1, "name": b.Name, "item": b.URL})
	}
	graph = append(graph, map[string]any{"@type": "BreadcrumbList", "itemListElement": crumbs})
	if p.Official.ID != "" {
		graph = append(graph, map[string]any{"@type": "ProfilePage", "@id": p.BaseURL + "/pejabat/" + p.Official.ID + "#profile", "mainEntity": map[string]any{"@type": "Person", "name": p.Official.Name, "url": p.BaseURL + "/pejabat/" + p.Official.ID}})
	}
	if p.IsReport {
		for _, report := range p.Reports {
			graph = append(graph, map[string]any{"@type": "Dataset", "name": "LHKPN " + p.Official.Name + " " + strconv.Itoa(report.Year) + " — " + report.Kind, "description": report.Source.Note, "url": p.Canonical + "#laporan-" + url.PathEscape(report.ID), "temporalCoverage": strconv.Itoa(report.Year), "dateModified": report.Source.ReviewedAt, "isBasedOn": report.Source.URL, "variableMeasured": []string{"Aset dilaporkan", "Utang dilaporkan", "Harta bersih dilaporkan"}})
		}
	}
	raw, _ := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": graph})
	p.Structured = template.JS(raw)
	csp := strings.Replace(middleware.CSP, "script-src 'self'", "script-src 'self' 'nonce-"+p.Nonce+"'", 1)
	if p.AnalyticsID != "" {
		csp = strings.Replace(csp, "script-src 'self'", "script-src 'self' https://www.googletagmanager.com", 1)
		csp = strings.Replace(csp, "connect-src 'self'", "connect-src 'self' https://*.google-analytics.com https://www.googletagmanager.com", 1)
		csp = strings.Replace(csp, "img-src 'self'", "img-src 'self' https://*.google-analytics.com https://www.googletagmanager.com", 1)
	}
	return web.View(view, p).WithHeader("X-Robots-Tag", p.Robots).WithHeader("Content-Security-Policy", csp)
}
func populate(p *Page, c catalog.Catalog) {
	p.OfficialCount = len(c.Search(catalog.Filters{}))
	p.ReportCount = len(c.Reports)
	p.Years = c.Years()
	for _, name := range c.Institutions() {
		slug := catalog.InstitutionSlug(name)
		p.Institutions = append(p.Institutions, Institution{name, slug, len(c.Search(catalog.Filters{Institution: slug}))})
	}
	p.InstitutionCount = len(p.Institutions)
	for _, r := range c.Reports {
		if r.Source.ReviewedAt > p.Updated {
			p.Updated = r.Source.ReviewedAt
		}
	}
}
func Home(r *web.Request) *web.Response {
	s := services.From(r)
	if s.LoadError != nil {
		return web.Fail(s.LoadError)
	}
	p := base(r, "LHKPN & laporan kekayaan pejabat Indonesia", "Telusuri laporan kekayaan pejabat Indonesia dengan rincian aset, utang, histori dan sumber resmi. Pilot historis dengan cakupan yang dijelaskan.", "/", "home")
	populate(&p, s.Catalog)
	p.Cards = s.Catalog.Search(catalog.Filters{})
	p.Total = len(p.Cards)
	if len(p.Cards) > 0 {
		p.Featured = &p.Cards[0]
	}
	p.Cards = p.Cards[:min(len(p.Cards), 6)]
	return render("home", p)
}
func Directory(r *web.Request) *web.Response { return listing(r, "") }
func InstitutionPage(r *web.Request) *web.Response {
	slug := r.PathValue("institution")
	for _, name := range services.From(r).Catalog.Institutions() {
		if catalog.InstitutionSlug(name) == slug {
			return listing(r, name)
		}
	}
	return NotFound(r)
}
func listing(r *web.Request, institution string) *web.Response {
	s := services.From(r)
	if s.LoadError != nil {
		return web.Fail(s.LoadError)
	}
	q := r.URL.Query()
	query := strings.TrimSpace(q.Get("q"))
	year, sortBy := q.Get("year"), q.Get("sort")
	inst := q.Get("institution")
	if utf8.RuneCountInString(query) > 120 || (sortBy != "" && sortBy != "name" && sortBy != "worth") {
		return web.Abort(400)
	}
	if year != "" {
		n, err := strconv.Atoi(year)
		if err != nil || n < 1999 || n > 9999 {
			return web.Abort(400)
		}
	}
	page := 1
	if q.Get("page") != "" {
		n, e := strconv.Atoi(q.Get("page"))
		if e != nil || n < 1 || n > 10000 {
			return web.Abort(400)
		}
		page = n
	}
	if sortBy == "" {
		sortBy = "name"
	}
	if institution != "" {
		inst = catalog.InstitutionSlug(institution)
	}
	path, title, heading := "/pejabat", "Daftar pejabat dan laporan LHKPN", "Telusuri nama. Temukan konteksnya."
	description := "Cari pejabat berdasarkan nama, instansi dan tahun laporan. Baca rincian harta yang dilaporkan beserta tautan sumber resmi."
	if institution != "" {
		path = "/instansi/" + inst
		title = "LHKPN " + institution
		heading = institution
		description = "Laporan kekayaan pejabat " + institution + " dalam katalog pilot. Periksa tahun, jabatan saat pelaporan, rincian aset dan dokumen sumber."
	}
	p := base(r, title, description, path, "directory")
	populate(&p, s.Catalog)
	p.Heading = heading
	p.Intro = description
	p.SearchPath = path
	p.Query = query
	p.Year = year
	p.Sort = sortBy
	p.InstitutionFilter = inst
	p.PageNumber = page
	result := s.Catalog.Search(catalog.Filters{Query: query, Year: year, Institution: inst, Sort: sortBy})
	p.Total = len(result)
	start := (page - 1) * 12
	if page > 1 && start >= len(result) {
		return NotFound(r)
	}
	p.Cards = result[min(start, len(result)):min(start+12, len(result))]
	pageLink := func(n int) string {
		v := url.Values{}
		for k, values := range q {
			if slices.Contains([]string{"q", "year", "institution", "sort"}, k) {
				v[k] = values
			}
		}
		if n > 1 {
			v.Set("page", strconv.Itoa(n))
		}
		if len(v) > 0 {
			return path + "?" + v.Encode()
		}
		return path
	}
	if page > 1 {
		p.Previous = pageLink(page - 1)
		p.Canonical = s.BaseURL + path + "?page=" + strconv.Itoa(page)
	}
	if start+12 < len(result) {
		p.Next = pageLink(page + 1)
	}
	p.Breadcrumbs = append(p.Breadcrumbs, Breadcrumb{"Jelajah pejabat", s.BaseURL + "/pejabat"})
	if institution != "" {
		p.Breadcrumbs = append(p.Breadcrumbs, Breadcrumb{institution, s.BaseURL + path})
	}
	return render("directory", p)
}
func Profile(r *web.Request) *web.Response {
	s := services.From(r)
	o, ok := s.Catalog.Find(r.PathValue("official"))
	if !ok {
		return NotFound(r)
	}
	history := s.Catalog.History(o.ID)
	if len(history) == 0 {
		return NotFound(r)
	}
	latest := history[0]
	title := "LHKPN " + o.Name + ": laporan " + strconv.Itoa(latest.Year) + " & histori"
	desc := "Laporan " + o.Name + " tahun " + strconv.Itoa(latest.Year) + ": harta bersih dilaporkan " + catalog.Rupiah(latest.NetWorth) + ". Lihat rincian aset, utang dan sumber resmi; bukan konfirmasi kekayaan terkini."
	p := base(r, title, desc, "/pejabat/"+o.ID, "directory")
	p.Official = o
	p.Report = latest
	p.Reports = history
	p.Breadcrumbs = append(p.Breadcrumbs, Breadcrumb{"Jelajah pejabat", s.BaseURL + "/pejabat"}, Breadcrumb{o.Name, p.Canonical})
	return render("profile", p)
}
func ReportPage(r *web.Request) *web.Response {
	s := services.From(r)
	o, ok := s.Catalog.Find(r.PathValue("official"))
	if !ok {
		return NotFound(r)
	}
	year, e := strconv.Atoi(r.PathValue("year"))
	if e != nil {
		return NotFound(r)
	}
	selected := []catalog.Report{}
	for _, report := range s.Catalog.History(o.ID) {
		if report.Year == year {
			selected = append(selected, report)
		}
	}
	if len(selected) == 0 {
		return NotFound(r)
	}
	report := selected[0]
	path := "/pejabat/" + o.ID + "/laporan/" + strconv.Itoa(year)
	p := base(r, "LHKPN "+o.Name+" "+strconv.Itoa(year)+" — rincian aset & utang", "Laporan "+o.Name+" tahun "+strconv.Itoa(year)+". Baca rincian aset, utang, tanggal penyampaian dan dokumen resmi dengan konteksnya.", path, "directory")
	p.Official = o
	p.Report = report
	p.Reports = selected
	p.IsReport = true
	p.Breadcrumbs = append(p.Breadcrumbs, Breadcrumb{o.Name, s.BaseURL + "/pejabat/" + o.ID}, Breadcrumb{fmt.Sprintf("Laporan %d", year), p.Canonical})
	return render("profile", p)
}
func Methodology(r *web.Request) *web.Response {
	p := base(r, "Metodologi, sumber & batasan data LHKPN", "Cara PantauHarta mencocokkan identitas, menampilkan laporan kekayaan, menangani nilai kosong dan menjaga konteks serta privasi.", "/metodologi", "methodology")
	p.Breadcrumbs = append(p.Breadcrumbs, Breadcrumb{"Metodologi", p.Canonical})
	return render("methodology", p)
}
func NotFound(r *web.Request) *web.Response {
	p := base(r, "Halaman tidak ditemukan", "Halaman ini tidak tersedia. Kembali ke jelajah laporan resmi dalam katalog PantauHarta.", "/", "none")
	p.Canonical = ""
	p.AnalyticsID = ""
	p.Robots = "noindex, follow"
	return render("notfound", p).WithStatus(404)
}
func Asset(r *web.Request) *web.Response {
	name := r.PathValue("asset")
	if !slices.Contains([]string{"style.css", "app.mjs", "brand.svg", "social.svg", "social.png"}, name) {
		return NotFound(r)
	}
	content, err := assets.Files.ReadFile(name)
	if err != nil {
		return web.Abort(404)
	}
	kind := map[string]string{"style.css": "text/css; charset=utf-8", "app.mjs": "text/javascript; charset=utf-8", "brand.svg": "image/svg+xml", "social.svg": "image/svg+xml", "social.png": "image/png"}[name]
	etag := `"` + assets.Version(name) + `"`
	if r.Header.Get("If-None-Match") == etag {
		return web.NoContent().WithStatus(304).WithHeader("ETag", etag)
	}
	res := web.Text(string(content)).WithHeader("Content-Type", kind).WithHeader("ETag", etag)
	if r.URL.Query().Get("v") == assets.Version(name) {
		res.WithHeader("Cache-Control", "public, max-age=31536000, immutable")
	}
	return res
}
func Export(r *web.Request) *web.Response {
	return web.JSON(services.From(r).Catalog).WithHeader("X-Robots-Tag", "noindex, follow")
}
func Robots(r *web.Request) *web.Response {
	body := "User-agent: *\nDisallow: /\n"
	if s := services.From(r); s.Indexable {
		body = "User-agent: *\nAllow: /\nDisallow: /data/\nSitemap: " + s.BaseURL + "/sitemap.xml\n"
	}
	return web.Text(body)
}

type sitemapURL struct {
	Location string `xml:"loc"`
	Modified string `xml:"lastmod,omitempty"`
}
type sitemap struct {
	XMLName   xml.Name     `xml:"urlset"`
	Namespace string       `xml:"xmlns,attr"`
	URLs      []sitemapURL `xml:"url"`
}

func Sitemap(r *web.Request) *web.Response {
	s := services.From(r)
	document := sitemap{Namespace: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	if s.Indexable {
		for _, path := range []string{"/", "/pejabat", "/metodologi"} {
			document.URLs = append(document.URLs, sitemapURL{Location: s.BaseURL + path})
		}
		for _, o := range s.Catalog.Officials {
			history := s.Catalog.History(o.ID)
			if len(history) == 0 {
				continue
			}
			modified := ""
			yearDates := map[int]string{}
			for _, report := range history {
				if report.Source.ReviewedAt > modified {
					modified = report.Source.ReviewedAt
				}
				if report.Source.ReviewedAt > yearDates[report.Year] {
					yearDates[report.Year] = report.Source.ReviewedAt
				}
			}
			document.URLs = append(document.URLs, sitemapURL{s.BaseURL + "/pejabat/" + o.ID, modified})
			years := []int{}
			for year := range yearDates {
				years = append(years, year)
			}
			slices.Sort(years)
			for _, year := range years {
				document.URLs = append(document.URLs, sitemapURL{s.BaseURL + "/pejabat/" + o.ID + "/laporan/" + strconv.Itoa(year), yearDates[year]})
			}
		}
		for _, name := range s.Catalog.Institutions() {
			document.URLs = append(document.URLs, sitemapURL{Location: s.BaseURL + "/instansi/" + catalog.InstitutionSlug(name)})
		}
	}
	raw, _ := xml.Marshal(document)
	return web.Text(xml.Header+string(raw)).WithHeader("Content-Type", "application/xml; charset=utf-8")
}
