package catalog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Official struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	IdentityBasis string `json:"identityBasis"`
}
type Source struct {
	URL        string `json:"url"`
	Publisher  string `json:"publisher"`
	Pages      []int  `json:"pages"`
	ReviewedAt string `json:"reviewedAt"`
	Note       string `json:"note"`
}
type Report struct {
	ID          string             `json:"id"`
	OfficialID  string             `json:"officialId"`
	Year        int                `json:"year"`
	SubmittedAt string             `json:"submittedAt"`
	Kind        string             `json:"kind"`
	Institution string             `json:"institution"`
	Position    string             `json:"position"`
	Assets      map[string]*string `json:"assets"`
	AssetTotal  string             `json:"assetTotal"`
	Debt        string             `json:"debt"`
	NetWorth    string             `json:"netWorth"`
	Source      Source             `json:"source"`
}
type Catalog struct {
	SchemaVersion int        `json:"schemaVersion"`
	Officials     []Official `json:"officials"`
	Reports       []Report   `json:"reports"`
}
type Category struct{ Key, Name string }

var Categories = []Category{{"land", "Tanah dan bangunan"}, {"transport", "Transportasi dan mesin"}, {"movable", "Harta bergerak lainnya"}, {"securities", "Surat berharga"}, {"cash", "Kas dan setara kas"}, {"other", "Harta lainnya"}}
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var integerPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,23})$`)
var signedPattern = regexp.MustCompile(`^(0|-?[1-9][0-9]{0,23})$`)

func Parse(raw []byte, now time.Time) (Catalog, error) {
	var c Catalog
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil {
		return c, fmt.Errorf("catalog JSON: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return c, errors.New("one catalog document required")
	}
	return c, c.Validate(now)
}
func (c Catalog) Validate(now time.Time) error {
	if c.SchemaVersion != 1 || c.Officials == nil || c.Reports == nil {
		return errors.New("unsupported schema or missing arrays")
	}
	ids, reports, periods := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, o := range c.Officials {
		if !slugPattern.MatchString(o.ID) || len(o.ID) > 100 || ids[o.ID] || !validText(o.Name, 250) || !validText(o.IdentityBasis, 500) {
			return errors.New("invalid/duplicate official identity")
		}
		ids[o.ID] = true
	}
	for _, r := range c.Reports {
		if !validText(r.ID, 150) || reports[r.ID] || !ids[r.OfficialID] {
			return errors.New("invalid/duplicate report or unknown official")
		}
		reports[r.ID] = true
		if r.Year < 1999 || r.Year > now.Year() || !validDate(r.SubmittedAt, now) || r.SubmittedAt[:4] < strconv.Itoa(r.Year) {
			return errors.New("invalid report year/date")
		}
		if (r.Kind != "Periodik" && r.Kind != "Khusus") || !validText(r.Institution, 250) || !validText(r.Position, 250) {
			return errors.New("invalid report context")
		}
		period := r.OfficialID + "/" + strconv.Itoa(r.Year) + "/" + r.Kind
		if periods[period] {
			return errors.New("same-period reports require reconciliation")
		}
		periods[period] = true
		if len(r.Assets) != len(Categories) {
			return errors.New("all six asset categories required")
		}
		known, complete := new(big.Int), true
		for _, category := range Categories {
			value, ok := r.Assets[category.Key]
			if !ok {
				return errors.New("missing asset category")
			}
			if value == nil {
				complete = false
				continue
			}
			if !integerPattern.MatchString(*value) {
				return errors.New("integer rupiah required")
			}
			known.Add(known, integer(*value))
		}
		if !integerPattern.MatchString(r.AssetTotal) || !integerPattern.MatchString(r.Debt) || !signedPattern.MatchString(r.NetWorth) {
			return errors.New("invalid totals")
		}
		if known.Cmp(integer(r.AssetTotal)) > 0 || (complete && known.Cmp(integer(r.AssetTotal)) != 0) {
			return errors.New("asset subtotal mismatch")
		}
		if new(big.Int).Sub(integer(r.AssetTotal), integer(r.Debt)).Cmp(integer(r.NetWorth)) != 0 {
			return errors.New("net worth mismatch")
		}
		u, err := url.Parse(r.Source.URL)
		if err != nil || u.Scheme != "https" || !strings.HasSuffix(strings.ToLower(u.Hostname()), ".go.id") || u.User != nil || u.Port() != "" || u.Hostname() == "" {
			return errors.New("official HTTPS source required")
		}
		if !validText(r.Source.Publisher, 250) || !validText(r.Source.Note, 1000) || !validDate(r.Source.ReviewedAt, now) || r.Source.ReviewedAt < r.SubmittedAt || len(r.Source.Pages) == 0 {
			return errors.New("invalid source evidence")
		}
		pages := map[int]bool{}
		for _, p := range r.Source.Pages {
			if p < 1 || pages[p] {
				return errors.New("invalid source pages")
			}
			pages[p] = true
		}
	}
	return nil
}
func validText(s string, max int) bool {
	return strings.TrimSpace(s) != "" && len([]rune(s)) <= max && !strings.ContainsFunc(s, unicode.IsControl)
}
func validDate(s string, now time.Time) bool {
	t, e := time.Parse(time.DateOnly, s)
	return e == nil && t.Format(time.DateOnly) == s && !t.After(now)
}
func integer(s string) *big.Int { n, _ := new(big.Int).SetString(s, 10); return n }
func Rupiah(s string) string {
	negative := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if negative {
		s = "−" + s
	}
	return "Rp" + s
}
func Compact(s string) string {
	n := integer(s)
	for _, unit := range []struct {
		value int64
		label string
	}{{1000000000000, "triliun"}, {1000000000, "miliar"}, {1000000, "juta"}} {
		if n.Cmp(big.NewInt(unit.value)) >= 0 {
			f, _ := new(big.Rat).SetFrac(n, big.NewInt(unit.value)).Float64()
			return "Rp" + strings.ReplaceAll(fmt.Sprintf("%.2f", f), ".", ",") + " " + unit.label
		}
	}
	return Rupiah(s)
}
func CompareMoney(a, b string) int { return integer(a).Cmp(integer(b)) }
func Percent(value, total string) float64 {
	if integer(total).Sign() == 0 {
		return 0
	}
	f, _ := new(big.Rat).SetFrac(integer(value), integer(total)).Float64()
	return f * 100
}
func InstitutionSlug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
	}
	hash := sha256.Sum256([]byte(name))
	return strings.Trim(b.String(), "-") + "-" + hex.EncodeToString(hash[:3])
}
func (c Catalog) History(id string) []Report {
	result := []Report{}
	for _, r := range c.Reports {
		if r.OfficialID == id {
			result = append(result, r)
		}
	}
	slices.SortFunc(result, func(a, b Report) int {
		if a.Year != b.Year {
			return b.Year - a.Year
		}
		return strings.Compare(b.SubmittedAt, a.SubmittedAt)
	})
	return result
}
func (c Catalog) Find(id string) (Official, bool) {
	for _, o := range c.Officials {
		if o.ID == id {
			return o, true
		}
	}
	return Official{}, false
}

type Card struct {
	Official Official
	Report   Report
}
type Filters struct {
	Query, Institution, Year, Sort string
	Page                           int
}

func (c Catalog) Search(f Filters) []Card {
	result := []Card{}
	q := strings.ToLower(strings.TrimSpace(f.Query))
	for _, o := range c.Officials {
		if !strings.Contains(strings.ToLower(o.Name), q) {
			continue
		}
		for _, r := range c.History(o.ID) {
			if f.Institution != "" && InstitutionSlug(r.Institution) != f.Institution || f.Year != "" && strconv.Itoa(r.Year) != f.Year {
				continue
			}
			result = append(result, Card{o, r})
			break
		}
	}
	slices.SortFunc(result, func(a, b Card) int {
		if f.Sort == "worth" {
			if n := CompareMoney(b.Report.NetWorth, a.Report.NetWorth); n != 0 {
				return n
			}
		}
		if n := strings.Compare(a.Official.Name, b.Official.Name); n != 0 {
			return n
		}
		return strings.Compare(a.Official.ID, b.Official.ID)
	})
	return result
}
func (c Catalog) Institutions() []string {
	names := map[string]bool{}
	for _, r := range c.Reports {
		names[r.Institution] = true
	}
	result := []string{}
	for name := range names {
		result = append(result, name)
	}
	slices.Sort(result)
	return result
}
func (c Catalog) Years() []int {
	years := map[int]bool{}
	for _, r := range c.Reports {
		years[r.Year] = true
	}
	result := []int{}
	for year := range years {
		result = append(result, year)
	}
	slices.Sort(result)
	slices.Reverse(result)
	return result
}
func Merge(current, incoming Catalog, now time.Time) (Catalog, error) {
	if e := current.Validate(now); e != nil {
		return current, e
	}
	if e := incoming.Validate(now); e != nil {
		return current, e
	}
	result := Catalog{1, slices.Clone(current.Officials), slices.Clone(current.Reports)}
	for _, o := range incoming.Officials {
		found := false
		for _, old := range result.Officials {
			if old.ID == o.ID {
				found = true
				if old != o {
					return current, errors.New("identity conflict; history preserved")
				}
			}
		}
		if !found {
			result.Officials = append(result.Officials, o)
		}
	}
	for _, r := range incoming.Reports {
		found := false
		for _, old := range result.Reports {
			if old.ID == r.ID {
				found = true
				a, _ := json.Marshal(old)
				b, _ := json.Marshal(r)
				if !bytes.Equal(a, b) {
					return current, errors.New("report conflict; history preserved")
				}
			}
		}
		if !found {
			result.Reports = append(result.Reports, r)
		}
	}
	return result, result.Validate(now)
}
