package tools

import (
	"context"

	"rackhand/actions"
	"rackhand/models"
)

func id(what string) map[string]any {
	return with(integer, map[string]any{"description": "The " + what + "'s ID."})
}

func enum(values []string, description string) map[string]any {
	return map[string]any{"type": "string", "enum": values, "description": description}
}

func describe(schema map[string]any, description string) map[string]any {
	return with(schema, map[string]any{"description": description})
}

func nullable(schema map[string]any, description string) map[string]any {
	types := []any{schema["type"], "null"}

	return with(schema, map[string]any{"type": types, "description": description + " Send null to clear it."})
}

// byID decodes {"id": n} and finds the record with find.
func byID[T any](call Call, find func(context.Context, int64) (T, error), ctx context.Context) (T, error) {
	input, err := Input[struct {
		ID int64 `json:"id"`
	}](call)
	if err != nil {
		var zero T
		return zero, err
	}

	return find(ctx, input.ID)
}

var siteProperties = map[string]any{
	"name":     text,
	"location": nullable(text, "Where it is, such as Basement."),
	"notes":    nullable(text, "Anything worth knowing."),
}

type siteInput struct {
	Name     *string          `json:"name"`
	Location optional[string] `json:"location"`
	Notes    optional[string] `json:"notes"`
}

func (in siteInput) apply(d actions.SiteDetails) actions.SiteDetails {
	if in.Name != nil {
		d.Name = *in.Name
	}
	setOptional(in.Location, &d.Location, same)
	setOptional(in.Notes, &d.Notes, same)

	return d
}

func siteTools() []Tool {
	return []Tool{
		{
			Name: "sites_list", Title: "List sites",
			Description: "The places the lab lives, such as a basement or a closet. Racks, devices, and cables each belong to one site.",
			Schema:      object(map[string]any{}), Effect: Read,
			Run: func(ctx context.Context, _ Call) (any, error) { return actions.Sites(ctx) },
		},
		{
			Name: "sites_create", Title: "Add a site",
			Description: "Add a place the lab lives.",
			Schema:      object(siteProperties, "name"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[siteInput](call)
				if err != nil {
					return nil, err
				}
				return actions.CreateSite(ctx, in.apply(actions.SiteDetails{}))
			},
		},
		{
			Name: "sites_update", Title: "Change a site",
			Description: "Change a site's name, location, or notes. Leave out what stays the same.",
			Schema:      object(with(siteProperties, map[string]any{"id": id("site")}), "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				site, err := byID(call, actions.FindSite, ctx)
				if err != nil {
					return nil, err
				}
				in, err := Input[siteInput](call)
				if err != nil {
					return nil, err
				}
				return actions.UpdateSite(ctx, site, in.apply(actions.SiteDetailsOf(site)))
			},
		},
		{
			Name: "sites_delete", Title: "Remove a site",
			Description: "Remove a site with every rack, device, and cable in it. This can't be undone, so confirm with the user first. The lab keeps at least one site.",
			Schema:      object(map[string]any{"id": id("site")}, "id"), Effect: Write, Destructive: true,
			Run: func(ctx context.Context, call Call) (any, error) {
				site, err := byID(call, actions.FindSite, ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"removed": site.Name}, actions.DeleteSite(ctx, site)
			},
		},
	}
}

var rackProperties = map[string]any{
	"site_id":  describe(integer, "The site it's at, from sites_list."),
	"name":     text,
	"units":    with(integer, map[string]any{"minimum": 1, "maximum": 60, "description": "How many rack units (U) tall it is, such as 42 or 9."}),
	"width":    enum(actions.RackWidths, "19 for a full-size rack, 10 for a mini rack."),
	"depth_mm": nullable(integer, "Usable depth in millimeters."),
	"planned":  describe(boolean, "True for a rack that doesn't exist yet and is being planned."),
	"notes":    nullable(text, "Anything worth knowing."),
}

type rackInput struct {
	SiteID  *int64           `json:"site_id"`
	Name    *string          `json:"name"`
	Units   *int             `json:"units"`
	Width   *string          `json:"width"`
	DepthMM optional[int]    `json:"depth_mm"`
	Planned *bool            `json:"planned"`
	Notes   optional[string] `json:"notes"`
}

