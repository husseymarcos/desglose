// Package presets is the admin's side of competitor rate presets:
// listing them for every member, and creating, editing, duplicating
// and archiving them for admins. A preset always carries its source
// and date, and warns when the source is more than 90 days old.
package presets

import (
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/internal/money"
	"app/internal/rateform"
	"app/internal/rates"
	"app/models"
)

// competitorSuggestions are only names: no competitor rates come
// preloaded, because they would go stale without anyone noticing.
var competitorSuggestions = []string{"Mercado Pago", "Getnet", "Payway", "PosNet", "Clover"}

type form struct {
	Competitor  string           `json:"competitor"`
	TerminalFee string           `json:"terminal_fee"`
	Source      string           `json:"source"`
	DatedOn     date.Date        `json:"dated_on"`
	Rates       []rateform.Input `json:"rates"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Competitor, rule.Required, rule.Max(80)),
		rule.Field(&f.Source, rule.Required, rule.Max(160)),
		rule.Field(&f.DatedOn, rule.Required, rule.TodayOrBefore.
			Message("La fecha de la fuente no puede ser futura.")),
		rule.Field(&f.TerminalFee, rule.Max(20)),
		rule.Field(&f.Rates, rule.Required.Message("Agregá al menos una tasa."), rule.Max(100)),
	)
}

type decoded struct {
	competitor  string
	terminalFee int64
	source      string
	datedOn     date.Date
	rates       []rateform.Parsed
}

func decode(r *web.Request) (decoded, *web.Response) {
	f, err := r.Validate[form]()
	if err != nil {
		return decoded{}, web.Fail(err)
	}
	out := decoded{
		competitor: strings.TrimSpace(f.Competitor), source: strings.TrimSpace(f.Source),
		datedOn: f.DatedOn,
	}
	var invalid validation.Errors
	if strings.TrimSpace(f.TerminalFee) == "" {
		out.terminalFee = 0
	} else {
		fee, err := money.Parse(f.TerminalFee)
		if err != nil || fee > rates.MaxVolume {
			invalid.Add("terminal_fee", "Ingresá el abono mensual en pesos.")
		}
		out.terminalFee = fee
	}
	parsed, rateErrors := rateform.Parse("rates.", f.Rates)
	for _, e := range rateErrors {
		for _, message := range e.Messages {
			invalid.Add(e.Field, message)
		}
	}
	out.rates = parsed
	if len(invalid) > 0 {
		return decoded{}, web.InvalidErrors(invalid)
	}
	return out, nil
}

type presetRow struct {
	ID               int64           `json:"id"`
	Competitor       string          `json:"competitor"`
	TerminalFeeLabel string          `json:"terminal_fee_label"`
	Source           string          `json:"source"`
	DatedOnLabel     string          `json:"dated_on_label"`
	Active           bool            `json:"active"`
	Stale            bool            `json:"stale"`
	StaleWarning     *string         `json:"stale_warning"`
	Rates            []rateform.View `json:"rates"`
}

// Index lists the workspace's presets for every member, with a
// warning on any whose source is more than 90 days old.
func Index(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	found, err := access.Scoped[models.Preset](a).With("rates").
		OrderByDesc("active").OrderBy("competitor").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	today := date.Today(r)
	rows := make([]presetRow, 0, len(found))
	for _, preset := range found {
		warning := staleWarning(preset, today)
		row := presetRow{
			ID: preset.ID, Competitor: preset.Competitor,
			TerminalFeeLabel: money.Format(preset.TerminalFeeCents),
			Source:           preset.Source, DatedOnLabel: preset.DatedOn.Format("02/01/2006"),
			Active: preset.Active, Stale: preset.StaleOn(today), Rates: rateform.Views(preset.Rates),
		}
		if warning != "" {
			row.StaleWarning = &warning
		}
		rows = append(rows, row)
	}
	return a.Render(r, "Presets", inertia.Props{"presets": rows})
}

// Create shows the new-preset form, suggesting competitor names only.
func Create(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	return a.Render(r, "PresetForm", inertia.Props{
		"preset": nil, "rates": []rateform.Draft{},
		"competitor_suggestions": competitorSuggestions, "stale_warning": nil,
	})
}

type presetEdit struct {
	ID          int64  `json:"id"`
	Competitor  string `json:"competitor"`
	TerminalFee string `json:"terminal_fee"`
	Source      string `json:"source"`
	DatedOn     string `json:"dated_on"`
}

// Edit shows the form with a preset's stored rates.
func Edit(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	preset, err := access.Scoped[models.Preset](a).With("rates").FromRoute(r, "preset")
	if err != nil {
		return web.Fail(err)
	}
	warning := staleWarning(preset, date.Today(r))
	return a.Render(r, "PresetForm", inertia.Props{
		"preset": presetEdit{
			ID: preset.ID, Competitor: preset.Competitor,
			TerminalFee: editablePesos(preset.TerminalFeeCents),
			Source:      preset.Source, DatedOn: preset.DatedOn.String(),
		},
		"rates":                  rateform.Drafts(preset.Rates),
		"competitor_suggestions": competitorSuggestions,
		"stale_warning":          optional(warning),
	})
}

// Store saves a new active preset and its rates.
func Store(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	in, failed := decode(r)
	if failed != nil {
		return failed
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		preset := models.Preset{
			WorkspaceID: a.Workspace.ID, Competitor: in.competitor,
			TerminalFeeCents: in.terminalFee, Source: in.source,
			DatedOn: in.datedOn, Active: true,
		}
		if err := model.Create(r, &preset); err != nil {
			return err
		}
		return createRates(r, rateform.Build(in.rates, a.Workspace.ID, nil, &preset.ID))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.presets.index", "workspace", a.Workspace.ID).
		With("status", "Guardamos el preset.")
}

// Update replaces a preset's competitor, source, date, fee and rates.
func Update(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	in, failed := decode(r)
	if failed != nil {
		return failed
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		preset, err := access.Scoped[models.Preset](a).FromRoute(r, "preset")
		if err != nil {
			return err
		}
		if err := model.Update(r, &preset, db.Values{
			"competitor": in.competitor, "terminal_fee_cents": in.terminalFee,
			"source": in.source, "dated_on": in.datedOn,
		}); err != nil {
			return err
		}
		_, err = model.Query[models.Rate]().
			WhereEq("workspace_id", a.Workspace.ID).WhereEq("preset_id", preset.ID).Delete(r)
		if err != nil {
			return err
		}
		return createRates(r, rateform.Build(in.rates, a.Workspace.ID, nil, &preset.ID))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.presets.index", "workspace", a.Workspace.ID).
		With("status", "Guardamos los cambios del preset.")
}

// Duplicate copies a preset and its rates into a new active preset.
func Duplicate(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	var created models.Preset
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		source, err := access.Scoped[models.Preset](a).With("rates").FromRoute(r, "preset")
		if err != nil {
			return err
		}
		created = models.Preset{
			WorkspaceID: a.Workspace.ID, Competitor: copyName(source.Competitor),
			TerminalFeeCents: source.TerminalFeeCents, Source: source.Source,
			DatedOn: source.DatedOn, Active: true,
		}
		if err := model.Create(r, &created); err != nil {
			return err
		}
		return createRates(r, rateform.Clone(source.Rates, a.Workspace.ID, nil, &created.ID))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.presets.edit", "workspace", a.Workspace.ID, "preset", created.ID).
		With("status", "Duplicamos el preset.")
}

// Archive takes a preset out of new proposals.
func Archive(r *web.Request) *web.Response {
	return setActive(r, false, "Archivamos el preset. Las propuestas que lo usaron no cambian.")
}

// Restore makes an archived preset available again.
func Restore(r *web.Request) *web.Response {
	return setActive(r, true, "Reactivamos el preset.")
}

func setActive(r *web.Request, active bool, status string) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		preset, err := access.Scoped[models.Preset](a).FromRoute(r, "preset")
		if err != nil {
			return err
		}
		return model.Update(r, &preset, db.Values{"active": active})
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.presets.index", "workspace", a.Workspace.ID).With("status", status)
}

func staleWarning(preset models.Preset, today date.Date) string {
	if !preset.StaleOn(today) {
		return ""
	}
	age := -today.DaysUntil(preset.DatedOn)
	return fmt.Sprintf("La fuente tiene %d días (más de %d). Revisala antes de usarla.",
		age, models.PresetStaleDays)
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func createRates(r *web.Request, rows []models.Rate) error {
	for i := range rows {
		if err := model.Create(r, &rows[i]); err != nil {
			return err
		}
	}
	return nil
}

func editablePesos(cents int64) string {
	if cents == 0 {
		return ""
	}
	pesos := cents / 100
	frac := cents % 100
	if frac == 0 {
		return fmt.Sprintf("%d", pesos)
	}
	return fmt.Sprintf("%d,%02d", pesos, frac)
}

func copyName(name string) string {
	const suffix = " (copia)"
	max := 80 - len([]rune(suffix))
	runes := []rune(name)
	if len(runes) > max {
		name = string(runes[:max])
	}
	return name + suffix
}
