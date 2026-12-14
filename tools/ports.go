package tools

import (
	"context"

	"rackhand/actions"
)

var portProperties = map[string]any{
	"device_id": describe(integer, "The device the port is on, from devices_list."),
	"name":      describe(text, "What the port is called on the device, such as 1, eth0, SFP+ 1, or PSU 1. Cables name their ports with it."),
	"kind":      enum(actions.PortKinds, "The socket: rj45, sfp, sfp-plus, sfp28, qsfp, lc (fiber), power-in, power-out, usb, console, hdmi, or other."),
	"face":      enum(actions.DeviceFaces, "Whether it's on the front or the rear."),
	"speed":     nullable(text, "Such as 1G, 2.5G, or 10G."),
	"poe":       describe(boolean, "True when it gives Power over Ethernet."),
	"notes":     nullable(text, "Anything worth knowing, such as a VLAN."),
}

type portInput struct {
	DeviceID *int64           `json:"device_id"`
	Name     *string          `json:"name"`
	Kind     *string          `json:"kind"`
	Face     *string          `json:"face"`
	Speed    optional[string] `json:"speed"`
	PoE      *bool            `json:"poe"`
	Notes    optional[string] `json:"notes"`
}

func (in portInput) apply(d actions.PortDetails) actions.PortDetails {
	set(&d.DeviceID, in.DeviceID)
	set(&d.Name, in.Name)
	set(&d.Kind, in.Kind)
	set(&d.Face, in.Face)
	set(&d.PoE, in.PoE)
	setOptional(in.Speed, &d.Speed, same)
	setOptional(in.Notes, &d.Notes, same)

	return d
}

func portTools() []Tool {
	return []Tool{
		{
			Name: "ports_list", Title: "List ports and what's plugged in",
			Description: "The ports on a device, or on every device at a site, in order, each with the cable plugged into it (its kind, color, " +
				"and the device and port at the other end) or null when it's free. This is the lab's wiring diagram.",
			Schema: object(map[string]any{
				"device_id": describe(integer, "Only this device's ports."),
				"site_id":   describe(integer, "Only this site's ports."),
			}), Effect: Read,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					DeviceID int64 `json:"device_id"`
					SiteID   int64 `json:"site_id"`
				}](call)
				if err != nil {
					return nil, err
				}
				return actions.Wiring(ctx, in.SiteID, in.DeviceID)
			},
		},
		{
			Name: "ports_create", Title: "Add ports to a device",
			Description: "Record a port on a device. To add a numbered run in one go, send count with prefix and start instead of name: " +
				"prefix eth, start 0, count 4 adds eth0 to eth3. Names the device already has are left out.",
			Schema: object(with(portProperties, map[string]any{
				"count":  with(integer, map[string]any{"minimum": 1, "maximum": 128, "description": "How many numbered ports to add."}),
				"prefix": describe(text, "Put before each number, such as eth or Outlet with a trailing space. Blank names them 1, 2, 3."),
				"start":  with(integer, map[string]any{"minimum": 0, "description": "The first number, 1 unless sent."}),
			}), "device_id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					portInput
					Count  int    `json:"count"`
					Prefix string `json:"prefix"`
					Start  *int   `json:"start"`
				}](call)
				if err != nil {
					return nil, err
				}
				d := in.apply(actions.PortDetails{})
				if in.Count > 0 {
					start := 1
					set(&start, in.Start)
					return actions.AddPorts(ctx, actions.PortRun{
						DeviceID: d.DeviceID, Prefix: in.Prefix, Start: start, Count: in.Count, Kind: d.Kind, Face: d.Face, Speed: d.Speed, PoE: d.PoE,
					})
				}
				return actions.CreatePort(ctx, d)
			},
		},
		{
			Name: "ports_add_from_faceplate", Title: "Add a faceplate's ports",
			Description: "Give a device every port its faceplate comes with, leaving out names it already has.",
			Schema:      object(map[string]any{"device_id": describe(integer, "The device, which needs a faceplate.")}, "device_id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				in, err := Input[struct {
					DeviceID int64 `json:"device_id"`
				}](call)
				if err != nil {
					return nil, err
				}
				device, err := actions.FindDevice(ctx, in.DeviceID)
				if err != nil {
					return nil, err
				}
				return actions.AddFaceplatePorts(ctx, device)
			},
		},
		{
			Name: "ports_update", Title: "Change a port",
			Description: "Rename a port or change its kind, face, speed, PoE, or notes. Leave out what stays the same. A cable plugged into it follows a new name.",
			Schema:      object(with(portProperties, map[string]any{"id": id("port")}), "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				port, err := byID(call, actions.FindPort, ctx)
				if err != nil {
					return nil, err
				}
				in, err := Input[portInput](call)
				if err != nil {
					return nil, err
				}
				return actions.UpdatePort(ctx, port, in.apply(actions.PortDetailsOf(port)))
			},
		},
		{
			Name: "ports_delete", Title: "Remove a port",
			Description: "Remove a port from Rackhand's records. A cable plugged into it stays, with that end's port left blank.",
			Schema:      object(map[string]any{"id": id("port")}, "id"), Effect: Write,
			Run: func(ctx context.Context, call Call) (any, error) {
				port, err := byID(call, actions.FindPort, ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"removed": port.Name}, actions.DeletePort(ctx, port)
			},
		},
	}
}
