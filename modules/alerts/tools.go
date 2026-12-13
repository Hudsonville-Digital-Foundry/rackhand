package alerts

import (
	"context"

	"rackhand/tools"
)

type silenceInput struct {
	Fingerprint string `json:"fingerprint"`
	Duration    string `json:"duration"`
	Comment     string `json:"comment"`
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "alerts_list", Title: "List firing alerts",
			Description: "Every alert Alertmanager has firing and not silenced, critical first: its name, severity, summary, labels, and when it started.",
			Schema:      tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Firing(ctx) },
		},
		{
			Name: "alerts_silence", Title: "Silence an alert",
			Description: "Silence one firing alert, by its fingerprint from alerts_list, for 1h, 4h, 1d or 1w. It matches that alert's exact labels, so " +
				"others keep paging. Confirm with the user first: a silenced alert stops paging anyone.",
			Schema: tools.Object(map[string]any{
				"fingerprint": map[string]any{"type": "string"},
				"duration":    map[string]any{"type": "string", "enum": []string{"1h", "4h", "1d", "1w"}},
				"comment":     map[string]any{"type": "string", "description": "Why, for whoever reads the silence later."},
			}, "fingerprint", "duration"),
			Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[silenceInput](call)
				if err != nil {
					return nil, err
				}
				id, err := Silence(ctx, in.Fingerprint, in.Duration, in.Comment)
				if err != nil {
					return nil, err
				}
				return map[string]any{"silence_id": id, "duration": in.Duration}, nil
			},
		},
	}
}