func (in rackInput) apply(d actions.RackDetails) actions.RackDetails {
	set(&d.SiteID, in.SiteID)
	set(&d.Name, in.Name)
	set(&d.Units, in.Units)
	set(&d.Width, in.Width)
	set(&d.Planned, in.Planned)
	setOptional(in.DepthMM, &d.DepthMM, same)
	setOptional(in.Notes, &d.Notes, same)

	return d
}

// RackLayout is a rack with what's in it, top down, and its free units.
type RackLayout struct {
	models.Rack
	Devices   []models.Device `json:"devices"`
	FreeUnits []int           `json:"free_units"`
}

func rackLayout(ctx context.Context, rack models.Rack) (RackLayout, error) {
	devices, err := actions.Devices(ctx, rack.SiteID)
	if err != nil {
		return RackLayout{}, err
	}
	layout := RackLayout{Rack: rack, Devices: []models.Device{}}
	taken := map[int]bool{}
	for _, d := range devices {
		if d.RackID == nil || *d.RackID != rack.ID {
			continue
		}
		layout.Devices = append(layout.Devices, d)
		if d.Position != nil {
			for u := *d.Position; u < *d.Position+d.Height; u++ {
				taken[u] = true
			}
		}
	}
	layout.FreeUnits = []int{}
	for u := rack.Units; u >= 1; u-- {
		if !taken[u] {
			layout.FreeUnits = append(layout.FreeUnits, u)
		}
	}

	return layout, nil
}

func rackTools() []Tool {
	return []Tool{
		{
			Name: "racks_list", Title: "List racks",
			Description: "The racks at a site, or at every site, real and planned.",
			Schema:      object(map[string]any{"site_id": describe(integer, "Only this site's racks.")}), Effect: Read,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					SiteID int64 `json:"site_id"`
				}](call)
				if err != nil {
					return nil, err
				}
				return actions.Racks(ctx, in.SiteID)
			},
		},
		{
			Name: "racks_get", Title: "Show a rack's layout",
			Description: "A rack with its devices (position is the bottom unit, counted from U1 at the bottom; height in units; front or rear face; " +
				"a full-depth device fills both faces) and the units still free. Use it before placing a device.",
			Schema: object(map[string]any{"id": id("rack")}, "id"), Effect: Read,
			Run: func(ctx context.Context, call Call) (any, error) {
				rack, err := byID(call, actions.FindRack, ctx)
				if err != nil {
					return nil, err
				}
				return rackLayout(ctx, rack)
			},
		},
		{
			Name: "racks_create", Title: "Add a rack",
			Description: "Add a rack to a site, such as a 42U 19 inch rack or a 9U 10 inch mini rack. Mark it planned while it's still being laid out.",
			Schema:      object(rackProperties, "site_id", "name", "units"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[rackInput](call)
				if err != nil {
					return nil, err
				}
				return actions.CreateRack(ctx, in.apply(actions.RackDetails{}))
			},
		},
		{
			Name: "racks_update", Title: "Change a rack",
			Description: "Change a rack. Leave out what stays the same. Moving it to another site takes its devices along and drops their cables.",
			Schema:      object(with(rackProperties, map[string]any{"id": id("rack")}), "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				rack, err := byID(call, actions.FindRack, ctx)
				if err != nil {
					return nil, err
				}
				in, err := Input[rackInput](call)
				if err != nil {
					return nil, err
				}
				return actions.UpdateRack(ctx, rack, in.apply(actions.RackDetailsOf(rack)))
			},
		},
		{
			Name: "racks_delete", Title: "Remove a rack",
			Description: "Remove a rack. Its devices stay at the site, off the rack. Confirm with the user first.",
			Schema:      object(map[string]any{"id": id("rack")}, "id"), Effect: Write, Destructive: true,
			Run: func(ctx context.Context, call Call) (any, error) {
				rack, err := byID(call, actions.FindRack, ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"removed": rack.Name}, actions.DeleteRack(ctx, rack)
			},
		},
	}
}

