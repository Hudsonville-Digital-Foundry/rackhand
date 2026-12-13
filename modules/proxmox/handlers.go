package proxmox

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
	"rackhand/live"
)

// Index is the cluster: nodes and every guest. When Proxmox can't be reached the page says why
// instead of failing.
func Index(r *web.Request) *web.Response {
	cluster, err := Load(r)
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	devices, err := actions.Devices(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Proxmox/Index", live.Page(inertia.Props{
		"cluster": cluster, "problem": problem, "devices": devices, "actions": Actions,
	}))
}

type PowerForm struct {
	VMID   int    `json:"vmid"`
	Action string `json:"action"`
}

func (f *PowerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VMID, rule.Required),
		rule.Field(&f.Action, rule.Required, rule.In(Actions...)),
	)
}

// PowerStore starts, shuts down, reboots, or stops a guest.
func PowerStore(r *web.Request) *web.Response {
	form, err := r.Validate[PowerForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := Power(r, form.VMID, form.Action); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Proxmox is on it. The guest's state updates in a moment.")
}
