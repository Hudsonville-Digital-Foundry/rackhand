package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPortsTable records each device's ports, so the wiring can say which port a cable plugs
// into, and gives devices the faceplate they're drawn with.
func createPortsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "devices", func(table *schema.Blueprint) {
		table.String("faceplate").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "ports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("device_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("kind").Default("rj45")
		table.String("face").Default("front")
		table.String("speed").Nullable()
		table.Boolean("poe").Default(false)
		table.Integer("position").Default(0)
		table.Text("notes").Nullable()
		table.Timestamps()
		table.Unique("device_id", "name")
	})
}