var deviceProperties = map[string]any{
	"site_id":     describe(integer, "The site it's at. Taken from the rack when it has one."),
	"rack_id":     nullable(integer, "The rack it's in, from racks_list. Null takes it off the rack."),
	"name":        text,
	"kind":        enum(actions.DeviceKinds, "What it is."),
	"make":        nullable(text, "Such as Dell or Ubiquiti."),
	"model":       nullable(text, "Such as PowerEdge R730."),
	"position":    nullable(integer, "The bottom rack unit it takes, counted from U1 at the bottom. Check free units with racks_get."),
	"height":      with(integer, map[string]any{"minimum": 1, "maximum": 60, "description": "How many units tall it is."}),
	"face":        enum(actions.DeviceFaces, "Which side of the rack it's mounted on."),
	"full_depth":  describe(boolean, "True when it fills the rack front to back, so nothing fits behind it."),
	"power_watts": nullable(integer, "Typical power draw in watts."),
	"ports":       describe(integer, "How many network ports it has, for planning cables. Once its ports are recorded (ports_list), this is their count."),
	"faceplate":   nullable(text, "The drawing it gets in the rack, a key from devices_list_faceplates. A new device with a faceplate gets that faceplate's ports."),
	"address":     nullable(text, "How the lab reaches it, such as an IP address or host name."),
	"planned":     describe(boolean, "True for hardware that isn't there yet."),
	"notes":       nullable(text, "Anything worth knowing."),
}

type deviceInput struct {
	SiteID     *int64           `json:"site_id"`
	RackID     optional[int64]  `json:"rack_id"`
	Name       *string          `json:"name"`
	Kind       *string          `json:"kind"`
	Make       optional[string] `json:"make"`
	Model      optional[string] `json:"model"`
	Position   optional[int]    `json:"position"`
	Height     *int             `json:"height"`
	Face       *string          `json:"face"`
	FullDepth  *bool            `json:"full_depth"`
	PowerWatts optional[int]    `json:"power_watts"`
	Ports      *int             `json:"ports"`
	Faceplate  optional[string] `json:"faceplate"`
	Address    optional[string] `json:"address"`
	Planned    *bool            `json:"planned"`
	Notes      optional[string] `json:"notes"`
}

func (in deviceInput) apply(d actions.DeviceDetails) actions.DeviceDetails {
	set(&d.SiteID, in.SiteID)
	set(&d.Name, in.Name)
	set(&d.Kind, in.Kind)
	set(&d.Height, in.Height)
	set(&d.Face, in.Face)
	set(&d.FullDepth, in.FullDepth)
	set(&d.Ports, in.Ports)
	set(&d.Planned, in.Planned)
	setOptional(in.RackID, &d.RackID, same)
	setOptional(in.Make, &d.Make, same)
	setOptional(in.Model, &d.Model, same)
	setOptional(in.Position, &d.Position, same)
	setOptional(in.PowerWatts, &d.PowerWatts, same)
	setOptional(in.Faceplate, &d.Faceplate, same)
	setOptional(in.Address, &d.Address, same)
	setOptional(in.Notes, &d.Notes, same)

	return d
}

func deviceTools() []Tool {
	return []Tool{
		{
			Name: "devices_list", Title: "List devices",
			Description: "The hardware at a site, or at every site: servers, switches, storage, power, and the rest, with where each sits.",
			Schema:      object(map[string]any{"site_id": describe(integer, "Only this site's devices.")}), Effect: Read,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					SiteID int64 `json:"site_id"`
				}](call)
				if err != nil {
					return nil, err
				}
				return actions.Devices(ctx, in.SiteID)
			},
		},
		{
			Name: "devices_list_faceplates", Title: "List faceplates",
			Description: "The faceplates a device can be drawn with, such as a 24-port cloud switch, a patch panel, or a 2U server with a mesh bezel, " +
				"each with its kind, height, and the ports it comes with. Pass a key as faceplate to devices_create or devices_update.",
			Schema: object(map[string]any{}), Effect: Read,
			Run: func(context.Context, Call) (any, error) { return actions.Faceplates, nil },
		},
		{
			Name: "devices_create", Title: "Add a device",
			Description: "Add a piece of hardware, in a rack at a position or on a shelf at a site. Rackhand refuses a position another device takes.",
			Schema:      object(deviceProperties, "name", "kind"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[deviceInput](call)
				if err != nil {
					return nil, err
				}
				return actions.CreateDevice(ctx, in.apply(actions.DeviceDetails{FullDepth: true, Height: 1, Face: "front"}))
			},
		},
		{
			Name: "devices_update", Title: "Change or move a device",
			Description: "Change a device, or move it to another rack, position, or face. Leave out what stays the same. Moving it to another site drops its cables.",
			Schema:      object(with(deviceProperties, map[string]any{"id": id("device")}), "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				device, err := byID(call, actions.FindDevice, ctx)
				if err != nil {
					return nil, err
				}
				in, err := Input[deviceInput](call)
				if err != nil {
					return nil, err
				}
				return actions.UpdateDevice(ctx, device, in.apply(actions.DeviceDetailsOf(device)))
			},
		},
		{
			Name: "devices_delete", Title: "Remove a device",
			Description: "Remove a device and its cables from Rackhand. It changes nothing on the device itself. Confirm with the user first.",
			Schema:      object(map[string]any{"id": id("device")}, "id"), Effect: Write, Destructive: true,
			Run: func(ctx context.Context, call Call) (any, error) {
				device, err := byID(call, actions.FindDevice, ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"removed": device.Name}, actions.DeleteDevice(ctx, device)
			},
		},
	}
}

