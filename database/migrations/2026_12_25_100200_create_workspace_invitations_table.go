package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspaceInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "workspace_invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("email")
		table.Enum("role", "admin", "agent")
		table.String("token_hash").Unique()
		table.Timestamp("expires_at")
		table.Timestamps()

		table.Unique("workspace_id", "email")
	})
}
