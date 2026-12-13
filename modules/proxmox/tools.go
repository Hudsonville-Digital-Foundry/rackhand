package proxmox

import (
	"context"

	"rackhand/tools"
)

type powerInput struct {
	VMID   int    `json:"vmid"`
	Action string `json:"action"`
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "proxmox_status", Title: "Proxmox status",
			Description: "The Proxmox cluster now: each node's state, CPU (a fraction of its cores) and memory in bytes, and every VM (qemu) and container (lxc) " +
				"with its ID, node, state, and load. A node's device_id is the device of the same name in the rack plan.",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Load(ctx) },
		},
		{
			Name: "proxmox_power", Title: "Start or stop a VM or container",
			Description: "Start, shut down, reboot, or stop a Proxmox VM or container by its ID from proxmox_status. Shutdown asks the guest to stop cleanly; " +
				"stop cuts it off at once and can lose unsaved data, so prefer shutdown. Confirm with the user first: this interrupts whatever the guest runs.",
			Schema: tools.Object(map[string]any{
				"vmid":   map[string]any{"type": "integer", "description": "The VM or container ID, such as 101."},
				"action": map[string]any{"type": "string", "enum": Actions},
			}, "vmid", "action"),
			Effect: tools.Write, Destructive: true,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[powerInput](call)
				if err != nil {
					return nil, err
				}
				task, err := Power(ctx, in.VMID, in.Action)
				if err != nil {
					return nil, err
				}
				return map[string]any{"vmid": in.VMID, "action": in.Action, "task": task}, nil
			},
		},
	}
}