var cableProperties = map[string]any{
	"from_device_id": describe(integer, "The device one end plugs into."),
	"from_port":      nullable(text, "The port on it, such as eth0 or 24."),
	"to_device_id":   describe(integer, "The device the other end plugs into, at the same site."),
	"to_port":        nullable(text, "The port on it."),
	"kind":           enum(actions.CableKinds, "What kind of cable it is."),
	"color":          nullable(text, "Such as blue."),
	"length_cm":      nullable(integer, "Length in centimeters."),
	"label":          nullable(text, "What's printed on its label."),
	"planned":        describe(boolean, "True for a cable that isn't run yet."),
}

type cableInput struct {
	FromDeviceID *int64           `json:"from_device_id"`
	FromPort     optional[string] `json:"from_port"`
	ToDeviceID   *int64           `json:"to_device_id"`
	ToPort       optional[string] `json:"to_port"`
	Kind         *string          `json:"kind"`
	Color        optional[string] `json:"color"`
	LengthCM     optional[int]    `json:"length_cm"`
	Label        optional[string] `json:"label"`
	Planned      *bool            `json:"planned"`
}

func (in cableInput) apply(d actions.CableDetails) actions.CableDetails {
	set(&d.FromDeviceID, in.FromDeviceID)
	set(&d.ToDeviceID, in.ToDeviceID)
	set(&d.Kind, in.Kind)
	set(&d.Planned, in.Planned)
	setOptional(in.FromPort, &d.FromPort, same)
	setOptional(in.ToPort, &d.ToPort, same)
	setOptional(in.Color, &d.Color, same)
	setOptional(in.LengthCM, &d.LengthCM, same)
	setOptional(in.Label, &d.Label, same)

	return d
}

func cableTools() []Tool {
	return []Tool{
		{
			Name: "cables_list", Title: "List cables",
			Description: "The cables at a site, or at every site, with the device and port at each end.",
			Schema:      object(map[string]any{"site_id": describe(integer, "Only this site's cables.")}), Effect: Read,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					SiteID int64 `json:"site_id"`
				}](call)
				if err != nil {
					return nil, err
				}
				return actions.Cables(ctx, in.SiteID)
			},
		},
		{
			Name: "cables_create", Title: "Add a cable",
			Description: "Record a cable between two devices at the same site. A port can hold one cable.",
			Schema:      object(cableProperties, "from_device_id", "to_device_id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[cableInput](call)
				if err != nil {
					return nil, err
				}
				return actions.CreateCable(ctx, in.apply(actions.CableDetails{}))
			},
		},
		{
			Name: "cables_update", Title: "Change a cable",
			Description: "Change a cable's ends, kind, color, length, or label. Leave out what stays the same.",
			Schema:      object(with(cableProperties, map[string]any{"id": id("cable")}), "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				cable, err := byID(call, actions.FindCable, ctx)
				if err != nil {
					return nil, err
				}
				in, err := Input[cableInput](call)
				if err != nil {
					return nil, err
				}
				return actions.UpdateCable(ctx, cable, in.apply(actions.CableDetailsOf(cable)))
			},
		},
		{
			Name: "cables_delete", Title: "Remove a cable",
			Description: "Remove a cable from Rackhand's records.",
			Schema:      object(map[string]any{"id": id("cable")}, "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				cable, err := byID(call, actions.FindCable, ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"removed": cable.ID}, actions.DeleteCable(ctx, cable)
			},
		},
	}
}

// set sets a field when its argument was sent.
func set[T any](field *T, value *T) {
	if value != nil {
		*field = *value
	}
}
