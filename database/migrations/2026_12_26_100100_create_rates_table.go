package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRatesTable(ctx context.Context) error {
	return schema.Create(ctx, "rates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("plan_id").Constrained().CascadeOnDelete()
		table.String("method")
		table.Integer("installments")
		table.Integer("settlement_days")
		table.String("settlement_unit")
		table.Integer("fee_bps")
		table.Integer("financing_bps")
		table.Timestamps()

		table.Unique("plan_id", "method", "installments", "settlement_days", "settlement_unit")
		table.Index("workspace_id")
	})
}
