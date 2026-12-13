// Package services manages what the lab runs: the tiles on Home, and the device each one runs on.
package services

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/handlers/problems"
	"rackhand/live"
	"rackhand/modules/checks"
)

type Form struct {
	Name         string  `json:"name"`
	Group        string  `json:"group"`
	URL          *string `json:"url"`
	Icon         *string `json:"icon"`
	Description  *string `json:"description"`
	DeviceID     *int64  `json:"device_id"`
	Position     *int    `json:"position"`
	CheckEnabled bool    `json:"check_enabled"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Group, rule.Required, rule.Max(100)),
		rule.Field(&f.URL, rule.Max(255)),
		rule.Field(&f.Icon, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(255)),
	)
}

func (f Form) Details() actions.ServiceDetails {
	return actions.ServiceDetails{
		Name: f.Name, Group: f.Group, URL: f.URL, Icon: f.Icon, Description: f.Description, DeviceID: f.DeviceID,
		Position: f.Position, CheckEnabled: f.CheckEnabled,
	}
}

func Index(r *web.Request) *web.Response {
	services, err := actions.Services(r)
	if err != nil {
		return web.Fail(err)
	}
	devices, err := actions.Devices(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Services/Index", live.Page(inertia.Props{
		"services": services, "devices": devices, "checks_enabled": core.Enabled(r, checks.ID),
	}))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateService(r, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added "+form.Name+".")
}

func Update(r *web.Request) *web.Response {
	service, response := problems.Find(r, "service", actions.FindService)
	if response != nil {
		return response
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateService(r, service, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+form.Name+".")
}

func Destroy(r *web.Request) *web.Response {
	service, response := problems.Find(r, "service", actions.FindService)
	if response != nil {
		return response
	}
	if err := actions.DeleteService(r, service); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Removed "+service.Name+".")
}
