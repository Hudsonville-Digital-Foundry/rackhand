// Package audit shows the changes people and tools made, newest first.
package audit

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/live"
)

func Index(r *web.Request) *web.Response {
	events, err := actions.AuditLog(r, 200)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Audit/Index", live.Page(inertia.Props{"events": events}))
}
