// Package home is the everyday screen: every service in its group with whether it's up, and how
// the lab is doing at a glance.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/live"
	"rackhand/modules/checks"
)

func Show(r *web.Request) *web.Response {
	services, err := actions.Services(r)
	if err != nil {
		return web.Fail(err)
	}
	devices, err := actions.Devices(r, 0)
	if err != nil {
		return web.Fail(err)
	}
	racks, err := actions.Racks(r, 0)
	if err != nil {
		return web.Fail(err)
	}
	sites, err := actions.Sites(r)
	if err != nil {
		return web.Fail(err)
	}

	summary := map[string]int{"services": len(services), "up": 0, "down": 0, "devices": 0, "planned": 0, "racks": 0, "sites": len(sites)}
	for _, s := range services {
		switch s.Status {
		case "up":
			summary["up"]++
		case "down":
			summary["down"]++
		}
	}
	for _, d := range devices {
		if d.Planned {
			summary["planned"]++
		} else {
			summary["devices"]++
		}
	}
	for _, rack := range racks {
		if !rack.Planned {
			summary["racks"]++
		}
	}

	return inertia.Render("Home", live.Page(inertia.Props{
		"services":       services,
		"devices":        devices,
		"summary":        summary,
		"checks_enabled": core.Enabled(r, checks.ID),
		"notices":        core.Notices(r),
		"facts":          core.ServiceFacts(r, services),
	}))
}
