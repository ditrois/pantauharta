package catalog

import (
	"bytes"
	"encoding/json"
	"os"
	"pantauharta/data"
	"path/filepath"
	"testing"
)

func TestImportWriteReadbackAndLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog.json")
	if e := os.WriteFile(path, data.JSON, 0600); e != nil {
		t.Fatal(e)
	}
	batch := fixture(t)
	batch.Reports[0].ID = "isolated-test-2018"
	batch.Reports[0].Year = 2018
	raw, _ := json.Marshal(batch)
	dry, e := Import(path, raw, false, testTime)
	if e != nil || dry.AddedReports != 1 {
		t.Fatal("dry-run", e)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(after, data.JSON) {
		t.Fatal("dry-run mutated source")
	}
	result, e := Import(path, raw, true, testTime)
	if e != nil || result.Reports != 2 {
		t.Fatal("write", e)
	}
	saved, _ := os.ReadFile(path)
	if _, e = Parse(saved, testTime); e != nil {
		t.Fatal(e)
	}
	if _, e = Import(path, raw, true, testTime); e != nil {
		t.Fatal(e)
	}
	again, _ := os.ReadFile(path)
	if !bytes.Equal(again, saved) {
		t.Fatal("retry mutated history")
	}
	os.WriteFile(path+".lock", []byte("busy"), 0600)
	if _, e = Import(path, raw, true, testTime); e == nil {
		t.Fatal("lock ignored")
	}
	again, _ = os.ReadFile(path)
	if !bytes.Equal(again, saved) {
		t.Fatal("locked write changed catalog")
	}
}
func TestConflictingImportLeavesAllBytesUntouched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog.json")
	os.WriteFile(path, data.JSON, 0600)
	batch := fixture(t)
	batch.Reports[0].Source.Note = "Conflict"
	raw, _ := json.Marshal(batch)
	if _, e := Import(path, raw, true, testTime); e == nil {
		t.Fatal("conflict accepted")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(after, data.JSON) {
		t.Fatal("conflict overwrote source")
	}
	if _, e := os.Stat(path + ".lock"); !os.IsNotExist(e) {
		t.Fatal("owned lock not released")
	}
}
