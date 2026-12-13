// Package themes serves the theme stylesheet every page loads after the app's own, and saves the
// theme set under Settings.
package themes

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
	"rackhand/services"
)

// Show is /theme.css: the mounted theme file, then the CSS saved under Settings. The sign-in page
// loads it too, so it needs no login.
func Show(r *web.Request) *web.Response {
	var css strings.Builder
	if path := services.From(r).ThemeCSS; path != "" {
		if file, err := os.ReadFile(path); err == nil {
			css.Write(file)
			css.WriteString("\n")
		}
	}
	theme, err := actions.LoadTheme(r)
	if err != nil {
		return web.Fail(err)
	}
	css.WriteString(theme.CustomCSS)

	res := web.Text(css.String())
	res.Header.Set("Content-Type", "text/css; charset=utf-8")
	res.Header.Set("Cache-Control", "no-cache")

	return res
}

// Asset serves a file from the theme's assets folder, such as an image the theme's CSS uses.
func Asset(r *web.Request) *web.Response {
	root := services.From(r).ThemeAssets
	name := r.PathValue("path")
	if root == "" || name == "" || !filepath.IsLocal(name) {
		return web.Abort(http.StatusNotFound)
	}

	return web.File(filepath.Join(root, filepath.FromSlash(name)))
}

type Form struct {
	Title     string `json:"title"`
	CustomCSS string `json:"custom_css"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(60)),
		rule.Field(&f.CustomCSS, rule.Max(200_000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.SaveTheme(r, actions.Theme{Title: form.Title, CustomCSS: form.CustomCSS}); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved the theme.")
}
