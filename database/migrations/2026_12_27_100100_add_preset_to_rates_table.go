package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPresetToRatesTable(ctx context.Context) error {
	return schema.Alter(ctx, "rates", func(table *schema.Blueprint) {
		table.ForeignID("plan_id").Nullable().Change()
		table.ForeignID("preset_id").Nullable().Constrained().CascadeOnDelete()
		table.Index("preset_id")
		table.Unique("preset_id", "method", "installments", "settlement_days", "settlement_unit")
	})
}
