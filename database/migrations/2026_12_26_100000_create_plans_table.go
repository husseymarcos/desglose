package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlansTable(ctx context.Context) error {
	return schema.Create(ctx, "plans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("terminal_fee_cents")
		table.Boolean("active")
		table.Timestamps()

		table.Index("workspace_id")
	})
}
