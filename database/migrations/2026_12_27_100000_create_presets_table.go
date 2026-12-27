package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPresetsTable(ctx context.Context) error {
	return schema.Create(ctx, "presets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("competitor")
		table.Integer("terminal_fee_cents")
		table.String("source")
		table.Date("dated_on")
		table.Boolean("active")
		table.Timestamps()

		table.Index("workspace_id")
	})
}
