package settings

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/internal/percent"
	"app/internal/phone"
	"app/internal/rates"
	"app/logos"
	"app/rules"
)

const logoMessage = "Subí un logo PNG, JPG o WebP que se pueda abrir."

type Form struct {
	Name          string      `json:"name"`
	BrandColor    string      `json:"brand_color" transform:"lowercase"`
	Whatsapp      *string     `json:"whatsapp"`
	ValidityDays  int64       `json:"validity_days"`
	ReferenceRate *string     `json:"reference_rate"`
	Logo          *web.Upload `json:"logo"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.BrandColor, rule.Required, rule.Regex(`^#[0-9a-f]{6}$`).Message("Elegí un color como #0a4dff.")),
		rule.Field(&f.Whatsapp, rule.Max(32), rules.Whatsapp),
		rule.Field(&f.ValidityDays, rule.Required, rule.Between(int64(1), 365)),
		rule.Field(&f.ReferenceRate, referenceRate),
		rule.Field(&f.Logo, rule.Mimes("png", "jpg", "webp").Message(logoMessage), rule.Max(2048).Message("El logo puede pesar hasta 2 MB.")),
	)
}

var referenceRate = rule.Func(func(_ context.Context, field validation.Field) error {
	if bps, err := percent.Parse(field.String()); err != nil || bps > rates.MaxAnnualRateBps {
		return field.Fail("Ingresá un porcentaje entre 0 y " + percent.Format(rates.MaxAnnualRateBps) + ", con hasta dos decimales.")
	}
	return nil
})

func Edit(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	rate := ""
	if a.Workspace.ReferenceRateBps != nil {
		rate = percent.Format(*a.Workspace.ReferenceRateBps)
	}
	return a.Render(r, "Settings", inertia.Props{
		"whatsapp":       phone.DisplayStored(a.Workspace.Whatsapp),
		"validity_days":  a.Workspace.ValidityDays,
		"reference_rate": rate,
	})
}

func Update(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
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
	values := db.Values{
		"name": strings.TrimSpace(form.Name), "brand_color": form.BrandColor, "whatsapp": whatsapp,
		"validity_days": form.ValidityDays, "reference_rate_bps": nil,
	}
	if form.ReferenceRate != nil {
		if values["reference_rate_bps"], err = percent.Parse(*form.ReferenceRate); err != nil {
			return web.Fail(err)
		}
	}
	if form.Logo != nil {
		path, err := storeLogo(r, a.Workspace.ID, form.Logo)
		if errors.Is(err, logos.ErrUnusable) {
			return web.Invalid("logo", logoMessage)
		}
		if err != nil {
			return web.Fail(err)
		}
		values["logo_path"] = path
	}

	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		return model.Update(r, &a.Workspace, values)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.settings", "workspace", a.Workspace.ID).With("status", "Guardamos los cambios.")
}

func DestroyLogo(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		return logos.Remove(r, a.Workspace)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.settings", "workspace", a.Workspace.ID).With("status", "Quitamos el logo.")
}

func storeLogo(ctx context.Context, workspaceID int64, upload *web.Upload) (string, error) {
	file, err := upload.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := logos.Prepare(file)
	if err != nil {
		return "", err
	}
	return logos.Store(ctx, workspaceID, data)
}
