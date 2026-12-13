package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createServicesTable holds what the lab runs: the tiles on Home, grouped, each optionally placed
// on the device that runs it, with the result of its last status check.
func createServicesTable(ctx context.Context) error {
	return schema.Create(ctx, "services", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("group_name")
		table.String("url").Nullable()
		table.String("icon").Nullable()
		table.String("description").Nullable()
		table.ForeignID("device_id").Nullable().Constrained().NullOnDelete()
		table.Integer("position").Default(0)
		table.Boolean("check_enabled").Default(true)
		table.String("status").Default("unknown")
		table.Integer("status_code").Nullable()
		table.Integer("latency_ms").Nullable()
		table.Timestamp("checked_at").Nullable()
		table.Timestamps()

		table.Index("group_name", "position")
	})
}
