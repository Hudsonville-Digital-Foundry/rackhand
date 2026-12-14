package notifications

import (
	"context"

	"rackhand/tools"
)

type removeInput struct {
	Device int64 `json:"device"`
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "notifications_status", Title: "Phone notifications",
			Description: "The devices you turned phone notifications on in (name, when each was last notified, its last error), " +
				"the lab problems already sent that haven't cleared yet, and what the module sends (warnings, services going down, cleared).",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				devices, err := DevicesOf(ctx, call.User.ID)
				if err != nil {
					return nil, err
				}
				open, err := Open(ctx)
				if err != nil {
					return nil, err
				}
				o, err := optionsOf(ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"devices": devices,
					"open":    open,
					"sends":   map[string]bool{"critical": true, "warnings": o.warnings, "services_down": !o.skipServices, "cleared": !o.skipCleared},
				}, nil
			},
		},
		{
			Name: "notifications_send_test", Title: "Send a test notification",
			Description: "Send a test push to each of your devices with notifications on, and say how many it reached.",
			Schema:      tools.Object(map[string]any{}), Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				sent, err := SendTest(ctx, call.User.ID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"sent": sent}, nil
			},
		},
		{
			Name: "notifications_remove_device", Title: "Stop notifications to a device",
			Description: "Stop phone notifications to one of your devices, by its ID from notifications_status. " +
				"To turn them back on, open Rackhand's Notifications page on that device.",
			Schema: tools.Object(map[string]any{"device": map[string]any{"type": "integer"}}, "device"),
			Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[removeInput](call)
				if err != nil {
					return nil, err
				}
				if err := RemoveDevice(ctx, call.User.ID, in.Device); err != nil {
					return nil, err
				}
				return map[string]any{"removed": in.Device}, nil
			},
		},
	}
}
