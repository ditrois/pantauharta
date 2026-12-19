package catalog

import (
	"encoding/json"
	"pantauharta/data"
	"reflect"
	"strings"
	"testing"
	"time"
)

var testTime = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

func fixture(t *testing.T) Catalog {
	t.Helper()
	c, e := Parse(data.JSON, testTime)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func stringPtr(s string) *string { return &s }
func TestValidation(t *testing.T) {
	for name, change := range map[string]func(*Catalog){
		"duplicate identity":       func(c *Catalog) { c.Officials = append(c.Officials, c.Officials[0]) },
		"unsafe slug":              func(c *Catalog) { c.Officials[0].ID = "../secret" },
		"duplicate report":         func(c *Catalog) { c.Reports = append(c.Reports, c.Reports[0]) },
		"unknown identity":         func(c *Catalog) { c.Reports[0].OfficialID = "not-matched" },
		"future year":              func(c *Catalog) { c.Reports[0].Year = 2999 },
		"invalid calendar date":    func(c *Catalog) { c.Reports[0].SubmittedAt = "2020-02-30" },
		"submission before year":   func(c *Catalog) { c.Reports[0].Year = 2021 },
		"unsupported kind":         func(c *Catalog) { c.Reports[0].Kind = "guessed" },
		"decimal currency":         func(c *Catalog) { c.Reports[0].Debt = "1.5" },
		"negative debt":            func(c *Catalog) { c.Reports[0].Debt = "-1" },
		"separated currency":       func(c *Catalog) { c.Reports[0].Debt = "500,000,000" },
		"wrong net":                func(c *Catalog) { c.Reports[0].NetWorth = "1" },
		"wrong known subtotal":     func(c *Catalog) { c.Reports[0].Assets["land"] = stringPtr("999999999999") },
		"wrong complete subtotal":  func(c *Catalog) { c.Reports[0].Assets["other"] = stringPtr("1") },
		"missing category":         func(c *Catalog) { delete(c.Reports[0].Assets, "other") },
		"extra category":           func(c *Catalog) { c.Reports[0].Assets["private"] = nil },
		"future review":            func(c *Catalog) { c.Reports[0].Source.ReviewedAt = "2999-01-01" },
		"review before submission": func(c *Catalog) { c.Reports[0].Source.ReviewedAt = "2019-01-01" },
		"insecure source":          func(c *Catalog) { c.Reports[0].Source.URL = "http://bawaslu.go.id/a.pdf" },
		"unofficial host":          func(c *Catalog) { c.Reports[0].Source.URL = "https://bawaslu.go.id.evil.test/a" },
		"unsafe URL":               func(c *Catalog) { c.Reports[0].Source.URL = "javascript:alert(1)" },
		"source password":          func(c *Catalog) { c.Reports[0].Source.URL = "https://secret@bawaslu.go.id/a" },
		"nonstandard port":         func(c *Catalog) { c.Reports[0].Source.URL = "https://bawaslu.go.id:8000/a" },
		"no pages":                 func(c *Catalog) { c.Reports[0].Source.Pages = nil },
		"duplicate pages":          func(c *Catalog) { c.Reports[0].Source.Pages = []int{1, 1} },
		"invalid pages":            func(c *Catalog) { c.Reports[0].Source.Pages = []int{0} },
		"same period another ID":   func(c *Catalog) { r := c.Reports[0]; r.ID = "conflict"; c.Reports = append(c.Reports, r) },
	} {
		t.Run(name, func(t *testing.T) {
			c := fixture(t)
			change(&c)
			if e := c.Validate(testTime); e == nil {
				t.Fatal("invalid data accepted")
			}
		})
	}
}
func TestRejectExtraPrivateFields(t *testing.T) {
	raw := strings.Replace(string(data.JSON), `"name": "Gunawan Suswantoro",`, `"name": "Gunawan Suswantoro", "nik": "private",`, 1)
	if _, e := Parse([]byte(raw), testTime); e == nil {
		t.Fatal("private field accepted")
	}
}
func TestRejectMultipleDocuments(t *testing.T) {
	if _, e := Parse(append(data.JSON, data.JSON...), testTime); e == nil {
		t.Fatal("trailing document accepted")
	}
}
func TestExactMoneyAndNull(t *testing.T) {
	c := fixture(t)
	if c.Reports[0].Assets["other"] != nil {
		t.Fatal("unknown converted to zero")
	}
	if Rupiah("9007199254740993") != "Rp9.007.199.254.740.993" {
		t.Fatal("integer precision lost")
	}
	if CompareMoney("9007199254740993", "9007199254740992") != 1 {
		t.Fatal("comparison precision")
	}
	if Percent("1", "0") != 0 {
		t.Fatal("divide by zero")
	}
}
func TestNegativeNetAllowed(t *testing.T) {
	c := fixture(t)
	c.Reports[0].Debt = "7000000000"
	c.Reports[0].NetWorth = "-111096900"
	if e := c.Validate(testTime); e != nil {
		t.Fatal(e)
	}
}
func TestMergeIdempotentAndConflictSafe(t *testing.T) {
	c := fixture(t)
	result, e := Merge(c, fixture(t), testTime)
	if e != nil || !reflect.DeepEqual(result, c) {
		t.Fatal("identical import not idempotent")
	}
	in := fixture(t)
	in.Officials[0].Name = "Different person"
	if _, e = Merge(c, in, testTime); e == nil {
		t.Fatal("identity overwrite")
	}
	in = fixture(t)
	in.Reports[0].Source.Note = "Conflicting note"
	if _, e = Merge(c, in, testTime); e == nil {
		t.Fatal("history overwrite")
	}
}
func TestNewHistoryDoesNotMutateOriginal(t *testing.T) {
	c := fixture(t)
	in := fixture(t)
	in.Reports[0].ID = "fixture-2018"
	in.Reports[0].Year = 2018
	result, e := Merge(c, in, testTime)
	if e != nil || len(result.Reports) != 2 || len(c.Reports) != 1 {
		t.Fatal("append history failed")
	}
	if result.History(c.Officials[0].ID)[0].Year != 2019 {
		t.Fatal("latest selection")
	}
}
func TestSameNamesNeverMerge(t *testing.T) {
	c := fixture(t)
	in := fixture(t)
	in.Officials[0].ID = "different-person"
	in.Reports[0].OfficialID = "different-person"
	in.Reports[0].ID = "different-report"
	merged, e := Merge(c, in, testTime)
	if e != nil || len(merged.Officials) != 2 {
		t.Fatal("name-only merge")
	}
}
func TestSearchFiltersAndTies(t *testing.T) {
	c := fixture(t)
	for _, f := range []Filters{{Query: "gunawan"}, {Query: " SUSWANTORO "}, {Year: "2019"}, {Institution: InstitutionSlug(c.Reports[0].Institution)}, {Sort: "worth"}} {
		if len(c.Search(f)) != 1 {
			t.Fatalf("no result: %+v", f)
		}
	}
	for _, f := range []Filters{{Query: "missing"}, {Year: "2024"}, {Institution: "other"}} {
		if len(c.Search(f)) != 0 {
			t.Fatal("filter not applied")
		}
	}
}
func TestSlugCollisionSafe(t *testing.T) {
	if InstitutionSlug("AB-CD") == InstitutionSlug("AB CD") {
		t.Fatal("institution identity collision")
	}
}
func TestEncodeRoundTrip(t *testing.T) {
	c := fixture(t)
	raw, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Parse(raw, testTime); e != nil {
		t.Fatal(e)
	}
}

func TestHistoricalFiltersKeepMatchingReportContext(t *testing.T) {
	c := fixture(t)
	old := c.Reports[0]
	old.ID = "fixture-2018"
	old.Year = 2018
	old.Institution = "Instansi Historis Uji"
	c.Reports = append(c.Reports, old)
	for _, f := range []Filters{{Year: "2018"}, {Institution: InstitutionSlug(old.Institution)}} {
		cards := c.Search(f)
		if len(cards) != 1 || cards[0].Report.Year != 2018 {
			t.Fatal("historical context lost")
		}
	}
	if len(c.Years()) != 2 {
		t.Fatal("historical year not discoverable")
	}
}
