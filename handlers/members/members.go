package members

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/internal/phone"
	"app/members"
	"app/models"
)

type row struct {
	models.WorkspaceMember
	Name     string `json:"name"`
	Email    string `json:"email"`
	Whatsapp string `json:"whatsapp"`
	IsYou    bool   `json:"is_you"`
}

type invitationRow struct {
	models.WorkspaceInvitation
	Expired bool `json:"expired"`
}

func Index(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	found, err := access.Scoped[models.WorkspaceMember](a).With("user").OrderByDesc("active").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	pending, err := access.Scoped[models.WorkspaceInvitation](a).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]row, 0, len(found))
	for _, m := range found {
		rows = append(rows, row{m, m.User.Name, m.User.Email, phone.DisplayStored(m.Whatsapp), m.ID == a.Member.ID})
	}
	invitations := make([]invitationRow, 0, len(pending))
	for _, i := range pending {
		invitations = append(invitations, invitationRow{i, !i.ExpiresAt.After(date.Now(r))})
	}
	return a.Render(r, "Members", inertia.Props{
		"members": rows, "invitations": invitations, "invitation_days": members.InvitationDays,
	})
}

type activeForm struct {
	Active *bool `json:"active"`
}

func (f *activeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Active, rule.Required))
}

func Update(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[activeForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		member, err := access.Scoped[models.WorkspaceMember](a).FromRoute(r, "member")
		if err != nil {
			return err
		}
		return members.SetActive(r, a.Member, member, *form.Active)
	})
	if errors.Is(err, members.ErrOwnAccess) {
		return web.Invalid("active", "No podés desactivarte. Siempre tiene que quedar un admin.")
	}
	if err != nil {
		return web.Fail(err)
	}
	status := "Desactivamos el acceso."
	if *form.Active {
		status = "Reactivamos el acceso."
	}
	return web.RedirectRoute("workspaces.members", "workspace", a.Workspace.ID).With("status", status)
}
