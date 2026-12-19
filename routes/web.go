package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"pantauharta/handlers"
)

func Web(r *routing.Router, _ *config.Config) {
	r.Get("/", handlers.Home)
	r.Get("/pejabat", handlers.Directory)
	r.Get("/pejabat/{official}", handlers.Profile)
	r.Get("/pejabat/{official}/laporan/{year}", handlers.ReportPage)
	r.Get("/instansi/{institution}", handlers.InstitutionPage)
	r.Get("/metodologi", handlers.Methodology)
	r.Get("/assets/{asset}", handlers.Asset)
	r.Get("/data/catalog.json", handlers.Export)
	r.Get("/robots.txt", handlers.Robots)
	r.Get("/sitemap.xml", handlers.Sitemap)
	r.Get("/healthz", func(*web.Request) *web.Response {
		return web.JSON(map[string]string{"status": "ok", "mode": "local-pilot", "framework": "Laravel Go"})
	})
	r.Fallback(handlers.NotFound)
}
