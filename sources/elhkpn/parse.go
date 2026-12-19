package elhkpn

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
)

type Identity struct {
	Namespace string `json:"namespace"`
	NHK       string `json:"nhk"`
	Name      string `json:"name"`
}
type Candidate struct {
	RecordKey     string             `json:"recordKey"`
	Identity      Identity           `json:"identity"`
	Year          int                `json:"year"`
	SubmittedAt   string             `json:"submittedAt"`
	Kind          string             `json:"kind"`
	Institution   string             `json:"institution"`
	Position      string             `json:"position"`
	Assets        map[string]*string `json:"assets"`
	AssetTotal    string             `json:"assetTotal"`
	Debt          string             `json:"debt"`
	NetWorth      string             `json:"netWorth"`
	SourceLocator string             `json:"sourceLocator"`
}
type Result struct {
	Schema              string      `json:"schema"`
	State               string      `json:"state"`
	Reason              string      `json:"reason,omitempty"`
	SourceURL           string      `json:"sourceUrl"`
	ProcessedAt         string      `json:"processedAt"`
	FetchedAt           string      `json:"fetchedAt,omitempty"`
	Acquisition         string      `json:"acquisition"`
	SHA256              string      `json:"contentSha256,omitempty"`
	ExtractedTextSHA256 string      `json:"extractedTextSha256,omitempty"`
	ExtractionMethod    string      `json:"extractionMethod,omitempty"`
	Coverage            string      `json:"coverage"`
	RequiresReview      bool        `json:"requiresReview"`
	Candidates          []Candidate `json:"candidates"`
}

