// Package profile is what members decide about themselves in a workspace.
package profile

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/internal/phone"
	"app/rules"
)

type Form struct {
	Whatsapp *string `json:"whatsapp"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Whatsapp, rule.Max(32), rules.Whatsapp))
}

func Edit(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	return a.Render(r, "Profile", inertia.Props{"whatsapp": phone.DisplayStored(a.Member.Whatsapp)})
}

func Update(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	whatsapp, err := phone.Normalize(form.Whatsapp)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &a.Member, db.Values{"whatsapp": whatsapp}); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.profile", "workspace", a.Workspace.ID).With("status", "Guardamos tu WhatsApp.")
}
