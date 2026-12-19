package elhkpn

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Minimal public summary transcribed from rendered pages 1–2 of BawasluPilotPDF.
// This is a regression excerpt, NOT the original PDF or a live-download fixture.
// The full original remains local/ignored and is exercised separately via CLI.
const reviewedPDFSummary = `2019
 PENGUMUMAN
 LAPORAN HARTA KEKAYAAN PENYELENGGARA NEGARA
 (Tanggal Penyampaian/Jenis Laporan - Tahun: 12 Maret 2020/Periodik - 2019)
 LEMBAGA               : BADAN PENGAWAS PEMILIHAN UMUM
 1. Nama              : GUNAWAN SUSWANTORO
 2. Jabatan           : SEKRETARIS JENDERAL
 3. NHK               : 458063
 A. TANAH DAN BANGUNAN                  Rp. 5.187.352.900
2019
 B. ALAT TRANSPORTASI DAN MESIN         Rp. 268.750.000
 C. HARTA BERGERAK LAINNYA              Rp. 75.640.000
 D. SURAT BERHARGA                     Rp. 1.000.000.000
 E. KAS DAN SETARA KAS                 Rp. 357.160.200
 F. HARTA LAINNYA                      Rp. ----
 Sub Total                            Rp. 6.888.903.100
 III. HUTANG                          Rp. 500.000.000
 IV. TOTAL HARTA KEKAYAAN (II-III)     Rp. 6.388.903.100`

func summaryExtractor(context.Context, []byte) ([]byte, error) {
	return []byte(strings.ReplaceAll(reviewedPDFSummary, `\f`, "\f")), nil
}

func TestPDFReviewedSummaryRegression(t *testing.T) {
	r, e := ParsePDF(context.Background(), []byte("%PDF-synthetic-unit-fixture"), BawasluPilotPDF, testNow, summaryExtractor)
	if e != nil || r.State != "candidates" || len(r.Candidates) != 1 {
		t.Fatalf("%+v %v", r, e)
	}
	c := r.Candidates[0]
	if c.Identity.Name != "GUNAWAN SUSWANTORO" || c.Identity.NHK != "458063" || c.Year != 2019 || c.SubmittedAt != "2020-03-12" || c.Institution != "BADAN PENGAWAS PEMILIHAN UMUM" || c.Position != "SEKRETARIS JENDERAL" || c.Kind != "Periodik" || c.AssetTotal != "6888903100" || c.Debt != "500000000" || c.NetWorth != "6388903100" {
		t.Fatalf("source mismatch %+v", c)
	}
	for key, want := range map[string]string{"land": "5187352900", "transport": "268750000", "movable": "75640000", "securities": "1000000000", "cash": "357160200"} {
		if c.Assets[key] == nil || *c.Assets[key] != want {
			t.Errorf("%s mismatch", key)
		}
	}
	if c.Assets["other"] != nil || r.Acquisition != "offline_saved_pdf" || r.FetchedAt != "" || !r.RequiresReview || len(r.ExtractedTextSHA256) != 64 || r.ExtractedTextSHA256 == r.SHA256 {
		t.Fatalf("provenance/null error: %+v", r)
	}
}

