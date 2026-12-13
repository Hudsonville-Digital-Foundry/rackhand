package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAppTables holds Rackhand's own state: module switches and their encrypted connection
// settings, app settings such as the theme, the audit log, and the last hour of changes for open
// pages.
func createAppTables(ctx context.Context) error {
	err := schema.Create(ctx, "modules", func(table *schema.Blueprint) {
		table.ID()
		table.String("module").Unique()
		table.Boolean("enabled").Default(false)
		table.Text("settings").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.Text("value")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Nullable()
		table.String("user_name").Default("")
		table.String("via").Default("web")
		table.String("action")
		table.String("subject").Default("")
		table.Text("details").Nullable()
		table.Timestamp("created_at")

		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "live_events", func(table *schema.Blueprint) {
		table.ID()
		table.String("channel")
		table.String("event")
		table.BigInteger("by_user_id").Nullable()
		table.String("by_name").Default("")
		table.String("note").Default("")
		table.Timestamp("created_at")

		table.Index("channel", "id")
		table.Index("created_at")
	})
}
