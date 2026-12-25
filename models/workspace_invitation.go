package models

import (
	"time"

	"go.laravel.com/model"
)

// WorkspaceInvitation is a pending invitation. Accepting or revoking it deletes
// the row, so a link works once. Only a hash of the token is stored.
type WorkspaceInvitation struct {
	model.Model

	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"-"`
	Email       string    `json:"email"`
	Role        Role      `json:"role"`
	TokenHash   string    `json:"-"`
	ExpiresAt   time.Time `json:"-"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`

	Workspace *Workspace `json:"-" model:"belongs_to"`
}