func TestPDFRejectsBadInputAndExtraction(t *testing.T) {
	for name, extract := range map[string]PDFExtractor{
		"conversion failure": func(context.Context, []byte) ([]byte, error) { return nil, errors.New("failure") },
		"invalid UTF8":       func(context.Context, []byte) ([]byte, error) { return []byte{0xff}, nil },
		"oversized text":     func(context.Context, []byte) ([]byte, error) { return make([]byte, MaxBytes+1), nil },
		"no converter":       nil,
	} {
		t.Run(name, func(t *testing.T) {
			if _, e := ParsePDF(context.Background(), []byte("%PDF-fixture"), BawasluPilotPDF, testNow, extract); e == nil {
				t.Fatal("unsafe extraction accepted")
			}
		})
	}
	for _, body := range [][]byte{[]byte("<html>login</html>"), make([]byte, MaxBytes+1)} {
		if _, e := ParsePDF(context.Background(), body, BawasluPilotPDF, testNow, summaryExtractor); e == nil {
			t.Fatal("non-PDF/oversize accepted")
		}
	}
	for name, text := range map[string]string{"scan": "", "duplicate": reviewedPDFSummary + reviewedPDFSummary, "conflict": strings.ReplaceAll(reviewedPDFSummary, "6.388.903.100", "6.000.000.000")} {
		t.Run(name, func(t *testing.T) {
			r, e := ParsePDF(context.Background(), []byte("%PDF-fixture"), BawasluPilotPDF, testNow, func(context.Context, []byte) ([]byte, error) { return []byte(text), nil })
			if e != nil || r.State != "held" || len(r.Candidates) != 0 {
				t.Fatalf("unresolved PDF accepted: %+v %v", r, e)
			}
		})
	}
}

func TestPDFSourceAllowlist(t *testing.T) {
	for _, url := range []string{BawasluPilotPDF, BawasluPilotPDF + "#page=1", reportURL} {
		if _, e := PDFSourceURL(url); e != nil {
			t.Fatal(e)
		}
	}
	for _, url := range []string{LandingURL, "http://www.bawaslu.go.id/sites/default/files/report.pdf", BawasluPilotPDF + "?token=x", strings.ReplaceAll(BawasluPilotPDF, "www.bawaslu.go.id", "evil.test"), strings.ReplaceAll(BawasluPilotPDF, "Sekjen%202019", "another"), "https://127.0.0.1/report.pdf"} {
		if _, e := PDFSourceURL(url); e == nil {
			t.Errorf("unreviewed URL allowed %s", url)
		}
	}
}

func TestPDFFetchAndRedirectGuard(t *testing.T) {
	f := NewFetcher()
	calls := 0
	f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Header.Get("Accept") != "application/pdf" || req.Method != "GET" || req.Header.Get("Cookie") != "" || req.Header.Get("Authorization") != "" {
			t.Fatal("non-anonymous request")
		}
		return fakeResponse(req, 200, "application/pdf", "%PDF-fixture"), nil
	})
	r, e := f.FetchPDF(context.Background(), BawasluPilotPDF, testNow, summaryExtractor)
	if e != nil || r.State != "candidates" || r.Acquisition != "anonymous_public_pdf_get" || r.FetchedAt == "" || calls != 1 {
		t.Fatalf("%+v %v", r, e)
	}
	for _, target := range []string{"https://evil.test/report.pdf", LandingURL, BawasluPilotPDF + "?secret=1"} {
		calls = 0
		f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
			calls++
			r := fakeResponse(req, 302, "application/pdf", "")
			r.Header.Set("Location", target)
			return r, nil
		})
		if _, e := f.FetchPDF(context.Background(), BawasluPilotPDF, testNow, summaryExtractor); e == nil || calls != 1 {
			t.Fatal("unsafe PDF redirect followed")
		}
	}
	f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return fakeResponse(req, 200, "text/html", "<html>Login</html>"), nil
	})
	if _, e := f.FetchPDF(context.Background(), BawasluPilotPDF, testNow, summaryExtractor); e == nil {
		t.Fatal("HTML relabelled PDF")
	}
}

func TestPopplerFailureAndTextLimit(t *testing.T) {
	if _, e := Poppler("/nonexistent/trusted-pdftotext")(context.Background(), []byte("%PDF-fixture")); e == nil {
		t.Fatal("missing converter accepted")
	}
	var b boundedText
	if _, ok := any(&b).(io.ReaderFrom); ok {
		t.Fatal("io.Copy could bypass output limit")
	}
	if _, e := b.Write(make([]byte, MaxBytes)); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Write([]byte("x")); e == nil {
		t.Fatal("text limit ignored")
	}
}
