package elhkpn

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
)

// Stage creates an unreviewed candidate file, never an import-ready catalogue.
// It refuses existing paths (including symlinks) and restricted/empty results.
func Stage(path string, result Result) error {
	if result.State != "candidates" || len(result.Candidates) != 1 || !result.RequiresReview {
		return errors.New("only one unreviewed candidate can be staged; blocked results are not data")
	}
	body, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		_ = file.Close()
		if !complete {
			_ = os.Remove(path)
		}
	}()
	n, err := file.Write(body)
	if err != nil {
		return err
	}
	if n != len(body) {
		return io.ErrShortWrite
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	readback, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(body, readback) {
		return errors.New("candidate file readback mismatch")
	}
	complete = true
	return nil
}
