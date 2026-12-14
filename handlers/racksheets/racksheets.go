// Package racksheets is the printable sheet for the current site: each rack's front and rear, its
// devices, and where every cable goes, laid out to print and keep with the rack.
package racksheets

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/currentsite"
)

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
	cables, err := actions.Cables(r, site.ID)
	if err != nil {
		return web.Fail(err)
	}
	ports, err := actions.Ports(r, site.ID, 0)
	if err != nil {
		return web.Fail(err)
	}
	services, err := actions.Services(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Racks/Sheet", inertia.Props{
		"site":       site,
		"racks":      racks,
		"devices":    devices,
		"cables":     cables,
		"ports":      ports,
		"services":   services,
		"faceplates": actions.Faceplates,
		"printed_at": time.Now().UTC(),
	})
}
