// Package settings is the settings page: who can sign in, single sign-on, and the theme.
package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/singlesignon"
	"rackhand/live"
	"rackhand/models"
	"rackhand/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	logins, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	theme, err := actions.LoadTheme(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Index", live.Page(inertia.Props{
		"logins":        logins,
		"user_id":       user.ID,
		"sso":           sso(r, user),
		"sso_confirmed": singlesignon.ConfirmedRecently(r),
		"theme":         theme,
		"theme_file":    services.From(r).ThemeCSS != "",
	}))
}

// sso is the single sign-on provider's name and whether this login is linked, or nil when single
// sign-on is off.
func sso(r *web.Request, user *models.User) any {
	cfg := services.From(r).OIDC
	if !cfg.Enabled() {
		return nil
	}
	return map[string]any{"name": cfg.Name, "linked": user.OIDCSubject != nil}
}
