package middleware

import (
	"go.laravel.com/web"
	"net/url"
	"pantauharta/services"
	"regexp"
	"strings"
)

const CSP = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

type PublicHeaders struct{}

var trailingPage = regexp.MustCompile(`^/(pejabat|instansi|metodologi)(/[a-z0-9-]+)*/$`)

func (PublicHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	var res *web.Response
	// Laravel normalizes URL.Path before middleware; RequestURI retains the requested slash.
	original, err := url.ParseRequestURI(r.RequestURI)
	if err == nil && (r.Method == "GET" || r.Method == "HEAD") && strings.HasSuffix(original.EscapedPath(), "/") && trailingPage.MatchString(original.Path) {
		target := strings.TrimSuffix(original.Path, "/")
		if original.RawQuery != "" {
			target += "?" + original.RawQuery
		}
		res = web.Redirect(target).WithStatus(301)
	} else {
		res = next(r)
	}
	res.WithHeader("X-Content-Type-Options", "nosniff").WithHeader("Referrer-Policy", "strict-origin-when-cross-origin").WithHeader("X-Frame-Options", "DENY").WithHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if res.Header.Get("Content-Security-Policy") == "" {
		res.WithHeader("Content-Security-Policy", CSP)
	}
	if !services.From(r).Indexable || r.URL.RawQuery != "" || res.Status >= 400 || strings.HasPrefix(r.URL.Path, "/data/") {
		res.WithHeader("X-Robots-Tag", "noindex, follow")
	}
	if res.Header.Get("Cache-Control") == "" {
		res.WithHeader("Cache-Control", "no-store, private")
	}
	return res
}
