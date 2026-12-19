package services

import (
	"context"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"net/url"
	"pantauharta/catalog"
	"pantauharta/data"
	"regexp"
	"strings"
	"time"
)

type Services struct {
	Catalog     catalog.Catalog
	LoadError   error
	BaseURL     string
	Indexable   bool
	AnalyticsID string
}

var analyticsIDFormat = regexp.MustCompile(`^G-[A-Z0-9]{4,20}$`)

func New(env *config.Env, _ *laravel.App) Services {
	c, err := catalog.Parse(data.JSON, time.Now())
	base := strings.TrimRight(env.String("APP_URL", "http://127.0.0.1:4173"), "/")
	u, e := url.Parse(base)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" || (u.Scheme != "http" && u.Scheme != "https") {
		err = url.InvalidHostError("APP_URL must be an absolute site origin")
	}
	publishedOrigin := env.String("APP_ENV", "local") == "production" && e == nil && u.Scheme == "https" && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1"
	analyticsID := env.String("GA4_MEASUREMENT_ID", "")
	if !publishedOrigin || !analyticsIDFormat.MatchString(analyticsID) {
		analyticsID = ""
	}
	return Services{Catalog: c, LoadError: err, BaseURL: base, Indexable: env.Bool("SEO_INDEXABLE", false) && publishedOrigin, AnalyticsID: analyticsID}
}
func From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }
