package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProposalsTable(ctx context.Context) error {
	return schema.Create(ctx, "proposals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("agent_member_id").References("workspace_members").CascadeOnDelete()
		table.ForeignID("plan_id").Nullable().Constrained().CascadeOnDelete()
		table.String("merchant_name")
		table.String("tax_status")
		table.String("situation")
		table.String("statement_month").Nullable()
		table.String("current_source").Nullable()
		table.Integer("vat_bps")
		table.Text("note").Nullable()
		table.Text("input_json")
		table.String("status")
		table.String("token").Nullable()
		table.Text("snapshot_json").Nullable()
		table.Timestamp("shared_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Unique("token")
		table.Index("workspace_id", "agent_member_id")
		table.Index("workspace_id", "status")
	})
}
