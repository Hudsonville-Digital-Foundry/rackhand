package unifi

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/handlers/problems"
	"rackhand/live"
)

// Index is the network: devices with their ports and clients, and the cable check. When UniFi
// can't be reached the page says why instead of failing.
func Index(r *web.Request) *web.Response {
	network, err := Load(r)
	problem := ""
	if err != nil {
		problem = err.Error()
	}

	return inertia.Render("UniFi/Index", live.Page(inertia.Props{"network": network, "problem": problem}))
}

type RestartForm struct {
	Device string `json:"device"`
}

func (f *RestartForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Device, rule.Required, rule.Max(200)))
}

// RestartStore restarts a UniFi device.
func RestartStore(r *web.Request) *web.Response {
	form, err := r.Validate[RestartForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := Restart(r, form.Device); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Restarting. It's back in a minute or two.")
}

type PowerCycleForm struct {
	Device string `json:"device"`
	Port   int    `json:"port"`
}

func (f *PowerCycleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Device, rule.Required, rule.Max(200)),
		rule.Field(&f.Port, rule.Required),
	)
}

// PowerCycleStore power-cycles a PoE port.
func PowerCycleStore(r *web.Request) *web.Response {
	form, err := r.Validate[PowerCycleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := PowerCycle(r, form.Device, form.Port); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Power-cycled. Whatever it powers is starting up again.")
}
