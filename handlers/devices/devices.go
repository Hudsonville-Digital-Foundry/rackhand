// Package devices adds, changes, moves, and removes the lab's hardware.
package devices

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
	SiteID     int64   `json:"site_id"`
	RackID     *int64  `json:"rack_id"`
	Name       string  `json:"name"`
	Kind       string  `json:"kind"`
	Make       *string `json:"make"`
	Model      *string `json:"model"`
	Position   *int    `json:"position"`
	Height     int     `json:"height"`
	Face       string  `json:"face"`
	FullDepth  bool    `json:"full_depth"`
	PowerWatts *int    `json:"power_watts"`
	Ports      int     `json:"ports"`
	Faceplate  *string `json:"faceplate"`
	Address    *string `json:"address"`
	Planned    bool    `json:"planned"`
	Notes      *string `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Kind, rule.Required, rule.In(actions.DeviceKinds...)),
		rule.Field(&f.Make, rule.Max(100)),
		rule.Field(&f.Model, rule.Max(100)),
		rule.Field(&f.Height, rule.Required, rule.Between(1, 60)),
		rule.Field(&f.Face, rule.Required, rule.In(actions.DeviceFaces...)),
		rule.Field(&f.Ports, rule.Between(0, 512)),
		rule.Field(&f.Faceplate, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func (f Form) Details() actions.DeviceDetails {
	return actions.DeviceDetails{
		SiteID: f.SiteID, RackID: f.RackID, Name: f.Name, Kind: f.Kind, Make: f.Make, Model: f.Model, Position: f.Position,
		Height: f.Height, Face: f.Face, FullDepth: f.FullDepth, PowerWatts: f.PowerWatts, Ports: f.Ports, Faceplate: f.Faceplate, Address: f.Address,
		Planned: f.Planned, Notes: f.Notes,
	}
}

func Index(r *web.Request) *web.Response {
	site, err := currentsite.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	racks, err := actions.Racks(r, site.ID)
	if err != nil {
		return web.Fail(err)
	}
	devices, err := actions.Devices(r, site.ID)
	if err != nil {
		return web.Fail(err)
	}
	services, err := actions.Services(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Devices/Index", live.Page(inertia.Props{
		"site": site, "racks": racks, "devices": devices, "services": services,
		"options": map[string]any{"kinds": actions.DeviceKinds, "faces": actions.DeviceFaces, "faceplates": actions.Faceplates},
	}))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateDevice(r, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added "+form.Name+".")
}

func Update(r *web.Request) *web.Response {
	device, response := problems.Find(r, "device", actions.FindDevice)
	if response != nil {
		return response
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateDevice(r, device, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+form.Name+".")
}

func Destroy(r *web.Request) *web.Response {
	device, response := problems.Find(r, "device", actions.FindDevice)
	if response != nil {
		return response
	}
	if err := actions.DeleteDevice(r, device); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Removed "+device.Name+".")
}
