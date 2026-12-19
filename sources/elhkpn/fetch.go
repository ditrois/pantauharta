package elhkpn

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const LandingURL = "https://elhkpn.kpk.go.id/portal/user/login"
const MaxBytes int64 = 4 << 20
const UserAgent = "PantauHarta/0.2 (+https://github.com/ditrois/pantauharta; public-source-review)"

var previewPath = regexp.MustCompile(`^/portal/user/PreviewAnnoun/[A-Za-z0-9_+=/-]{1,1000}$`)

type Fetcher struct{ client *http.Client }

func NewFetcher() *Fetcher {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.MaxConnsPerHost = 1
	transport.ResponseHeaderTimeout = 15 * time.Second
	transport.TLSHandshakeTimeout = 10 * time.Second
	return &Fetcher{client: &http.Client{Transport: transport, Timeout: 25 * time.Second}}
}
func PublicURL(raw string) (string, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Host != "elhkpn.kpk.go.id" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Opaque != "" || u.RawPath != "" {
		return "", errors.New("only explicit public HTTPS elhkpn.kpk.go.id URLs without query/auth/encoded path are supported")
	}
	if u.Path != "/" && u.Path != "/portal/user/login" && !previewPath.MatchString(u.Path) {
		return "", errors.New("unsupported public path; no search POST, timer, authentication or guessed endpoint")
	}
	u.Fragment = ""
	u.RawFragment = ""
	return u.String(), nil
}
func (f *Fetcher) Fetch(ctx context.Context, rawURL string, now time.Time) (Result, error) {
	return f.fetch(ctx, rawURL, now, nil, false)
}
func (f *Fetcher) FetchPDF(ctx context.Context, rawURL string, now time.Time, extract PDFExtractor) (Result, error) {
	return f.fetch(ctx, rawURL, now, extract, true)
}
func (f *Fetcher) fetch(ctx context.Context, rawURL string, now time.Time, extract PDFExtractor, pdf bool) (Result, error) {
	validate := PublicURL
	accept := "text/html"
	if pdf {
		validate = PDFSourceURL
		accept = "application/pdf"
	}
	source, e := validate(rawURL)
	if e != nil {
		return Result{}, e
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if e != nil {
		return Result{}, e
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", accept)
	client := *f.client
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("redirect limit exceeded")
		}
		_, err := validate(r.URL.String())
		return err
	}
	response, e := client.Do(req)
	if e != nil {
		return Result{}, fmt.Errorf("public GET failed: %w", e)
	}
	defer response.Body.Close()
	if response.StatusCode == 401 || response.StatusCode == 403 || response.StatusCode == 429 {
		return Result{Schema: "elhkpn-candidates-v1", State: "access_required", Reason: fmt.Sprintf("HTTP %d; no retry, login or CAPTCHA bypass attempted", response.StatusCode), SourceURL: source, ProcessedAt: now.UTC().Format(time.RFC3339), FetchedAt: now.UTC().Format(time.RFC3339), Acquisition: "anonymous_public_get", Coverage: "single_public_document_only", RequiresReview: true, Candidates: []Candidate{}}, nil
	}
	if response.StatusCode != 200 {
		return Result{}, fmt.Errorf("public GET returned HTTP %d; not data or availability evidence", response.StatusCode)
	}
	kind, _, e := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if e != nil || kind != accept {
		return Result{}, fmt.Errorf("expected %s; refusing mismatched content type", accept)
	}
	body, e := io.ReadAll(io.LimitReader(response.Body, MaxBytes+1))
	if e != nil {
		return Result{}, e
	}
	if int64(len(body)) > MaxBytes {
		return Result{}, errors.New("source exceeds 4 MiB limit")
	}
	finalURL, e := validate(response.Request.URL.String())
	if e != nil {
		return Result{}, e
	}
	var result Result
	if pdf {
		result, e = ParsePDF(ctx, body, finalURL, now, extract)
	} else {
		result, e = Parse(body, finalURL, now)
	}
	result.Acquisition = "anonymous_public_get"
	if pdf {
		result.Acquisition = "anonymous_public_pdf_get"
	}
	result.FetchedAt = now.UTC().Format(time.RFC3339)
	return result, e
}
func receipt(body []byte, source string, now time.Time) Result {
	sum := sha256.Sum256(body)
	return Result{Schema: "elhkpn-candidates-v1", State: "unsupported", SourceURL: source, ProcessedAt: now.UTC().Format(time.RFC3339), Acquisition: "offline_saved_html", SHA256: hex.EncodeToString(sum[:]), Coverage: "single_public_document_only", RequiresReview: true, Candidates: []Candidate{}}
}
func isLanding(source string) bool {
	u, _ := url.Parse(source)
	return u != nil && (u.Path == "/" || strings.TrimSuffix(u.Path, "/") == "/portal/user/login")
}
