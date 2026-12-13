// Package modules turns integrations on and off and saves their connection settings.
package modules

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"rackhand/core"
	"rackhand/handlers/problems"
	"rackhand/live"
)

func Index(r *web.Request) *web.Response {
	statuses, err := core.Statuses(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Modules/Index", live.Page(inertia.Props{"modules": statuses}))
}

type Form struct {
	Enabled bool `json:"enabled"`
	// Settings holds *string because a field left blank arrives as null.
	Settings map[string]*string `json:"settings"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f)
}

func Update(r *web.Request) *web.Response {
	module, ok := core.RegistryFrom(r).Find(r.PathValue("module"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	settings := map[string]string{}
	for key, value := range form.Settings {
		if value != nil {
			settings[key] = *value
		} else {
			settings[key] = ""
		}
	}
	if err := core.Configure(r, module, form.Enabled, settings); err != nil {
		return problems.Response(err)
	}

	status := module.Manifest().Name + " is off."
	if form.Enabled {
		status = module.Manifest().Name + " is on."
	}

	return web.Back().With("status", status)
}
