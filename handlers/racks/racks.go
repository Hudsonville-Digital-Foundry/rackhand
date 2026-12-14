// Package racks is the rack planner: every rack at the current site drawn unit by unit, with the
// devices in them, what's off the racks, and the cables between them.
package racks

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
	SiteID  int64   `json:"site_id"`
	Name    string  `json:"name"`
	Units   int     `json:"units"`
	Width   string  `json:"width"`
	DepthMM *int    `json:"depth_mm"`
	Planned bool    `json:"planned"`
	Notes   *string `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SiteID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Units, rule.Required, rule.Between(1, 60)),
		rule.Field(&f.Width, rule.Required, rule.In(actions.RackWidths...)),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func (f Form) Details() actions.RackDetails {
	return actions.RackDetails{SiteID: f.SiteID, Name: f.Name, Units: f.Units, Width: f.Width, DepthMM: f.DepthMM, Planned: f.Planned, Notes: f.Notes}
}

func Index(r *web.Request) *web.Response {
	site, err := currentsite.Of(r)
	if err != nil {
		return web.Fail(err)
	}
	return render(r, "Racks/Index", site.ID, 0)
}

func Show(r *web.Request) *web.Response {
	rack, response := problems.Find(r, "rack", actions.FindRack)
	if response != nil {
		return response
	}
	return render(r, "Racks/Show", rack.SiteID, rack.ID)
}

func render(r *web.Request, page string, siteID, rackID int64) *web.Response {
	site, err := actions.FindSite(r, siteID)
	if err != nil {
		return problems.Response(err)
	}
	racks, err := actions.Racks(r, siteID)
	if err != nil {
		return web.Fail(err)
	}
	devices, err := actions.Devices(r, siteID)
	if err != nil {
		return web.Fail(err)
	}
	cables, err := actions.Cables(r, siteID)
	if err != nil {
		return web.Fail(err)
	}
	ports, err := actions.Ports(r, siteID, 0)
	if err != nil {
		return web.Fail(err)
	}
	services, err := actions.Services(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render(page, live.Page(inertia.Props{
		"site":     site,
		"racks":    racks,
		"rack_id":  rackID,
		"devices":  devices,
		"cables":   cables,
		"ports":    ports,
		"services": services,
		"options": map[string]any{
			"widths": actions.RackWidths, "kinds": actions.DeviceKinds, "faces": actions.DeviceFaces, "cable_kinds": actions.CableKinds,
			"port_kinds": actions.PortKinds, "faceplates": actions.Faceplates,
		},
	}))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateRack(r, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added "+form.Name+".")
}

func Update(r *web.Request) *web.Response {
	rack, response := problems.Find(r, "rack", actions.FindRack)
	if response != nil {
		return response
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdateRack(r, rack, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved "+form.Name+".")
}

func Destroy(r *web.Request) *web.Response {
	rack, response := problems.Find(r, "rack", actions.FindRack)
	if response != nil {
		return response
	}
	if err := actions.DeleteRack(r, rack); err != nil {
		return problems.Response(err)
	}

	return web.Redirect("/racks").With("status", "Removed "+rack.Name+". Its devices are still at the site.")
}
