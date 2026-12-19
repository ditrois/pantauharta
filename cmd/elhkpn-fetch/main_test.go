package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLICandidateDryRunAndSave(t *testing.T) {
	// Synthetic, single-document summary. No real portal HTML or person data.
	lines := []string{"LAPORAN HARTA KEKAYAAN PENYELENGGARA NEGARA",
		"(Tanggal Penyampaian/Jenis Laporan - Tahun: 12 Maret 2020/Periodik - 2019)",
		"LEMBAGA : INSTANSI UJI", "Nama : NAMA UJI", "Jabatan : JABATAN UJI", "NHK : 123456",
		"A. TANAH DAN BANGUNAN Rp. 1.000", "B. ALAT TRANSPORTASI DAN MESIN Rp. 0",
		"C. HARTA BERGERAK LAINNYA Rp. 0", "D. SURAT BERHARGA Rp. 0",
		"E. KAS DAN SETARA KAS Rp. 0", "F. HARTA LAINNYA Rp. ----",
		"Sub Total Rp. 1.000", "III. HUTANG Rp. 0", "IV. TOTAL HARTA KEKAYAAN (II-III) Rp. 1.000"}
	dir := t.TempDir()
	input := filepath.Join(dir, "saved.html")
	output := filepath.Join(dir, "candidate.json")
	body := "<html><body><p>" + strings.Join(lines, "</p><p>") + "</p></body></html>"
	if e := os.WriteFile(input, []byte(body), 0600); e != nil {
		t.Fatal(e)
	}
	args := []string{"-html", input, "-url", "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/FIXTURE"}
	var out, stderr bytes.Buffer
	if code := run(args, &out, &stderr); code != 0 {
		t.Fatalf("dry-run code=%d out=%s err=%s", code, &out, &stderr)
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 || !strings.Contains(out.String(), `"dryRun":true`) {
		t.Fatalf("dry-run wrote files or failed: %s", &out)
	}
	out.Reset()
	stderr.Reset()
	args = append(args, "-save", "-out", output)
	if code := run(args, &out, &stderr); code != 0 {
		t.Fatalf("save code=%d out=%s err=%s", code, &out, &stderr)
	}
	saved, e := os.ReadFile(output)
	if e != nil {
		t.Fatal(e)
	}
	var decoded map[string]any
	if e := json.Unmarshal(saved, &decoded); e != nil {
		t.Fatal(e)
	}
	if decoded["state"] != "candidates" || decoded["requiresReview"] != true || decoded["acquisition"] != "offline_saved_html" || decoded["fetchedAt"] != nil {
		t.Fatalf("incorrect saved state: %s", saved)
	}
	out.Reset()
	stderr.Reset()
	if code := run(args, &out, &stderr); code != 1 {
		t.Fatal("repeat overwrote candidate")
	}
}

func TestCLIRejectsBeforeNetwork(t *testing.T) {
	for _, args := range [][]string{{"-html", "report.html"}, {"-pdf", "report.pdf"}, {"-html", "a", "-pdf", "b", "-url", "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/FIXTURE"}, {"-format", "other"}, {"-format", "pdf"}, {"-save"}, {"-out", "out.json"}, {"unexpected"}, {"-url", "http://example.com"}, {"-url", "https://elhkpn.kpk.go.id/portal/user/login", "-html", "/nonexistent/file"}} {
		var out, err bytes.Buffer
		if code := run(args, &out, &err); code != 1 {
			t.Fatalf("args=%v code=%d out=%s err=%s", args, code, &out, &err)
		}
	}
}

func TestCLIBlockedNeverWrites(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "saved.html")
	output := filepath.Join(dir, "candidate.json")
	if err := os.WriteFile(input, []byte(`<p>Placeholder report</p><input type="password">`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, save := range []bool{false, true} {
		args := []string{"-url", "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/FIXTURE", "-html", input}
		if save {
			args = append(args, "-save", "-out", output)
		}
		var out, err bytes.Buffer
		if code := run(args, &out, &err); code != 2 || !strings.Contains(out.String(), `"state":"access_required"`) {
			t.Fatalf("code=%d out=%s err=%s", code, &out, &err)
		}
		if _, err := os.Stat(output); !os.IsNotExist(err) {
			t.Fatal("blocked output created")
		}
	}
}
