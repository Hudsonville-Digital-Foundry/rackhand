// Package webmanifest serves the web app manifest, which lets people install Rackhand on a phone's
// Home Screen or a computer's dock as an app of its own. iPhones need that to get notifications.
package webmanifest

import (
	"encoding/json/v2"
	"net/http"
	"os"
	"path/filepath"

	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/services"
)

type icon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type,omitempty"`
	Purpose string `json:"purpose,omitempty"`
}

type manifest struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	ShortName       string `json:"short_name"`
	Description     string `json:"description"`
	StartURL        string `json:"start_url"`
	Scope           string `json:"scope"`
	Display         string `json:"display"`
	ThemeColor      string `json:"theme_color"`
	BackgroundColor string `json:"background_color"`
	Icons           []icon `json:"icons"`
}

// Show is the manifest. It takes its name from the theme's title, and its icons from the theme's
// assets folder when the theme ships icon-192.png and icon-512.png.
func Show(r *web.Request) *web.Response {
	theme, err := actions.LoadTheme(r)
	if err != nil {
		return web.Fail(err)
	}

	body, err := json.Marshal(manifest{
		ID:              "/",
		Name:            theme.Title,
		ShortName:       theme.Title,
		Description:     "Your lab's services, racks, and systems in one place.",
		StartURL:        "/",
		Scope:           "/",
		Display:         "standalone",
		ThemeColor:      "#2563eb",
		BackgroundColor: "#f8fafc",
		Icons:           icons(services.From(r).ThemeAssets),
	})
	if err != nil {
		return web.Fail(err)
	}

	return &web.Response{
		Status: http.StatusOK,
		Header: http.Header{
			"Content-Type":           {"application/manifest+json"},
			"Cache-Control":          {"public, max-age=3600"},
			"X-Content-Type-Options": {"nosniff"},
		},
		Body: body,
	}
}

func icons(themeAssets string) []icon {
	if themeAssets != "" && exists(filepath.Join(themeAssets, "icon-192.png")) && exists(filepath.Join(themeAssets, "icon-512.png")) {
		return []icon{
			{Src: "/theme/assets/icon-192.png", Sizes: "192x192", Type: "image/png"},
			{Src: "/theme/assets/icon-512.png", Sizes: "512x512", Type: "image/png"},
		}
	}

	return []icon{
		{Src: "/icon-192.png", Sizes: "192x192", Type: "image/png"},
		{Src: "/icon-512.png", Sizes: "512x512", Type: "image/png"},
		{Src: "/icon-maskable-512.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
	}
}

func exists(path string) bool {
	info, err := os.Stat(path)

	return err == nil && !info.IsDir()
}
