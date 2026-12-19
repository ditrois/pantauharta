package elhkpn

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const reportURL = "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/TESTFIXTURE=="

var testNow = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

// Wholly synthetic report: no real official's private details or portal tokens.
const reportHTML = `<!doctype html><html><body>
<h1>LAPORAN HARTA KEKAYAAN PENYELENGGARA NEGARA</h1>
<p>(Tanggal Penyampaian / Jenis Laporan - Tahun: 12 Maret 2020/Periodik - 2019)</p>
<p>LEMBAGA : INSTANSI UJI</p><p>1. Nama : PEJABAT SINTETIS</p>
<p>2. Jabatan : JABATAN HISTORIS UJI</p><p>3. NHK : 123456</p>
<table>
<tr><td>A.</td><td>TANAH DAN BANGUNAN</td><td>Rp.</td><td>1.000.000</td></tr>
<tr><td>B.</td><td>ALAT TRANSPORTASI DAN MESIN</td><td>Rp.</td><td>200.000</td></tr>
<tr><td>C.</td><td>HARTA BERGERAK LAINNYA</td><td>Rp.</td><td>0</td></tr>
<tr><td>D.</td><td>SURAT BERHARGA</td><td>Rp.</td><td>0</td></tr>
<tr><td>E.</td><td>KAS DAN SETARA KAS</td><td>Rp.</td><td>300.000</td></tr>
<tr><td>F.</td><td>HARTA LAINNYA</td><td>Rp.</td><td>----</td></tr>
<tr><td></td><td>Sub Total</td><td>Rp.</td><td>1.500.000</td></tr>
<tr><td>III.</td><td>HUTANG</td><td>Rp.</td><td>500.000</td></tr>
<tr><td>IV.</td><td>TOTAL HARTA KEKAYAAN (II-III)</td><td>Rp.</td><td>1.000.000</td></tr>
</table><p>NIK : DO-NOT-EXTRACT</p><p>Alamat : PRIVATE-DO-NOT-EXTRACT</p>
<input type="hidden" value="CSRF-DO-NOT-EXTRACT"><script>throw "never execute";</script>
</body></html>`

func TestParseCandidateAndProvenance(t *testing.T) {
	r, err := Parse([]byte(reportHTML), reportURL+"#page=1", testNow)
	if err != nil || r.State != "candidates" || len(r.Candidates) != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	c := r.Candidates[0]
	if c.RecordKey != "kpk-nhk123456-periodik-2019-20200312" || c.Identity.NHK != "123456" || c.AssetTotal != "1500000" || c.Debt != "500000" || c.NetWorth != "1000000" {
		t.Fatalf("bad candidate: %+v", c)
	}
	if c.Assets["other"] != nil || c.Assets["movable"] == nil || *c.Assets["movable"] != "0" {
		t.Fatal("unknown and zero conflated")
	}
	if r.FetchedAt != "" || r.Acquisition != "offline_saved_html" || r.ProcessedAt != "2026-12-19T12:00:00Z" || len(r.SHA256) != 64 || !r.RequiresReview || r.SourceURL != reportURL {
		t.Fatalf("bad provenance: %+v", r)
	}
	serialized, _ := json.Marshal(r)
	for _, forbidden := range []string{"reviewedAt", "DO-NOT-EXTRACT", "CSRF-", "<script>", "officialId"} {
		if strings.Contains(string(serialized), forbidden) {
			t.Errorf("leaked or fabricated %s", forbidden)
		}
	}
}

