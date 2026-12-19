package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"time"
)

type ImportResult struct {
	Mode         string `json:"mode"`
	AddedReports int    `json:"addedReports"`
	Reports      int    `json:"reports"`
	Officials    int    `json:"officials"`
}

func Import(path string, incoming []byte, write bool, now time.Time) (ImportResult, error) {
	result := ImportResult{Mode: "dry-run"}
	if write {
		result.Mode = "write"
	}
	batch, e := Parse(incoming, now)
	if e != nil {
		return result, e
	}
	if write {
		lock, e := os.OpenFile(path+".lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return result, fmt.Errorf("catalog lock: %w", e)
		}
		defer os.Remove(path + ".lock")
		defer lock.Close()
	}
	before, e := os.ReadFile(path)
	if e != nil {
		return result, e
	}
	current, e := Parse(before, now)
	if e != nil {
		return result, e
	}
	merged, e := Merge(current, batch, now)
	if e != nil {
		return result, e
	}
	result.AddedReports = len(merged.Reports) - len(current.Reports)
	result.Reports = len(merged.Reports)
	result.Officials = len(merged.Officials)
	if !write || reflect.DeepEqual(current, merged) {
		return result, nil
	}
	raw, e := json.MarshalIndent(merged, "", "  ")
	if e != nil {
		return result, e
	}
	raw = append(raw, '\n')
	temp, e := os.CreateTemp(filepath.Dir(path), ".catalog-*.tmp")
	if e != nil {
		return result, e
	}
	defer os.Remove(temp.Name())
	if _, e = temp.Write(raw); e != nil {
		temp.Close()
		return result, e
	}
	if e = temp.Sync(); e != nil {
		temp.Close()
		return result, e
	}
	if e = temp.Close(); e != nil {
		return result, e
	}
	latest, e := os.ReadFile(path)
	if e != nil {
		return result, e
	}
	if !bytes.Equal(before, latest) {
		return result, fmt.Errorf("catalog changed; import refused")
	}
	if e = os.Rename(temp.Name(), path); e != nil {
		return result, e
	}
	saved, e := os.ReadFile(path)
	if e != nil {
		return result, e
	}
	if !bytes.Equal(saved, raw) {
		return result, fmt.Errorf("saved catalog readback mismatch")
	}
	return result, nil
}
