package invitations

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/members"
	"app/models"
)

type inviteForm struct {
	Email string      `json:"email" transform:"lowercase"`
	Role  models.Role `json:"role"`
}

func (f *inviteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleAgent)),
	)
}

func Store(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[inviteForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		return members.Invite(r, a.Workspace, *models.CurrentUser(r), form.Email, form.Role)
	})
	switch {
	case errors.Is(err, members.ErrAlreadyMember):
		return web.Invalid("email", "Esa persona ya está en tu red.")
	case errors.Is(err, members.ErrDeactivatedMember):
		return web.Invalid("email", "Esa persona está desactivada. Reactivala desde la lista.")
	case err != nil:
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.members", "workspace", a.Workspace.ID).With("status", "Mandamos la invitación a "+form.Email+".")
}

func Destroy(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		invitation, err := access.Scoped[models.WorkspaceInvitation](a).FromRoute(r, "invitation")
		if err != nil {
			return err
		}
		return model.Delete(r, &invitation)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.members", "workspace", a.Workspace.ID).With("status", "Anulamos la invitación.")
}

// Show opens an invitation. It only reads, because mail scanners open links.
func Show(r *web.Request) *web.Response {
	invitation, err := members.FindInvitation(r, r.PathValue("token"))
	if err != nil {
		return fail(err)
	}
	brand, err := access.BrandOf(r, *invitation.Workspace)
	if err != nil {
		return web.Fail(err)
	}

	step := "register"
	if user := models.CurrentUser(r); user != nil {
		step = "accept"
		if user.Email != invitation.Email {
			step = "wrong_account"
		}
	} else if exists, err := accountExists(r, invitation.Email); err != nil {
		return web.Fail(err)
	} else if exists {
		step = "login"
	}
	return inertia.Render("Invitation", inertia.Props{
		"workspace": brand, "email": invitation.Email, "role": invitation.Role,
		"token": r.PathValue("token"), "step": step,
	})
}

// Login sits behind the login page, which returns here once it is done.
func Login(r *web.Request) *web.Response {
	return web.RedirectRoute("invitations.show", "token", r.PathValue("token"))
}

type accountForm struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *accountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// Accept joins the workspace, creating the account when there is none.
func Accept(r *web.Request) *web.Response {
	token := r.PathValue("token")
	invitation, err := members.FindInvitation(r, token)
	if err != nil {
		return fail(err)
	}

	if user := models.CurrentUser(r); user != nil {
		return join(r, token, user)
	}
	exists, err := accountExists(r, invitation.Email)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.RedirectRoute("invitations.login", "token", token)
	}

	form, err := r.Validate[accountForm]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	// The link arrived at this address, so it is verified.
	now := date.Now(r)
	return join(r, token, &models.User{
		Name: strings.TrimSpace(form.Name), Email: invitation.Email, Password: hashed, EmailVerifiedAt: &now,
	})
}

func join(r *web.Request, token string, user *models.User) *web.Response {
	isNew := user.ID == 0
	var workspaceID int64
	err := db.Transaction(r, func(ctx context.Context) error {
		if isNew {
			if err := model.Create(ctx, user); err != nil {
				return err
			}
		}
		invitation, err := members.Join(ctx, token, *user)
		workspaceID = invitation.WorkspaceID
		return err
	})
	if errors.Is(err, members.ErrWrongAccount) {
		return web.RedirectRoute("invitations.show", "token", token)
	}
	if err != nil {
		return fail(err)
	}
	if isNew {
		if err := auth.Login(r, user, false); err != nil {
			return web.Fail(err)
		}
	}
	return web.RedirectRoute("workspaces.profile", "workspace", workspaceID).
		With("status", "Ya estás adentro. Cargá tu WhatsApp para que los comercios te respondan.")
}

func accountExists(ctx context.Context, email string) (bool, error) {
	return model.Query[models.User]().WhereEq("email", email).Exists(ctx)
}

func fail(err error) *web.Response {
	if errors.Is(err, members.ErrInvitationGone) {
		return inertia.Render("InvitationGone").WithStatus(http.StatusNotFound)
	}
	return web.Fail(err)
}
