// Package notifications is the Phone notifications module: Rackhand installed as an app on a
// phone or computer gets a push when something in the lab needs a look, such as a node going
// offline, a backup failing, or a service on Home going down, and another when it clears.
//
// Rackhand runs in the lab it watches, so when the whole lab is down it can't send anything.
// Keep an outside alert path (Pushover, Healthchecks, an uptime check) for that.
package notifications

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"rackhand/core"
	"rackhand/tools"
)

const ID = "notifications"

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "Phone notifications", Icon: "smartphone",
		Description: "Sends a push to your phone or computer when a node, backup, alert, or service needs a look, and when it clears.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "warnings", Label: "Send warnings too", Kind: "boolean", Help: "Critical problems always send. Warnings, such as a backup that's overdue, send only with this on."},
		{Key: "skip_services", Label: "Leave out services going down", Kind: "boolean", Help: "Status checks already show these on Home."},
		{Key: "skip_cleared", Label: "Don't say when something clears", Kind: "boolean"},
	}
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Middleware(auth.Authenticate{}, core.RequireEnabled(ID)).Group(func(route *routing.Router) {
			route.Get("/notifications", Index)
			route.Post("/notifications/devices", DeviceStore).Middleware(middleware.ThrottlePerMinute(20).WithBucket("notification-devices"))
			route.Delete("/notifications/devices/{device}", DeviceDestroy)
			route.Post("/notifications/tests", TestStore).Middleware(middleware.ThrottlePerMinute(6).WithBucket("notification-tests"))
		})
	})
	app.Ticks(laravel.Tick{
		Name:   "phone-notifications",
		Every:  30 * time.Second,
		Jitter: 3 * time.Second,
		When:   func(host laravel.Host) bool { return host.IsServer() },
		Run:    RunDue,
	})

	return nil
}

func (*Module) Tools() []tools.Tool { return moduleTools() }

func (*Module) Navigation() []core.NavItem {
	return []core.NavItem{{Label: "Notifications", Href: "/notifications", Icon: "smartphone"}}
}

// RunDue sends what changed since the last round, while the module is on.
func RunDue(ctx context.Context) error {
	if !core.Enabled(ctx, ID) {
		return nil
	}
	_, err := Round(ctx)

	return err
}
