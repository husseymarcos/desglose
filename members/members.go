// Package members owns who belongs to a workspace: creating it, inviting
// people, joining and losing access. Refusals are sentinel errors.
package members

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

const (
	InvitationDays = 7
	invitationLife = InvitationDays * 24 * time.Hour
)

var (
	ErrAlreadyMember     = errors.New("members: already a member of this workspace")
	ErrDeactivatedMember = errors.New("members: a deactivated member has that email")
	ErrInvitationGone    = errors.New("members: the invitation expired, was used or was revoked")
	ErrWrongAccount      = errors.New("members: the invitation is for another email")
	ErrOwnAccess         = errors.New("members: admins cannot deactivate themselves")
)

// Found creates a workspace with the user as its admin. Call it in the
// transaction that creates the user.
func Found(ctx context.Context, user models.User, name string) error {
	workspace := models.NewWorkspace(name)
	if err := model.Create(ctx, &workspace); err != nil {
		return err
	}
	return model.Create(ctx, &models.WorkspaceMember{
		WorkspaceID: workspace.ID, UserID: user.ID, Role: models.RoleAdmin, Active: true,
	})
}

// Invite emails a link to join the workspace. A new invitation replaces the
// pending one for the same email. Call it in a transaction.
func Invite(ctx context.Context, workspace models.Workspace, inviter models.User, email string, role models.Role) error {
	member, err := memberByEmail(ctx, workspace.ID, email)
	if err == nil {
		if member.Active {
			return ErrAlreadyMember
		}
		return ErrDeactivatedMember
	}
	if !db.IsNotFound(err) {
		return err
	}

	_, err = model.Query[models.WorkspaceInvitation]().
		WhereEq("workspace_id", workspace.ID).WhereEq("email", email).Delete(ctx)
	if err != nil {
		return err
	}
	token := rand.Text()
	if err := model.Create(ctx, &models.WorkspaceInvitation{
		WorkspaceID: workspace.ID, Email: email, Role: role,
		TokenHash: hash(token), ExpiresAt: date.Now(ctx).Add(invitationLife),
	}); err != nil {
		return err
	}
	return mail.To(mail.Addr(email)).Queue(ctx, mails.WorkspaceInvitation{
		Inviter: inviter.Name, Workspace: workspace.Name, Token: token, Days: InvitationDays,
	})
}

// FindInvitation returns the live invitation behind a token, with its
// workspace, or ErrInvitationGone.
func FindInvitation(ctx context.Context, token string) (models.WorkspaceInvitation, error) {
	invitation, err := model.Query[models.WorkspaceInvitation]().
		WhereEq("token_hash", hash(token)).WhereGt("expires_at", date.Now(ctx)).
		With("workspace").First(ctx)
	if db.IsNotFound(err) {
		return invitation, ErrInvitationGone
	}
	return invitation, err
}

// Join uses up an invitation and makes the user a member. Call it in a
// transaction: of two simultaneous uses, only one finds the invitation.
func Join(ctx context.Context, token string, user models.User) (models.WorkspaceInvitation, error) {
	invitation, err := FindInvitation(ctx, token)
	if err != nil {
		return invitation, err
	}
	if invitation.Email != user.Email {
		return invitation, ErrWrongAccount
	}
	if err := model.Delete(ctx, &invitation); err != nil {
		return invitation, err
	}
	return invitation, model.Create(ctx, &models.WorkspaceMember{
		WorkspaceID: invitation.WorkspaceID, UserID: user.ID, Role: invitation.Role, Active: true,
	})
}

// SetActive gives or takes away a member's access. Admins cannot take their
// own, so the one acting always remains and a workspace never runs out.
func SetActive(ctx context.Context, actor, member models.WorkspaceMember, active bool) error {
	if !active && actor.ID == member.ID {
		return ErrOwnAccess
	}
	return model.Update(ctx, &member, db.Values{"active": active})
}

func memberByEmail(ctx context.Context, workspaceID int64, email string) (models.WorkspaceMember, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		return models.WorkspaceMember{}, err
	}
	return model.Query[models.WorkspaceMember]().
		WhereEq("workspace_id", workspaceID).WhereEq("user_id", user.ID).First(ctx)
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
