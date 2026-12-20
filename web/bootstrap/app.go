package bootstrap

import (
	oidc "github.com/adrum/laravel-go-openid-connect"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	// TRUSTED_PROXIES (comma-separated addresses or networks, or "*") names
	// the proxies whose X-Forwarded-* headers say the visitor's address and
	// scheme. Behind a TLS-terminating proxy this is what makes the app see
	// https; without it every URL it builds starts with http...
	var proxies []string

	return laravel.Options{
		Configure: func(cfg *config.Config, env *config.Env) {
			proxies = env.List("TRUSTED_PROXIES")
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if len(proxies) > 0 {
				m.Proxies = proxies
			}
			m.Global.Append(cacheBuiltAssets{})

			m.Replace(middleware.EncryptCookies{Except: []string{"appearance", "sidebar_state"}})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "error",
				EncryptHistory: true,
			})

			m.Web.Append(web.MiddlewareFunc(shareAppearance))
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		Packages: []laravel.Package{oidc.New()},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":           config.From(r).App.Name,
		"status":         r.Session().Get("status"),
		"auth.user":      models.CurrentUser(r),
		"sidebarOpen":    cookieOr(r, "sidebar_state", "true") == "true",
		"loginProviders": loginProviders(r),
		"canRegister":    services.From(r).Login.Registration,
		"passwordLogin":  services.From(r).Login.Passwords,
	}, nil
}

func shareAppearance(r *web.Request, next web.Next) *web.Response {
	inertia.ViewData(r, "appearance", cookieOr(r, "appearance", "system"))

	return next(r)
}

func cookieOr(r *web.Request, name, fallback string) string {
	if c, err := r.Cookie(name); err == nil && c.Value != "" {
		return c.Value
	}

	return fallback
}

func loginProviders(r *web.Request) []services.LoginProvider {
	providers := services.From(r).Login.Providers
	if providers == nil {
		return []services.LoginProvider{}
	}

	return providers
}
