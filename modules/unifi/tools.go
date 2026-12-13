package unifi

import (
	"context"

	"rackhand/tools"
)

type restartInput struct {
	Device string `json:"device"`
}

type powerCycleInput struct {
	Device string `json:"device"`
	Port   int    `json:"port"`
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "unifi_status", Title: "UniFi status",
			Description: "The UniFi site now: every adopted device with its state, model, address, firmware, uptime, CPU and memory percent, " +
				"ports (state, speed, PoE) and how many clients connect through it, the count of wired and wireless clients, and each cable in the " +
				"rack plan checked against the switch port it plugs into (up, down, missing, or unset when the cable names no port). " +
				"A device's device_id is the rack-plan device with the same name or address.",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Load(ctx) },
		},
		{
			Name: "unifi_restart", Title: "Restart a UniFi device",
			Description: "Restart a UniFi device, by its ID or name from unifi_status. Everything connected through it drops off for a minute or two, " +
				"and restarting the gateway takes the whole network down. Confirm with the user first.",
			Schema: tools.Object(map[string]any{
				"device": map[string]any{"type": "string", "description": "The device's ID or name."},
			}, "device"),
			Effect: tools.Write, Destructive: true,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[restartInput](call)
				if err != nil {
					return nil, err
				}
				if err := Restart(ctx, in.Device); err != nil {
					return nil, err
				}
				return map[string]any{"device": in.Device, "restarting": true}, nil
			},
		},
		{
			Name: "unifi_power_cycle", Title: "Power-cycle a PoE port",
			Description: "Cut power to a switch port that supplies PoE for a moment, which restarts the camera, access point or other device it powers. " +
				"Confirm with the user first.",
			Schema: tools.Object(map[string]any{
				"device": map[string]any{"type": "string", "description": "The switch's ID or name."},
				"port":   map[string]any{"type": "integer", "description": "The port number, from 1."},
			}, "device", "port"),
			Effect: tools.Write, Destructive: true,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[powerCycleInput](call)
				if err != nil {
					return nil, err
				}
				if err := PowerCycle(ctx, in.Device, in.Port); err != nil {
					return nil, err
				}
				return map[string]any{"device": in.Device, "port": in.Port, "power_cycled": true}, nil
			},
		},
	}
}
