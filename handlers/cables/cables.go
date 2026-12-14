// Package cables records the cables between the lab's devices.
package cables

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/currentsite"
	"rackhand/handlers/problems"
	"rackhand/live"
)

type Form struct {
	FromDeviceID int64   `json:"from_device_id"`
	FromPort     *string `json:"from_port"`
	ToDeviceID   int64   `json:"to_device_id"`
	ToPort       *string `json:"to_port"`
	Kind         string  `json:"kind"`
	Color        *string `json:"color"`
	LengthCM     *int    `json:"length_cm"`
	Label        *string `json:"label"`
	Planned      bool    `json:"planned"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FromDeviceID, rule.Required),
		rule.Field(&f.ToDeviceID, rule.Required),
		rule.Field(&f.FromPort, rule.Max(50)),
		rule.Field(&f.ToPort, rule.Max(50)),
		rule.Field(&f.Kind, rule.Required, rule.In(actions.CableKinds...)),
		rule.Field(&f.Color, rule.Max(30)),
		rule.Field(&f.Label, rule.Max(100)),
	)
}

func (f Form) Details() actions.CableDetails {
	return actions.CableDetails{
		FromDeviceID: f.FromDeviceID, FromPort: f.FromPort, ToDeviceID: f.ToDeviceID, ToPort: f.ToPort, Kind: f.Kind,
		Color: f.Color, LengthCM: f.LengthCM, Label: f.Label, Planned: f.Planned,
	}
}

func Index(r *web.Request) *web.Response {
	site, err := currentsite.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	devices, err := actions.Devices(r, site.ID)
	if err != nil {
		return web.Fail(err)
	}
	cables, err := actions.Cables(r, site.ID)
	if err != nil {
		return web.Fail(err)
	}
	ports, err := actions.Ports(r, site.ID, 0)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cables/Index", live.Page(inertia.Props{
		"site": site, "devices": devices, "cables": cables, "ports": ports, "options": map[string]any{"cable_kinds": actions.CableKinds},
	}))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateCable(r, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added the cable.")
}

func Update(r *web.Request) *web.Response {
	cable, response := problems.Find(r, "cable", actions.FindCable)
	if response != nil {
		return response
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateCable(r, cable, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved the cable.")
}

func Destroy(r *web.Request) *web.Response {
	cable, response := problems.Find(r, "cable", actions.FindCable)
	if response != nil {
		return response
	}
	if err := actions.DeleteCable(r, cable); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Removed the cable.")
}
