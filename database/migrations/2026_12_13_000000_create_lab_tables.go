package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLabTables holds the physical lab: sites, the racks in them, the devices in the racks (or
// on a shelf), and the cables between devices. Planned racks, devices, and cables sit beside the
// real ones, so a layout can be worked out before anything is moved.
func createLabTables(ctx context.Context) error {
	err := schema.Create(ctx, "sites", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("location").Nullable()
		table.Text("notes").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "racks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("site_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("units")
		table.String("width").Default("19")
		table.Integer("depth_mm").Nullable()
		table.Boolean("planned").Default(false)
		table.Text("notes").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("site_id").Constrained().CascadeOnDelete()
		table.ForeignID("rack_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.String("kind")
		table.String("make").Nullable()
		table.String("model").Nullable()
		table.Integer("position").Nullable()
		table.Integer("height").Default(1)
		table.String("face").Default("front")
		table.Boolean("full_depth").Default(true)
		table.Integer("power_watts").Nullable()
		table.Integer("ports").Default(0)
		table.String("address").Nullable()
		table.Boolean("planned").Default(false)
		table.Text("notes").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "cables", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("site_id").Constrained().CascadeOnDelete()
		table.ForeignID("from_device_id").References("devices").CascadeOnDelete()
		table.String("from_port").Nullable()
		table.ForeignID("to_device_id").References("devices").CascadeOnDelete()
		table.String("to_port").Nullable()
		table.String("kind").Default("ethernet")
		table.String("color").Nullable()
		table.Integer("length_cm").Nullable()
		table.String("label").Nullable()
		table.Boolean("planned").Default(false)
		table.Timestamps()
	})
}
