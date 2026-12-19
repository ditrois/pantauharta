package bootstrap

import (
	"context"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"html/template"
	"pantauharta/catalog"
	"pantauharta/middleware"
	"pantauharta/resources"
	"pantauharta/routes"
	"pantauharta/services"
	"strings"
	"time"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Bare: routes.Web, Health: "/up"}, Views: resources.Views, Services: laravel.BuildServices(services.New),
		Configure: func(c *config.Config, e *config.Env) {
			c.App.Name = "PantauHarta"
			c.App.Env = config.Environment(e.String("APP_ENV", "local"))
			c.App.URL = e.String("APP_URL", "http://127.0.0.1:4173")
			c.Server.Host = e.String("SERVER_HOST", "127.0.0.1")
			c.Server.Port = e.Int("SERVER_PORT", 4173)
		},
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{
				"money": catalog.Rupiah, "compact": catalog.Compact, "instSlug": catalog.InstitutionSlug,
				"initials": func(name string) string {
					out := ""
					for _, word := range strings.Fields(name) {
						out += string([]rune(word)[0])
						if len([]rune(out)) == 2 {
							break
						}
					}
					return out
				},
				"dateID": func(raw string) string {
					date, e := time.Parse(time.DateOnly, raw)
					if e != nil {
						return raw
					}
					months := []string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
					return date.Format("2 ") + months[int(date.Month())-1] + date.Format(" 2006")
				},
				"assetRows": func(r catalog.Report) []assetRow {
					rows := []assetRow{}
					for _, category := range catalog.Categories {
						value := r.Assets[category.Key]
						row := assetRow{Name: category.Name, Value: "Tidak dinyatakan"}
						if value != nil {
							row.Value = catalog.Rupiah(*value)
							row.Percent = catalog.Percent(*value, r.AssetTotal)
							row.Known = true
						}
						rows = append(rows, row)
					}
					return rows
				},
			}
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Global.Append(middleware.PublicHeaders{}) },
	}
}

type assetRow struct {
	Name, Value string
	Percent     float64
	Known       bool
}
