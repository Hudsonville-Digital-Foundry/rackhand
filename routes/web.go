package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"rackhand/core"
	"rackhand/handlers/audit"
	"rackhand/handlers/cables"
	"rackhand/handlers/currentsite"
	"rackhand/handlers/devices"
	"rackhand/handlers/faceplateports"
	"rackhand/handlers/forgotpasswords"
	"rackhand/handlers/home"
	"rackhand/handlers/liveupdates"
	"rackhand/handlers/logins"
	"rackhand/handlers/modules"
	"rackhand/handlers/passwords"
	"rackhand/handlers/ports"
	"rackhand/handlers/racks"
	"rackhand/handlers/racksheets"
	"rackhand/handlers/resetpasswords"
	"rackhand/handlers/servicechecks"
	"rackhand/handlers/serviceimports"
	"rackhand/handlers/services"
	"rackhand/handlers/sessions"
	"rackhand/handlers/settings"
	"rackhand/handlers/setup"
	"rackhand/handlers/singlesignon"
	"rackhand/handlers/singlesignonconfirmations"
	"rackhand/handlers/singlesignonlinks"
	"rackhand/handlers/sites"
	"rackhand/handlers/themes"
	"rackhand/handlers/webmanifest"
	"rackhand/modules/checks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/theme.css", themes.Show)
	route.Get("/theme/assets/{path...}", themes.Asset)
	route.Get("/manifest.webmanifest", webmanifest.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/login/sso", singlesignon.Create)
		route.Get("/forgot-password", forgotpasswords.Create)
		route.Post("/forgot-password", forgotpasswords.Store)
		route.Get("/reset-password/{token}", resetpasswords.Create).Name("password.reset").Middleware(middleware.ThrottlePerMinute(30).WithBucket("password-reset-link"))
		route.Post("/reset-password", resetpasswords.Store)
		route.Get("/start", setup.Create).Name("setup")
		route.Post("/start", setup.Store)
	})

	// The provider sends people back here both to sign in and to link a login, so it takes either.
	route.Get("/login/sso/callback", singlesignon.Callback)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", home.Show).Name("home")
		route.Post("/logout", sessions.Destroy)
		route.Get("/live", liveupdates.Show)

		route.Put("/current-site", currentsite.Update)
		route.Post("/sites", sites.Store)
		route.Put("/sites/{site}", sites.Update)
		route.Delete("/sites/{site}", sites.Destroy)

		route.Get("/racks", racks.Index)
		route.Get("/racks/sheet", racksheets.Index)
		route.Get("/racks/{rack}", racks.Show)
		route.Post("/racks", racks.Store)
		route.Put("/racks/{rack}", racks.Update)
		route.Delete("/racks/{rack}", racks.Destroy)

		route.Get("/devices", devices.Index)
		route.Post("/devices", devices.Store)
		route.Put("/devices/{device}", devices.Update)
		route.Delete("/devices/{device}", devices.Destroy)

		route.Post("/ports", ports.Store)
		route.Put("/ports/{port}", ports.Update)
		route.Delete("/ports/{port}", ports.Destroy)
		route.Post("/devices/{device}/faceplate-ports", faceplateports.Store)

		route.Get("/cables", cables.Index)
		route.Post("/cables", cables.Store)
		route.Put("/cables/{cable}", cables.Update)
		route.Delete("/cables/{cable}", cables.Destroy)

		route.Get("/services", services.Index)
		route.Post("/services", services.Store)
		route.Put("/services/{service}", services.Update)
		route.Delete("/services/{service}", services.Destroy)
		route.Post("/service-imports", serviceimports.Store)
		route.Post("/service-checks", servicechecks.Store).Middleware(core.RequireEnabled(checks.ID), middleware.ThrottlePerMinute(6).WithBucket("service-checks"))

		route.Get("/modules", modules.Index)
		route.Put("/modules/{module}", modules.Update)

		route.Get("/audit", audit.Index)

		route.Get("/settings", settings.Show)
		route.Put("/settings/theme", themes.Update)
		route.Post("/settings/logins", logins.Store)
		route.Delete("/settings/logins/{user}", logins.Destroy)
		route.Put("/settings/password", passwords.Update)
		route.Get("/settings/sso", singlesignonlinks.Create)
		route.Delete("/settings/sso", singlesignonlinks.Destroy)
		route.Get("/settings/sso/confirm", singlesignonconfirmations.Create)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
