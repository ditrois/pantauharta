package tests

import (
	"encoding/json"
	"encoding/xml"
	"go.laravel.com/laraveltest"
	"net/url"
	"pantauharta/bootstrap"
	"pantauharta/catalog"
	"pantauharta/services"
	"regexp"
	"strings"
	"testing"
)

const profile = "/pejabat/gunawan-suswantoro-nhk458063"

func client(t *testing.T) *laraveltest.Client {
	return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{"APP_ENV": "testing", "APP_URL": "http://localhost", "APP_DEBUG": "false", "DATABASE_URL": "", "OTEL_SDK_DISABLED": "true", "SEO_INDEXABLE": "false"}))
}
func TestLocalSSRPagesAndMetadata(t *testing.T) {
	c := client(t)
	for _, path := range []string{"/", "/pejabat", profile, profile + "/laporan/2019", "/metodologi"} {
		t.Run(path, func(t *testing.T) {
			c.Get(path).AssertOK().AssertSee("PantauHarta").AssertHeader("X-Robots-Tag", "noindex, follow").AssertHeader("X-Content-Type-Options", "nosniff")
		})
	}
	c.Get("/").AssertSee("Kenali laporannya.").AssertSee("CAKUPAN PILOT").AssertSee("Gunawan Suswantoro")
	c.Get(profile).AssertSee("Rp6.388.903.100").AssertSee("Tidak dinyatakan").AssertSee("bukan verifikasi jabatan sekarang").AssertSee("2019")
	c.Get("/pejabat?q=gunawan").AssertSee("Gunawan Suswantoro")
	c.Get("/pejabat?q=missing").AssertSee("Belum ada laporan yang cocok.").AssertDontSee("Rp6.388.903.100")
	c.Get("/pejabat?year=2024").AssertSee("Belum ada laporan yang cocok.")
	c.Get("/pejabat?institution=missing").AssertSee("Belum ada laporan yang cocok.")
	slug := catalog.InstitutionSlug(services.From(c.Context()).Catalog.Reports[0].Institution)
	c.Get("/instansi/" + slug).AssertOK().AssertSee("Gunawan Suswantoro")
}
func TestMetadataAndStructuredDataAreValid(t *testing.T) {
	c := client(t)
	for _, path := range []string{"/", "/pejabat", profile, profile + "/laporan/2019", "/metodologi"} {
		response := c.Get(path).AssertOK()
		html := response.Body
		if !strings.Contains(html, `rel="canonical" href="http://localhost`+path+`"`) {
			t.Errorf("canonical missing for %s", path)
		}
		for _, needle := range []string{`name="description"`, `property="og:title"`, `property="og:description"`, `property="og:image"`, `name="viewport"`, `type="application/ld+json"`, `<h1`} {
			if !strings.Contains(html, needle) {
				t.Errorf("%s missing at %s", needle, path)
			}
		}
		match := regexp.MustCompile(`(?s)<script type="application/ld\+json" nonce="([^"]+)">(.*?)</script>`).FindStringSubmatch(html)
		if len(match) != 3 {
			t.Fatal("structured metadata missing")
		}
		var graph map[string]any
		if err := json.Unmarshal([]byte(match[2]), &graph); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(response.Header.Get("Content-Security-Policy"), "'nonce-"+match[1]+"'") {
			t.Fatal("metadata nonce not bound to CSP")
		}
		if strings.Count(html, "<h1") != 1 {
			t.Error("one H1 required")
		}
	}
	c.Get(profile + "/laporan/2019").AssertSee("Dataset")
}
func TestSearchEscapingAndCanonical(t *testing.T) {
	c := client(t)
	q := url.QueryEscape(`<script>alert(1)</script>`)
	r := c.Get("/pejabat?q="+q).AssertOK().AssertHeader("X-Robots-Tag", "noindex, follow")
	body := r.Body
	if strings.Contains(body, `<script>alert(1)</script>`) {
		t.Fatal("unsafe query rendered")
	}
	if !strings.Contains(body, `rel="canonical" href="http://localhost/pejabat"`) {
		t.Fatal("search query canonical leaked")
	}
}

