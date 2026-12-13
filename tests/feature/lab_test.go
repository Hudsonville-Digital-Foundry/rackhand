package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"rackhand/models"
	"rackhand/tests"
)

func TestTheRackPlannerPlacesDevicesUnitByUnit(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	site := tests.Site(t, c)

	tests.Page(c.ActingAs(user).Get("/racks"), "Racks/Index")
	c.ActingAs(user).From("/racks").PostJSON("/racks", map[string]any{"site_id": site.ID, "name": "Mini rack", "units": 9, "width": "10", "planned": true}).AssertRedirect("/racks")
	c.ActingAs(user).From("/racks").PostJSON("/racks", map[string]any{"site_id": site.ID, "name": "Odd", "units": 9, "width": "15"}).AssertInvalid("width")
	rack := tests.All[models.Rack](t, c)[0]
	tests.Page(c.ActingAs(user).Get("/racks/"+itoa(rack.ID)), "Racks/Show")

	device := func(name string, position, height int, extra map[string]any) map[string]any {
		values := map[string]any{"site_id": site.ID, "rack_id": rack.ID, "name": name, "kind": "mini-pc", "position": position, "height": height, "face": "front", "full_depth": true}
		for k, v := range extra {
			values[k] = v
		}
		return values
	}
	c.ActingAs(user).From("/racks").PostJSON("/devices", device("node-1", 8, 2, nil)).AssertRedirect("/racks")
	c.AssertDatabaseHas("devices", db.Values{"name": "node-1", "position": 8, "height": 2, "rack_id": rack.ID})

	// U9 is node-1's top unit, and a 2U device can't start at U9 of a 9U rack.
	c.ActingAs(user).From("/racks").PostJSON("/devices", device("node-2", 9, 1, nil)).AssertInvalid("position")
	c.ActingAs(user).From("/racks").PostJSON("/devices", device("node-2", 9, 2, nil)).AssertInvalid("position")
	c.ActingAs(user).From("/racks").PostJSON("/devices", device("node-2", 7, 1, nil)).AssertRedirect("/racks")

	// Half-depth gear can share a unit with half-depth gear on the other face.
	c.ActingAs(user).From("/racks").PostJSON("/devices", device("pdu-front", 1, 1, map[string]any{"full_depth": false, "kind": "pdu"})).AssertRedirect("/racks")
	c.ActingAs(user).From("/racks").PostJSON("/devices", device("pdu-rear", 1, 1, map[string]any{"full_depth": false, "kind": "pdu", "face": "rear"})).AssertRedirect("/racks")
	c.ActingAs(user).From("/racks").PostJSON("/devices", device("full", 1, 1, nil)).AssertInvalid("position")

	// The rack can't shrink below what's in it.
	c.ActingAs(user).From("/racks").PutJSON("/racks/"+itoa(rack.ID), map[string]any{"site_id": site.ID, "name": "Mini rack", "units": 6, "width": "10"}).AssertInvalid("units")

	// Removing the rack leaves its devices at the site, off the rack.
	c.ActingAs(user).Delete("/racks/" + itoa(rack.ID)).AssertRedirect("/racks")
	c.AssertDatabaseHas("devices", db.Values{"name": "node-1", "rack_id": nil, "position": nil, "site_id": site.ID})
	c.AssertDatabaseHas("audit_events", db.Values{"action": "rack.deleted", "subject": "Mini rack", "via": "web", "user_id": user.ID})
}

func TestCablesJoinFreePortsAtOneSite(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	site := tests.Site(t, c)

	for _, name := range []string{"switch", "server", "nas"} {
		c.ActingAs(user).From("/devices").PostJSON("/devices", map[string]any{"site_id": site.ID, "name": name, "kind": "server", "height": 1, "face": "front"}).AssertRedirect("/devices")
	}
	devices := tests.All[models.Device](t, c)
	cable := func(to int64, port string) map[string]any {
		return map[string]any{"from_device_id": devices[0].ID, "from_port": port, "to_device_id": to, "to_port": "eth0", "kind": "ethernet"}
	}

	tests.Page(c.ActingAs(user).Get("/cables"), "Cables/Index")
	c.ActingAs(user).From("/cables").PostJSON("/cables", cable(devices[1].ID, "1")).AssertRedirect("/cables")
	c.ActingAs(user).From("/cables").PostJSON("/cables", cable(devices[2].ID, "1")).AssertInvalid("from_port")
	c.ActingAs(user).From("/cables").PostJSON("/cables", cable(devices[0].ID, "2")).AssertInvalid("to_device_id")
	c.ActingAs(user).From("/cables").PostJSON("/cables", cable(devices[2].ID, "2")).AssertRedirect("/cables")
	c.AssertDatabaseCount("cables", 2)

	c.ActingAs(user).From("/sites").PostJSON("/sites", map[string]any{"name": "Office"}).AssertRedirect("/sites")
	office := tests.All[models.Site](t, c)[1]
	c.ActingAs(user).From("/devices").PutJSON("/devices/"+itoa(devices[2].ID), map[string]any{"site_id": office.ID, "name": "nas", "kind": "storage", "height": 1, "face": "front"}).AssertRedirect("/devices")
	c.AssertDatabaseCount("cables", 1)
}

func TestTheLabKeepsOneSite(t *testing.T) {
	c := tests.New(t)
	user := tests.Lab(t, c)
	site := tests.Site(t, c)

	c.ActingAs(user).From("/racks").Delete("/sites/" + itoa(site.ID)).AssertInvalid("site")
	c.ActingAs(user).From("/racks").PostJSON("/sites", map[string]any{"name": "Office"}).AssertRedirect("/racks")
	c.ActingAs(user).From("/racks").Delete("/sites/" + itoa(site.ID)).AssertRedirect("/racks")
	c.AssertDatabaseMissing("sites", db.Values{"id": site.ID})
}
