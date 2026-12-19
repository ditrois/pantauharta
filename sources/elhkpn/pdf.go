package elhkpn

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/url"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

// Explicit reviewed source, not permission to crawl arbitrary institution URLs.
const BawasluPilotPDF = "https://www.bawaslu.go.id/sites/default/files/Pengumuman_Harta_Kekayaan_LHKPN_Sekjen%202019.pdf"

type PDFExtractor func(context.Context, []byte) ([]byte, error)

func PDFSourceURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("invalid PDF source URL")
	}
	u.Fragment = ""
	u.RawFragment = ""
	if u.String() == BawasluPilotPDF {
		return u.String(), nil
	}
	if source, err := PublicURL(raw); err == nil && !isLanding(source) {
		return source, nil
	}
	return "", errors.New("PDF source must be an explicit KPK preview URL or the exact reviewed Bawaslu pilot document")
}

// Poppler invokes only an installed trusted executable, with fixed arguments and
// stdin bytes. No shell, source-supplied arguments, OCR or password interaction.
func Poppler(executable string) PDFExtractor {
	if executable == "" {
		executable = "pdftotext"
	}
	return func(parent context.Context, body []byte) ([]byte, error) {
		ctx, cancel := context.WithTimeout(parent, 15*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, executable, "-layout", "-enc", "UTF-8", "-", "-")
		command.Stdin = bytes.NewReader(body)
		var output boundedText
		command.Stdout = &output
		command.Stderr = io.Discard // PDF diagnostics may quote source text.
		if err := command.Run(); err != nil {
			return nil, errors.New("PDF conversion failed; check trusted Poppler pdftotext installation and PDF (no password/OCR attempted)")
		}
		return output.buffer.Bytes(), nil
	}
}

// Do not embed bytes.Buffer: its promoted ReadFrom would let io.Copy bypass Write.
type boundedText struct{ buffer bytes.Buffer }

func (b *boundedText) Write(p []byte) (int, error) {
	if int64(b.buffer.Len()+len(p)) > MaxBytes {
		return 0, errors.New("extracted text exceeds 4 MiB limit")
	}
	return b.buffer.Write(p)
}

func ParsePDF(ctx context.Context, body []byte, rawURL string, now time.Time, extract PDFExtractor) (Result, error) {
	source, err := PDFSourceURL(rawURL)
	if err != nil {
		return Result{}, err
	}
	result := receipt(body, source, now)
	result.Acquisition = "offline_saved_pdf"
	result.ExtractionMethod = "pdftotext-layout-utf8"
	if int64(len(body)) > MaxBytes || !bytes.HasPrefix(body, []byte("%PDF-")) {
		return result, errors.New("expected a PDF file no larger than 4 MiB; do not relabel HTML/text as PDF")
	}
	if extract == nil {
		return result, errors.New("a trusted PDF text extractor is required")
	}
	text, err := extract(ctx, body)
	if err != nil {
		return result, err
	}
	if int64(len(text)) > MaxBytes || !utf8.Valid(text) {
		return result, errors.New("invalid or oversized extracted UTF-8 text")
	}
	hash := sha256.Sum256(text)
	result.ExtractedTextSHA256 = hex.EncodeToString(hash[:])
	// Preserve line boundaries: never join a missing value to the next field.
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(string(text), "\f", "\n"), "\n") {
		if line = strings.Join(strings.Fields(line), " "); line != "" {
			lines = append(lines, line)
		}
	}
	candidate, err := parseReport(strings.Join(lines, "\n"), now)
	if err != nil {
		result.State = "held"
		result.Reason = err.Error()
		return result, nil
	}
	candidate.SourceLocator = "PDF text layer: report header, identity and summary A–F / subtotal / III / IV; confirm page positions against rendered PDF"
	result.State = "candidates"
	result.Candidates = []Candidate{candidate}
	return result, nil
}