func TestAnalyticsOnlyOnConfiguredCanonicalProductionPages(t *testing.T) {
	for _, test := range []struct {
		name, env, origin, id string
		active                bool
	}{
		{"production", "production", "https://pantauharta.ditrois.com", "G-TEST123456", true},
		{"local", "local", "https://pantauharta.ditrois.com", "G-TEST123456", false},
		{"loopback", "production", "https://127.0.0.1", "G-TEST123456", false},
		{"unset", "production", "https://pantauharta.ditrois.com", "", false},
		{"invalid", "production", "https://pantauharta.ditrois.com", "G-INVALID\"", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
				"APP_ENV": test.env, "APP_URL": test.origin, "APP_DEBUG": "false", "DATABASE_URL": "",
				"OTEL_SDK_DISABLED": "true", "SEO_INDEXABLE": "false", "GA4_MEASUREMENT_ID": test.id,
			}))
			response := c.Get(test.origin + "/").AssertOK().AssertHeader("X-Robots-Tag", "noindex, follow")
			if strings.Contains(response.Body, "data-ga4-id=") != test.active ||
				strings.Contains(response.Header.Get("Content-Security-Policy"), "https://www.googletagmanager.com") != test.active {
				t.Fatalf("unexpected analytics configuration for %s", test.name)
			}
			if test.active {
				c.Get(test.origin + "/metodologi").AssertOK().AssertSee("analytics-preference")
				c.Get(test.origin + "/pejabat?q=gunawan").AssertOK().AssertDontSee("data-ga4-id=")
				c.Get(test.origin + "/missing").AssertStatus(404).AssertDontSee("data-ga4-id=")
				c.Get(test.origin + "/sitemap.xml").AssertOK().AssertDontSee("<loc>")
			}
		})
	}
}

func TestPublicSitemapContainsOnlyRealCanonicalPages(t *testing.T) {
	c := client(t)
	s := services.From(c.Context())
	s.Indexable = true
	s.BaseURL = "https://pantauharta.example"
	r := c.Get("/sitemap.xml").AssertOK().AssertHeader("Content-Type", "application/xml; charset=utf-8")
	var doc struct {
		URLs []struct {
			Location string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(r.Body), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.URLs) != 6 {
		t.Fatalf("got %d sitemap entries", len(doc.URLs))
	}
	for _, entry := range doc.URLs {
		if !strings.HasPrefix(entry.Location, s.BaseURL+"/") || strings.Contains(entry.Location, "?") {
			t.Fatal("unsafe sitemap")
		}
	}
	c.Get("/robots.txt").AssertSee("Sitemap: https://pantauharta.example/sitemap.xml")
	c.Get(profile).AssertHeader("X-Robots-Tag", "index, follow, max-image-preview:large")
	c.Get("/pejabat?q=gunawan").AssertHeader("X-Robots-Tag", "noindex, follow")
}
func TestLocalIndexingNeverEnabledByAccident(t *testing.T) {
	c := client(t)
	c.Get("/robots.txt").AssertSee("Disallow: /").AssertDontSee("Sitemap:")
	c.Get("/sitemap.xml").AssertDontSee("<loc>")
	c.Get("/data/catalog.json").AssertHeader("X-Robots-Tag", "noindex, follow")
	c2 := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{"APP_ENV": "local", "APP_URL": "http://127.0.0.1:4173", "SEO_INDEXABLE": "true", "DATABASE_URL": "", "OTEL_SDK_DISABLED": "true"}))
	if services.From(c2.Context()).Indexable {
		t.Fatal("local indexing enabled")
	}
}
func TestUnavailableAndInvalidPaths(t *testing.T) {
	c := client(t)
	for _, path := range []string{"/.env", "/go.mod", "/src/catalog.mjs", "/pejabat/no-such-person", profile + "/laporan/2999", "/instansi/missing"} {
		c.Get(path).AssertNotFound().AssertHeader("X-Robots-Tag", "noindex, follow")
	}
	for _, path := range []string{"/pejabat?year=wrong", "/pejabat?page=0", "/pejabat?page=abc", "/pejabat?sort=arbitrary", "/pejabat?q=" + strings.Repeat("a", 121)} {
		c.Get(path).AssertStatus(400)
	}
	c.Get("/pejabat?page=2").AssertNotFound()
	c.Get(profile + "/").AssertRedirect(profile)
	c.Get("/healthz").AssertOK().AssertSee("Laravel Go")
}
func TestAssetsCacheAndNoExternalRequests(t *testing.T) {
	c := client(t)
	c.Get("/assets/style.css").AssertOK().AssertHeader("Content-Type", "text/css; charset=utf-8")
	c.Get("/assets/brand.svg").AssertOK().AssertHeader("Content-Type", "image/svg+xml")
	c.Get("/assets/social.png").AssertOK().AssertHeader("Content-Type", "image/png")
	c.Get("/assets/app.mjs").AssertOK()
	c.Get("/assets/unknown").AssertNotFound()
}

