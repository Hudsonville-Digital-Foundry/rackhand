package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createNotificationTables holds the Phone notifications module's state: each browser or installed
// app someone turned notifications on in, and the problems already sent, so each is sent once
// when it starts and once when it clears.
func createNotificationTables(ctx context.Context) error {
	err := schema.Create(ctx, "push_devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("endpoint")
		// Endpoints can be longer than an index allows, so they're matched by hash.
		table.String("endpoint_hash").Unique()
		table.String("p256dh")
		table.String("auth")
		table.Timestamp("last_sent_at").Nullable()
		table.String("last_error").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "notification_states", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.String("module")
		table.String("level")
		table.String("title")
		table.Text("detail").Nullable()
		table.String("href").Nullable()
		table.Integer("missed").Default(0)
		table.Timestamp("started_at")
	})
}
