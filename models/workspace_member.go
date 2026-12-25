package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleAgent Role = "agent"
)

// WorkspaceMember is a person's place in one workspace. Deactivated members
// stay on record because their proposals do.
type WorkspaceMember struct {
	model.Model

	ID          int64 `json:"id"`
	WorkspaceID int64 `json:"-"`
	UserID      int64 `json:"-"`
	Role        Role  `json:"role"`
	// Whatsapp holds international digits, without a plus sign.
	Whatsapp  *string   `json:"-"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Workspace *Workspace `json:"-" model:"belongs_to"`
	User      *User      `json:"-" model:"belongs_to"`
}

func (m WorkspaceMember) IsAdmin() bool {
	return m.Role == RoleAdmin
}

// ActiveMember returns the user's membership in a workspace, or a not-found
// error when there is none or it was deactivated.
func ActiveMember(ctx context.Context, userID, workspaceID int64) (WorkspaceMember, error) {
	return model.Query[WorkspaceMember]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", userID).
		WhereEq("active", true).
		First(ctx)
}
