// Package plans is the admin's side of a workspace's own plans: listing
// them for every member, and creating, editing, duplicating and
// archiving them for admins. Archiving only takes a plan out of new
// proposals; proposals that already used it keep their copy.
package plans

import (
	"fmt"
	"strings"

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

type form struct {
	Name        string           `json:"name"`
	TerminalFee string           `json:"terminal_fee"`
	Rates       []rateform.Input `json:"rates"`
}

func (f *form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.TerminalFee, rule.Max(20)),
		rule.Field(&f.Rates, rule.Required.Message("Agregá al menos una tasa."), rule.Max(100)),
	)
}

type decoded struct {
	name        string
	terminalFee int64
	rates       []rateform.Parsed
}

func decode(r *web.Request) (decoded, *web.Response) {
	f, err := r.Validate[form]()
	if err != nil {
		return decoded{}, web.Fail(err)
	}
	out := decoded{name: strings.TrimSpace(f.Name)}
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

type planRow struct {
	ID               int64           `json:"id"`
	Name             string          `json:"name"`
	TerminalFeeLabel string          `json:"terminal_fee_label"`
	Active           bool            `json:"active"`
	Rates            []rateform.View `json:"rates"`
}

// Index lists the workspace's plans for every member. Agents see the
// plans and their rates to pick one; only admins get the edit actions.
func Index(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	found, err := access.Scoped[models.Plan](a).With("rates").
		OrderByDesc("active").OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]planRow, 0, len(found))
	for _, plan := range found {
		rows = append(rows, planRow{
			ID: plan.ID, Name: plan.Name, TerminalFeeLabel: money.Format(plan.TerminalFeeCents),
			Active: plan.Active, Rates: rateform.Views(plan.Rates),
		})
	}
	return a.Render(r, "Plans", inertia.Props{"plans": rows})
}

// Create shows the new-plan form.
func Create(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	return a.Render(r, "PlanForm", inertia.Props{"plan": nil, "rates": []rateform.Draft{}})
}

type planEdit struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	TerminalFee string `json:"terminal_fee"`
}

// Edit shows the form with a plan's stored rates.
func Edit(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	plan, err := access.Scoped[models.Plan](a).With("rates").FromRoute(r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	return a.Render(r, "PlanForm", inertia.Props{
		"plan":  planEdit{ID: plan.ID, Name: plan.Name, TerminalFee: editablePesos(plan.TerminalFeeCents)},
		"rates": rateform.Drafts(plan.Rates),
	})
}

// Store saves a new active plan and its rates.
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
		plan := models.Plan{
			WorkspaceID: a.Workspace.ID, Name: in.name,
			TerminalFeeCents: in.terminalFee, Active: true,
		}
		if err := model.Create(r, &plan); err != nil {
			return err
		}
		return createRates(r, rateform.Build(in.rates, a.Workspace.ID, &plan.ID, nil))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.plans.index", "workspace", a.Workspace.ID).
		With("status", "Guardamos el plan.")
}

// Update replaces a plan's name, terminal fee and rates.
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
		plan, err := access.Scoped[models.Plan](a).FromRoute(r, "plan")
		if err != nil {
			return err
		}
		if err := model.Update(r, &plan, db.Values{
			"name": in.name, "terminal_fee_cents": in.terminalFee,
		}); err != nil {
			return err
		}
		_, err = model.Query[models.Rate]().
			WhereEq("workspace_id", a.Workspace.ID).WhereEq("plan_id", plan.ID).Delete(r)
		if err != nil {
			return err
		}
		return createRates(r, rateform.Build(in.rates, a.Workspace.ID, &plan.ID, nil))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.plans.index", "workspace", a.Workspace.ID).
		With("status", "Guardamos los cambios del plan.")
}

// Duplicate copies a plan and its rates into a new active plan.
func Duplicate(r *web.Request) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	var created models.Plan
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		source, err := access.Scoped[models.Plan](a).With("rates").FromRoute(r, "plan")
		if err != nil {
			return err
		}
		created = models.Plan{
			WorkspaceID: a.Workspace.ID, Name: copyName(source.Name),
			TerminalFeeCents: source.TerminalFeeCents, Active: true,
		}
		if err := model.Create(r, &created); err != nil {
			return err
		}
		return createRates(r, rateform.Clone(source.Rates, a.Workspace.ID, &created.ID, nil))
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.plans.edit", "workspace", a.Workspace.ID, "plan", created.ID).
		With("status", "Duplicamos el plan.")
}

// Archive takes a plan out of new proposals. Proposals that already
// used it keep their stored input and snapshot.
func Archive(r *web.Request) *web.Response {
	return setActive(r, false, "Archivamos el plan. Las propuestas que lo usaron no cambian.")
}

// Restore makes an archived plan available again for new proposals.
func Restore(r *web.Request) *web.Response {
	return setActive(r, true, "Reactivamos el plan.")
}

func setActive(r *web.Request, active bool, status string) *web.Response {
	a, err := access.ResolveAdmin(r)
	if err != nil {
		return web.Fail(err)
	}
	err = a.WriteAsAdmin(r, func(r *web.Request) error {
		plan, err := access.Scoped[models.Plan](a).FromRoute(r, "plan")
		if err != nil {
			return err
		}
		return model.Update(r, &plan, db.Values{"active": active})
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.plans.index", "workspace", a.Workspace.ID).With("status", status)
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