func TestHeldDocuments(t *testing.T) {
	cases := map[string]string{
		"missing header":                strings.ReplaceAll(reportHTML, "Tanggal Penyampaian", "No header"),
		"two reports":                   reportHTML + reportHTML,
		"placeholder identity":          strings.ReplaceAll(reportHTML, "PEJABAT SINTETIS", "-"),
		"dash placeholder identity":     strings.ReplaceAll(reportHTML, "PEJABAT SINTETIS", "----"),
		"zero placeholder NHK":          strings.ReplaceAll(reportHTML, "123456", "000000"),
		"missing NHK":                   strings.ReplaceAll(reportHTML, "3. NHK : 123456", "3. NHK : -"),
		"duplicate NHK":                 strings.ReplaceAll(reportHTML, "</body>", "<p>NHK : 987654</p></body>"),
		"missing debt":                  strings.ReplaceAll(reportHTML, "<td>500.000</td>", "<td>----</td>"),
		"empty debt":                    strings.ReplaceAll(reportHTML, "<td>500.000</td>", "<td></td>"),
		"invalid grouping":              strings.ReplaceAll(reportHTML, "200.000", "20.00"),
		"decimal money":                 strings.ReplaceAll(reportHTML, "200.000", "200.000,50"),
		"negative asset":                strings.ReplaceAll(reportHTML, "200.000", "-200.000"),
		"net conflict":                  strings.ReplaceAll(reportHTML, "<td>1.000.000</td></tr>\n</table>", "<td>900.000</td></tr>\n</table>"),
		"known sum above total":         strings.ReplaceAll(reportHTML, "1.500.000", "1.000.000"),
		"complete categories wrong sum": strings.ReplaceAll(reportHTML, "----</td>", "1</td>"),
		"year unresolved":               strings.ReplaceAll(reportHTML, "Periodik - 2019", "Khusus - Awal Menjabat"),
		"future year":                   strings.ReplaceAll(reportHTML, "Periodik - 2019", "Periodik - 2027"),
		"year after submission":         strings.ReplaceAll(reportHTML, "Periodik - 2019", "Periodik - 2021"),
		"invalid calendar":              strings.ReplaceAll(reportHTML, "12 Maret 2020", "31 Februari 2020"),
		"future date":                   strings.ReplaceAll(reportHTML, "12 Maret 2020", "31 Desember 2027"),
		"missing name":                  strings.ReplaceAll(reportHTML, "1. Nama : PEJABAT SINTETIS", "1. Nama :"),
		"missing institution":           strings.ReplaceAll(reportHTML, "LEMBAGA : INSTANSI UJI", "LEMBAGA : -"),
		"missing position":              strings.ReplaceAll(reportHTML, "2. Jabatan : JABATAN HISTORIS UJI", "2. Jabatan : -"),
		"empty document":                "<html><body>0</body></html>",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			r, e := Parse([]byte(body), reportURL, testNow)
			if e != nil || r.State != "held" || len(r.Candidates) != 0 || !r.RequiresReview {
				t.Fatalf("unsafe acceptance: %+v %v", r, e)
			}
		})
	}
}

func TestBarriers(t *testing.T) {
	for name, body := range map[string]string{"password": `<input type="password">`, "captcha": `<div class="g-recaptcha"></div>`, "hcaptcha": `<div id="h-captcha"></div>`, "access denied": "Access denied", "human": "Verify you are human"} {
		t.Run(name, func(t *testing.T) {
			r, e := Parse([]byte(reportHTML+body), reportURL, testNow)
			if e != nil || r.State != "access_required" || len(r.Candidates) != 0 {
				t.Fatalf("%+v %v", r, e)
			}
		})
	}
	r, e := Parse([]byte(reportHTML), LandingURL+"#", testNow)
	if e != nil || r.State != "access_required" {
		t.Fatalf("landing treated as report: %+v %v", r, e)
	}
	if _, e := Parse(make([]byte, MaxBytes+1), reportURL, testNow); e == nil {
		t.Fatal("oversize accepted")
	}
}

func TestRupiahPrecisionAndNegativeNet(t *testing.T) {
	body := strings.ReplaceAll(reportHTML, "1.000.000", "123.456.789.012.345.678.901")
	body = strings.ReplaceAll(body, "1.500.000", "123.456.789.012.346.178.901")
	r, e := Parse([]byte(body), reportURL, testNow)
	if e != nil || r.State != "candidates" || r.Candidates[0].NetWorth != "123456789012345678901" {
		t.Fatalf("integer precision lost: %+v %v", r, e)
	}
	body = strings.ReplaceAll(reportHTML, "<td>500.000</td>", "<td>2.500.000</td>")
	// Replace only net after the explicit IV label, not the land category.
	body = strings.ReplaceAll(body, "<td>1.000.000</td></tr>\n</table>", "<td>-1.000.000</td></tr>\n</table>")
	r, e = Parse([]byte(body), reportURL, testNow)
	if e != nil || r.State != "candidates" || r.Candidates[0].NetWorth != "-1000000" {
		t.Fatalf("valid negative net rejected: %+v %v", r, e)
	}
}

func TestStageExclusiveAndRestricted(t *testing.T) {
	r, _ := Parse([]byte(reportHTML), reportURL, testNow)
	path := filepath.Join(t.TempDir(), "candidate.json")
	if err := Stage(path, r); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatalf("permissions %v", info.Mode())
	}
	if err := Stage(path, r); err == nil {
		t.Fatal("existing file overwritten")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Fatal("history changed")
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := Stage(link, r); err == nil {
		t.Fatal("symlink overwritten")
	}
	for _, state := range []string{"held", "access_required", "unsupported"} {
		r.State = state
		out := filepath.Join(t.TempDir(), "blocked.json")
		if err := Stage(out, r); err == nil {
			t.Fatal("blocked result staged")
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatal("blocked file created")
		}
	}
}
