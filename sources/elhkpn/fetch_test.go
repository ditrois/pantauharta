package elhkpn

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fakeResponse(req *http.Request, status int, kind, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{kind}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}
}

func TestPublicURL(t *testing.T) {
	for _, url := range []string{LandingURL, LandingURL + "#", reportURL + "#page=1", "https://elhkpn.kpk.go.id/"} {
		if _, e := PublicURL(url); e != nil {
			t.Errorf("valid %s: %v", url, e)
		}
	}
	for _, url := range []string{"http://elhkpn.kpk.go.id/portal/user/login", "https://127.0.0.1/", "https://elhkpn.kpk.go.id.evil.test/", "https://user:pass@elhkpn.kpk.go.id/", "https://elhkpn.kpk.go.id:443/", "https://elhkpn.kpk.go.id/portal/user/login?", "https://elhkpn.kpk.go.id/portal/user/login?token=secret", "https://elhkpn.kpk.go.id/portal/user/check_search_announ", "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/", "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/%2e%2e/login", "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/abc/../login", "https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/%61bc", "https://elhkpn.kpk.go.id/portal/user/auth", "file:///tmp/report.html"} {
		if _, e := PublicURL(url); e == nil {
			t.Errorf("unsafe URL accepted: %s", url)
		}
	}
}

func TestFetchAnonymousSingleDocument(t *testing.T) {
	f := NewFetcher()
	calls := 0
	f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != "GET" || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" || req.Header.Get("User-Agent") != UserAgent {
			t.Fatalf("unexpected request: %+v", req)
		}
		r := fakeResponse(req, 200, "text/html; charset=UTF-8", reportHTML)
		r.Header.Set("Set-Cookie", "ignored=secret")
		return r, nil
	})
	r, e := f.Fetch(context.Background(), reportURL, testNow)
	if e != nil || r.State != "candidates" || r.Acquisition != "anonymous_public_get" || r.FetchedAt == "" || calls != 1 || f.client.Jar != nil {
		t.Fatalf("%+v %v calls=%d", r, e, calls)
	}
}

func TestHTTPFailuresAndLimits(t *testing.T) {
	for _, status := range []int{401, 403, 429, 404, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			f := NewFetcher()
			calls := 0
			f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				return fakeResponse(req, status, "text/html", "barrier"), nil
			})
			r, e := f.Fetch(context.Background(), reportURL, testNow)
			if status == 401 || status == 403 || status == 429 {
				if e != nil || r.State != "access_required" || len(r.Candidates) != 0 {
					t.Fatalf("%+v %v", r, e)
				}
			} else if e == nil {
				t.Fatal("failure mistaken for data")
			}
			if calls != 1 {
				t.Fatal("retried blocked request")
			}
		})
	}
	for name, kind := range map[string]string{"PDF": "application/pdf", "JSON": "application/json", "missing": ""} {
		t.Run(name, func(t *testing.T) {
			f := NewFetcher()
			f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) { return fakeResponse(req, 200, kind, reportHTML), nil })
			if _, e := f.Fetch(context.Background(), reportURL, testNow); e == nil {
				t.Fatal("non-HTML accepted")
			}
		})
	}
	f := NewFetcher()
	f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return fakeResponse(req, 200, "text/html", strings.Repeat("x", int(MaxBytes+1))), nil
	})
	if _, e := f.Fetch(context.Background(), reportURL, testNow); e == nil {
		t.Fatal("oversized response accepted")
	}
}

func TestRedirectGuards(t *testing.T) {
	for name, target := range map[string]string{"offhost": "https://example.com/", "auth": "https://elhkpn.kpk.go.id/portal/user/auth", "loop": reportURL} {
		t.Run(name, func(t *testing.T) {
			f := NewFetcher()
			calls := 0
			f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				r := fakeResponse(req, 302, "text/html", "")
				r.Header.Set("Location", target)
				return r, nil
			})
			if _, e := f.Fetch(context.Background(), reportURL, testNow); e == nil {
				t.Fatal("unsafe redirect accepted")
			}
			if name != "loop" && calls != 1 || calls > 3 {
				t.Fatalf("wrong redirect count %d", calls)
			}
		})
	}
	f := NewFetcher()
	f.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() == reportURL {
			r := fakeResponse(req, 302, "text/html", "")
			r.Header.Set("Location", LandingURL)
			return r, nil
		}
		return fakeResponse(req, 200, "text/html", reportHTML), nil
	})
	r, e := f.Fetch(context.Background(), reportURL, testNow)
	if e != nil || r.State != "access_required" || r.SourceURL != LandingURL {
		t.Fatalf("login redirect not detected: %+v %v", r, e)
	}
}
