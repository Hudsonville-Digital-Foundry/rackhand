package truenas

import (
	"context"

	"rackhand/tools"
)

type scrubInput struct {
	Pool string `json:"pool"`
}

type replicateInput struct {
	Replication int64 `json:"replication"`
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "truenas_status", Title: "TrueNAS status",
			Description: "The TrueNAS system now: its version and uptime, each pool's health, size, allocated and free bytes and last or running scrub, " +
				"periodic snapshot tasks and replication tasks with their last run and any error, and TrueNAS's own alerts that aren't dismissed.",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Load(ctx) },
		},
		{
			Name: "truenas_scrub", Title: "Scrub a pool",
			Description: "Start a scrub of a TrueNAS pool now, by name. A scrub reads every block to find and repair errors and slows the pool while it runs, " +
				"sometimes for hours. Confirm with the user first.",
			Schema: tools.Object(map[string]any{
				"pool": map[string]any{"type": "string", "description": "The pool's name, such as tank."},
			}, "pool"),
			Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[scrubInput](call)
				if err != nil {
					return nil, err
				}
				if err := Scrub(ctx, in.Pool); err != nil {
					return nil, err
				}
				return map[string]any{"pool": in.Pool, "started": true}, nil
			},
		},
		{
			Name: "truenas_replicate", Title: "Run a replication task",
			Description: "Run a TrueNAS replication task now, by its ID from truenas_status, instead of waiting for its schedule.",
			Schema: tools.Object(map[string]any{
				"replication": map[string]any{"type": "integer", "description": "The replication task's ID."},
			}, "replication"),
			Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[replicateInput](call)
				if err != nil {
					return nil, err
				}
				if err := Replicate(ctx, in.Replication); err != nil {
					return nil, err
				}
				return map[string]any{"replication": in.Replication, "started": true}, nil
			},
		},
	}
}
