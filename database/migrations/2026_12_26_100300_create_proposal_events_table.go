package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProposalEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "proposal_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("proposal_id").Constrained().CascadeOnDelete()
		table.String("type")
		table.String("visit_hash")
		table.Timestamp("occurred_at")

		table.Index("workspace_id", "proposal_id", "occurred_at")
		table.Index("proposal_id", "visit_hash", "type", "occurred_at")
	})
}
