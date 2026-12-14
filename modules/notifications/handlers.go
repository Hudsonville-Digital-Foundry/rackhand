package notifications

import (
	"net/http"
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"rackhand/handlers/problems"
	"rackhand/models"
)

// Index is the person's devices, a button to turn notifications on for this one, and what's
// open in the lab right now.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	devices, err := DevicesOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	open, err := Open(r)
	if err != nil {
		return web.Fail(err)
	}
	key, err := PublicKey(r)
	if err != nil {
		return web.Fail(err)
	}
	o, err := optionsOf(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"devices":    devices,
		"open":       open,
		"public_key": key,
		"settings":   map[string]bool{"warnings": o.warnings, "services": !o.skipServices, "cleared": !o.skipCleared},
	})
}

// DeviceForm is the push subscription the browser handed over.
type DeviceForm struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Name string `json:"name"`
}

func (f *DeviceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required, rule.Max(2000)),
		rule.Field(&f.Keys.P256dh, rule.Required, rule.Max(200)),
		rule.Field(&f.Keys.Auth, rule.Required, rule.Max(100)),
		rule.Field(&f.Name, rule.Max(120)),
	)
}

// DeviceStore turns notifications on for the browser the person is using.
func DeviceStore(r *web.Request) *web.Response {
	form, err := r.Validate[DeviceForm]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = Subscribe(r, models.CurrentUser(r).ID, Subscription{
		Endpoint: form.Endpoint, P256dh: form.Keys.P256dh, Auth: form.Keys.Auth, Name: form.Name,
	})
	if err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "Notifications are on for this device.")
}

// DeviceDestroy stops notifications to one of the person's devices.
func DeviceDestroy(r *web.Request) *web.Response {
	id, err := r.PathInt("device")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := RemoveDevice(r, models.CurrentUser(r).ID, id); err != nil {
		return problems.Response(err)
	}

	return web.Back().With("status", "That device won't get notifications any more.")
}

// TestStore sends a test to each of the person's devices.
func TestStore(r *web.Request) *web.Response {
	sent, err := SendTest(r, models.CurrentUser(r).ID)
	if err != nil {
		return problems.Response(err)
	}
	devices := "1 device"
	if sent != 1 {
		devices = strconv.Itoa(sent) + " devices"
	}

	return web.Back().With("status", "Sent a test to "+devices+".")
}
