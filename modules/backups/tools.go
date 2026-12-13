package backups

import (
	"context"

	"rackhand/tools"
)

type runInput struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
}

func moduleTools() []tools.Tool {
	return []tools.Tool{
		{
			Name: "backups_list", Title: "Backup jobs",
			Description: "Every backup CronJob in the cluster with its schedule, when it last succeeded, the result of its latest run " +
				"(succeeded, failed or running), and whether it's overdue (no success within max_age_hours).",
			Schema: tools.Object(map[string]any{}), Effect: tools.Read,
			Run: func(ctx context.Context, _ tools.Call) (any, error) { return Load(ctx) },
		},
		{
			Name: "backups_run", Title: "Run a backup now",
			Description: "Start a backup CronJob now, as kubectl create job --from=cronjob does, by its namespace and name from backups_list.",
			Schema: tools.Object(map[string]any{
				"namespace": map[string]any{"type": "string"},
				"name":      map[string]any{"type": "string"},
			}, "namespace", "name"),
			Effect: tools.Write,
			Run: func(ctx context.Context, call tools.Call) (any, error) {
				in, err := tools.Input[runInput](call)
				if err != nil {
					return nil, err
				}
				job, err := Run(ctx, in.Namespace, in.Name)
				if err != nil {
					return nil, err
				}
				return map[string]any{"job": job}, nil
			},
		},
	}
}
