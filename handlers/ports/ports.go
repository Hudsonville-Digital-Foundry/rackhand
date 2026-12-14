// Package ports records the ports on a device, one at a time or a numbered run.
package ports

import (
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/actions"
	"rackhand/handlers/problems"
)

// Form is one port, or, with Count, a run of ports named Prefix plus Start, Start+1, and on.
type Form struct {
	DeviceID int64   `json:"device_id"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	Face     string  `json:"face"`
	Speed    *string `json:"speed"`
	PoE      bool    `json:"poe"`
	Notes    *string `json:"notes"`
	Count    int     `json:"count"`
	Prefix   string  `json:"prefix"`
	Start    int     `json:"start"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(50)),
		rule.Field(&f.Kind, rule.Required, rule.In(actions.PortKinds...)),
		rule.Field(&f.Face, rule.Required, rule.In(actions.DeviceFaces...)),
		rule.Field(&f.Speed, rule.Max(20)),
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.Count, rule.Between(0, 128)),
		rule.Field(&f.Prefix, rule.Max(40)),
	)
}

func (f Form) Details() actions.PortDetails {
	return actions.PortDetails{DeviceID: f.DeviceID, Name: f.Name, Kind: f.Kind, Face: f.Face, Speed: f.Speed, PoE: f.PoE, Notes: f.Notes}
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Count > 0 {
		added, err := actions.AddPorts(r, actions.PortRun{
			DeviceID: form.DeviceID, Prefix: form.Prefix, Start: form.Start, Count: form.Count, Kind: form.Kind, Face: form.Face, Speed: form.Speed, PoE: form.PoE,
		})
		if err != nil {
			return problems.Response(err)
		}
		return web.Back().With("status", plural(len(added)))
	}
	if _, err := actions.CreatePort(r, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Added port "+form.Name+".")
}

func Update(r *web.Request) *web.Response {
	port, response := problems.Find(r, "port", actions.FindPort)
	if response != nil {
		return response
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.UpdatePort(r, port, form.Details()); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Saved port "+form.Name+".")
}

func Destroy(r *web.Request) *web.Response {
	port, response := problems.Find(r, "port", actions.FindPort)
	if response != nil {
		return response
	}
	if err := actions.DeletePort(r, port); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Removed port "+port.Name+".")
}

func plural(n int) string {
	switch n {
	case 0:
		return "Those ports are already there."
	case 1:
		return "Added 1 port."
	}

	return "Added " + strconv.Itoa(n) + " ports."
}