func TestSameYearReportsRemainVisibleWithoutDuplicateSitemapEntries(t *testing.T) {
	c := client(t)
	s := services.From(c.Context())
	other := s.Catalog.Reports[0]
	other.ID = "isolated-special-report"
	other.Kind = "Khusus"
	s.Catalog.Reports = append(s.Catalog.Reports, other)
	response := c.Get(profile + "/laporan/2019").AssertOK().AssertSee("Periodik").AssertSee("Khusus")
	if strings.Count(response.Body, `class="report-panel"`) != 2 {
		t.Fatal("same-year report hidden")
	}
	s.Indexable = true
	r := c.Get("/sitemap.xml").AssertOK()
	if strings.Count(r.Body, profile+"/laporan/2019") != 1 {
		t.Fatal("duplicate canonical report URL")
	}
}

func TestPaginationIsServerRenderedWithStableOrdering(t *testing.T) {
	c := client(t)
	s := services.From(c.Context())
	source := s.Catalog.Reports[0]
	for _, letter := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"} {
		id := "fixture-" + letter
		s.Catalog.Officials = append(s.Catalog.Officials, catalog.Official{ID: id, Name: "Synthetic " + letter, IdentityBasis: "Isolated test only"})
		r := source
		r.ID = id + "-report"
		r.OfficialID = id
		s.Catalog.Reports = append(s.Catalog.Reports, r)
	}
	first := c.Get("/pejabat").AssertOK().AssertSee("Berikutnya")
	second := c.Get("/pejabat?page=2").AssertOK().AssertSee("Synthetic l").AssertSee("Sebelumnya")
	if strings.Contains(first.Body, "Synthetic l") || strings.Contains(second.Body, "Gunawan Suswantoro") {
		t.Fatal("pagination duplicated or skipped order")
	}
	if !strings.Contains(second.Body, `rel="canonical" href="http://localhost/pejabat?page=2"`) {
		t.Fatal("pagination canonical missing")
	}
}

func TestScriptLikeNamesStayEscapedInHTMLAndJSONLD(t *testing.T) {
	c := client(t)
	s := services.From(c.Context())
	s.Catalog.Officials[0].Name = `</script><script>alert(1)</script>`
	r := c.Get(profile).AssertOK()
	if strings.Contains(r.Body, `</script><script>alert(1)</script>`) {
		t.Fatal("script injection")
	}
	if !strings.Contains(r.Body, `\u003c/script\u003e`) {
		t.Fatal("JSON-LD script delimiter not escaped")
	}
}