var headerPattern = regexp.MustCompile(`(?i)Tanggal[ \t]+Penyampaian[ \t]*/[ \t]*Jenis[ \t]+Laporan[ \t]*-[ \t]*Tahun[ \t]*:[ \t]*([^\)\n]+)`)
var periodPattern = regexp.MustCompile(`^(Periodik|Khusus)\s*-\s*([0-9]{4})$`)
var moneyPattern = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*|[1-9][0-9]{0,2}(?:\.[0-9]{3})+)$`)
var sourceCategories = []struct{ key, label string }{
	{"land", `A\.?\s+TANAH DAN BANGUNAN`}, {"transport", `B\.?\s+ALAT TRANSPORTASI DAN MESIN`}, {"movable", `C\.?\s+HARTA BERGERAK LAINNYA`}, {"securities", `D\.?\s+SURAT BERHARGA`}, {"cash", `E\.?\s+KAS DAN SETARA KAS`}, {"other", `F\.?\s+HARTA LAINNYA`},
}

func Parse(body []byte, rawURL string, now time.Time) (Result, error) {
	source, e := PublicURL(rawURL)
	if e != nil {
		return Result{}, e
	}
	result := receipt(body, source, now)
	if int64(len(body)) > MaxBytes {
		return result, errors.New("source exceeds 4 MiB limit")
	}
	tree, e := html.Parse(bytes.NewReader(body))
	if e != nil {
		return result, e
	}
	text := documentText(tree)
	if isLanding(source) {
		result.State = "access_required"
		result.Reason = "interactive e-Announcement search/CAPTCHA and normal download flow required; no search submitted"
		return result, nil
	}
	lower := strings.ToLower(text)
	if hasGate(tree) || strings.Contains(lower, "verify you are human") || strings.Contains(lower, "access denied") {
		result.State = "access_required"
		result.Reason = "source exposes login/CAPTCHA/access barrier; no bypass or retry attempted"
		return result, nil
	}
	candidate, e := parseReport(text, now)
	if e != nil {
		result.State = "held"
		result.Reason = e.Error()
		return result, nil
	}
	result.State = "candidates"
	result.Candidates = []Candidate{candidate}
	return result, nil
}
func parseReport(text string, now time.Time) (Candidate, error) {
	var candidate Candidate
	if !strings.Contains(strings.ToUpper(text), "LAPORAN HARTA KEKAYAAN PENYELENGGARA NEGARA") {
		return candidate, errors.New("not a complete LHKPN announcement document")
	}
	headers := headerPattern.FindAllStringSubmatch(text, -1)
	if len(headers) != 1 {
		return candidate, errors.New("one unambiguous report header required; combined/missing reports held")
	}
	parts := strings.Split(headers[0][1], "/")
	if len(parts) != 2 {
		return candidate, errors.New("submission date and reporting period unresolved")
	}
	submitted, e := indonesianDate(strings.TrimSpace(parts[0]))
	if e != nil || submitted.After(now) {
		return candidate, errors.New("submission date missing/invalid/future")
	}
	period := periodPattern.FindStringSubmatch(strings.TrimSpace(parts[1]))
	if len(period) != 3 {
		return candidate, errors.New("explicit numeric reporting year required; do not infer a special-report year from submission date or watermark")
	}
	year, _ := strconv.Atoi(period[2])
	if year < 1999 || year > now.Year() || year > submitted.Year() {
		return candidate, errors.New("invalid reporting year")
	}
	name, e := field(text, `(?:1\.\s*)?NAMA`)
	if e != nil || strings.Trim(name, "-—– ") == "" {
		return candidate, errors.New("name missing or ambiguous")
	}
	nhk, e := field(text, `(?:3\.\s*)?NHK`)
	if e != nil || !regexp.MustCompile(`^[0-9]{1,12}$`).MatchString(nhk) || strings.Trim(nhk, "0") == "" {
		return candidate, errors.New("NHK identity missing; never merge by name alone")
	}
	institution, e := field(text, `LEMBAGA`)
	if e != nil || strings.Trim(institution, "-—– ") == "" {
		return candidate, errors.New("institution missing or ambiguous")
	}
	position, e := field(text, `(?:2\.\s*)?JABATAN`)
	if e != nil || strings.Trim(position, "-—– ") == "" {
		return candidate, errors.New("historical position missing or ambiguous")
	}
	for _, value := range []string{name, institution, position} {
		if len([]rune(value)) > 250 || strings.ContainsFunc(value, unicode.IsControl) {
			return candidate, errors.New("unexpected report text")
		}
	}
	assets := map[string]*string{}
	known := new(big.Int)
	complete := true
	for _, category := range sourceCategories {
		amount, e := value(text, category.label, false)
		if e != nil {
			return candidate, fmt.Errorf("%s: %w", category.key, e)
		}
		assets[category.key] = amount
		if amount == nil {
			complete = false
		} else {
			n, _ := new(big.Int).SetString(*amount, 10)
			known.Add(known, n)
		}
	}
	total, e := value(text, `SUB\s*TOTAL`, false)
	if e != nil || total == nil {
		return candidate, errors.New("explicit asset subtotal required")
	}
	debt, e := value(text, `III\.?\s+H?UTANG`, false)
	if e != nil || debt == nil {
		return candidate, errors.New("explicit debt required; missing is not zero")
	}
	net, e := value(text, `IV\.?\s+TOTAL HARTA KEKAYAAN\s*\(II\s*-\s*III\)`, true)
	if e != nil || net == nil {
		return candidate, errors.New("explicit net worth required")
	}
	subtotal, _ := new(big.Int).SetString(*total, 10)
	d, _ := new(big.Int).SetString(*debt, 10)
	n, _ := new(big.Int).SetString(*net, 10)
	if known.Cmp(subtotal) > 0 || complete && known.Cmp(subtotal) != 0 || new(big.Int).Sub(subtotal, d).Cmp(n) != 0 {
		return candidate, errors.New("asset/debt/net arithmetic conflict; do not repair by guessing")
	}
	date := submitted.Format(time.DateOnly)
	candidate = Candidate{RecordKey: "kpk-nhk" + nhk + "-" + strings.ToLower(period[1]) + "-" + period[2] + "-" + strings.ReplaceAll(date, "-", ""), Identity: Identity{"KPK-NHK", nhk, name}, Year: year, SubmittedAt: date, Kind: period[1], Institution: institution, Position: position, Assets: assets, AssetTotal: *total, Debt: *debt, NetWorth: *net, SourceLocator: "HTML report header, identity block and summary categories A–F / subtotal / III / IV"}
	return candidate, nil
}
func field(text, label string) (string, error) {
	label = strings.ReplaceAll(label, `\s`, `[ \t]`)
	matches := regexp.MustCompile(`(?mi)^[ \t]*`+label+`[ \t]*:[ \t]*([^\n]+)$`).FindAllStringSubmatch(text, -1)
	if len(matches) != 1 {
		return "", errors.New("one explicit field required")
	}
	return strings.TrimSpace(matches[0][1]), nil
}
func value(text, label string, signed bool) (*string, error) {
	label = strings.ReplaceAll(label, `\s`, `[ \t]`)
	matches := regexp.MustCompile(`(?mi)^[ \t]*`+label+`[ \t]*:?[ \t]*(?:Rp\.?[ \t]*)?([^\n]+)$`).FindAllStringSubmatch(text, -1)
	if len(matches) != 1 {
		return nil, errors.New("one explicit summary value required")
	}
	raw := strings.TrimSpace(matches[0][1])
	if strings.Trim(raw, "-—– ") == "" {
		return nil, nil
	}
	if !moneyPattern.MatchString(raw) || !signed && strings.HasPrefix(raw, "-") {
		return nil, errors.New("integer rupiah format required")
	}
	normalized := strings.ReplaceAll(raw, ".", "")
	digits := strings.TrimPrefix(normalized, "-")
	if len(digits) > 24 || strings.HasPrefix(digits, "0") && digits != "0" || normalized == "-0" {
		return nil, errors.New("invalid integer rupiah")
	}
	return &normalized, nil
}
func indonesianDate(raw string) (time.Time, error) {
	months := map[string]time.Month{"januari": 1, "februari": 2, "maret": 3, "april": 4, "mei": 5, "juni": 6, "juli": 7, "agustus": 8, "september": 9, "oktober": 10, "november": 11, "desember": 12}
	fields := strings.Fields(strings.ToLower(raw))
	if len(fields) != 3 {
		return time.Time{}, errors.New("explicit Indonesian date required")
	}
	day, e := strconv.Atoi(fields[0])
	if e != nil {
		return time.Time{}, e
	}
	year, e := strconv.Atoi(fields[2])
	month, ok := months[fields[1]]
	if e != nil || !ok {
		return time.Time{}, errors.New("invalid date")
	}
	date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if date.Day() != day || date.Month() != month || date.Year() != year {
		return time.Time{}, errors.New("invalid calendar date")
	}
	return date, nil
}
func documentText(root *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "noscript", "input", "textarea":
				return
			}
		}
		block := n.Type == html.ElementNode && strings.Contains("|div|p|h1|h2|h3|h4|tr|li|table|section|br|", "|"+n.Data+"|")
		if block {
			b.WriteByte('\n')
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if block {
			b.WriteByte('\n')
		}
	}
	walk(root)
	lines := []string{}
	for _, line := range strings.Split(b.String(), "\n") {
		if trimmed := strings.Join(strings.Fields(line), " "); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return strings.Join(lines, "\n")
}
func hasGate(root *html.Node) bool {
	gated := false
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if n.Data == "input" && a.Key == "type" && strings.EqualFold(a.Val, "password") {
					gated = true
				}
				if (a.Key == "class" || a.Key == "id") && (strings.Contains(strings.ToLower(a.Val), "g-recaptcha") || strings.Contains(strings.ToLower(a.Val), "h-captcha")) {
					gated = true
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(root)
	return gated
}
