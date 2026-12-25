package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTable(ctx context.Context) error {
	return schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("logo_path").Nullable()
		table.String("brand_color")
		table.String("whatsapp").Nullable()
		table.Integer("validity_days")
		table.Integer("reference_rate_bps").Nullable()
		table.Timestamps()
	})
}
