package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/internal/rates"
	"app/models"
	"app/tests"
)

func addRateForm(form url.Values, index int, method string, installments, days int, unit, fee, financing string) {
	prefix := fmt.Sprintf("rates[%d]", index)
	form.Set(prefix+"[method]", method)
	form.Set(prefix+"[installments]", strconv.Itoa(installments))
	form.Set(prefix+"[settlement_days]", strconv.Itoa(days))
	form.Set(prefix+"[settlement_unit]", unit)
	form.Set(prefix+"[fee]", fee)
	form.Set(prefix+"[financing]", financing)
}

func planForm(name, fee string, rates ...func(url.Values)) url.Values {
	form := url.Values{"name": {name}, "terminal_fee": {fee}}
	for _, rate := range rates {
		rate(form)
	}
	return form
}

func creditRate(fee string) func(url.Values) {
	return func(form url.Values) {
		addRateForm(form, 0, "credit", 1, 10, "calendar", fee, "")
	}
}

func TestAdminsCreateAndEditPlans(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	admin := client.ActingAs(&tm.admin)

	form := planForm(" Plan Norte ", "12.000", func(form url.Values) {
		addRateForm(form, 0, "credit", 1, 10, "calendar", "4,19", "")
	}, func(form url.Values) {
		addRateForm(form, 1, "debit", 1, 1, "business", "1,5", "0,5")
	})
	admin.Post(tm.path+"/plans", form).AssertRedirect(tm.path + "/plans")

	plan, err := model.Query[models.Plan]().WhereEq("workspace_id", tm.workspace.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if plan.Name != "Plan Norte" || plan.TerminalFeeCents != 1_200_000 || !plan.Active {
		t.Errorf("plan = %+v", plan)
	}
	rows, err := model.Query[models.Rate]().WhereEq("plan_id", plan.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rates = %d, want 2", len(rows))
	}
	if rows[0].Method != rates.Credit || rows[0].Installments != 1 || rows[0].SettlementDays != 10 ||
		rows[0].SettlementUnit != rates.CalendarDays || rows[0].FeeBps != 419 || rows[0].FinancingBps != 0 {
		t.Errorf("credit rate = %+v", rows[0])
	}
	if rows[1].Method != rates.Debit || rows[1].SettlementDays != 1 || rows[1].SettlementUnit != rates.BusinessDays ||
		rows[1].FeeBps != 150 || rows[1].FinancingBps != 50 || *rows[1].PlanID != plan.ID || rows[1].PresetID != nil {
		t.Errorf("debit rate = %+v", rows[1])
	}

	// Agents see the plans and their rates, without edit actions.
	client.ActingAs(&tm.agent).Get(tm.path+"/plans").AssertOK().AssertInertia("Plans").
		AssertPropCount("plans", 1).
		AssertProp("plans.0.name", "Plan Norte").
		AssertProp("plans.0.terminal_fee_label", "$ 12.000").
		AssertProp("plans.0.rates.0.method_label", "Débito").
		AssertProp("plans.0.rates.0.fee_label", "1,50%").
		AssertProp("plans.0.rates.1.fee_label", "4,19%")

	editPath := fmt.Sprintf("%s/plans/%d/edit", tm.path, plan.ID)
	admin.Get(editPath).AssertOK().AssertInertia("PlanForm").
		AssertProp("plan.name", "Plan Norte").
		AssertProp("plan.terminal_fee", "12000").
		AssertProp("rates.0.fee", "1,50").
		AssertProp("rates.1.fee", "4,19")

	update := planForm("Plan Norte II", "", func(form url.Values) {
		addRateForm(form, 0, "qr", 3, 2, "business", "2,00", "1,25")
	})
	admin.Post(fmt.Sprintf("%s/plans/%d", tm.path, plan.ID), update).AssertRedirect(tm.path + "/plans")
	updated, err := model.Find[models.Plan](client.Context(), plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Plan Norte II" || updated.TerminalFeeCents != 0 || !updated.Active {
		t.Errorf("updated plan = %+v", updated)
	}
	rows, err = model.Query[models.Rate]().WhereEq("plan_id", plan.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Method != rates.QR || rows[0].Installments != 3 ||
		rows[0].SettlementDays != 2 || rows[0].SettlementUnit != rates.BusinessDays ||
		rows[0].FeeBps != 200 || rows[0].FinancingBps != 125 {
		t.Errorf("updated rates = %+v", rows)
	}

	// Duplicating copies the plan and its rates into a new active plan.
	admin.Post(fmt.Sprintf("%s/plans/%d/duplicate", tm.path, plan.ID), nil).
		AssertRedirectContains(tm.path + "/plans/")
	copies, err := model.Query[models.Plan]().WhereEq("workspace_id", tm.workspace.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(copies) != 2 || copies[1].Name != "Plan Norte II (copia)" || !copies[1].Active {
		t.Fatalf("copies = %+v", copies)
	}
	copiedRates, err := model.Query[models.Rate]().WhereEq("plan_id", copies[1].ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(copiedRates) != 1 || copiedRates[0].FeeBps != 200 || *copiedRates[0].PlanID != copies[1].ID {
		t.Errorf("copied rates = %+v", copiedRates)
	}

	// Archiving hides it from new proposals but keeps the row and rates.
	admin.Post(fmt.Sprintf("%s/plans/%d/archive", tm.path, plan.ID), nil).AssertRedirect(tm.path + "/plans")
	archived, err := model.Find[models.Plan](client.Context(), plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.Active {
		t.Error("plan was not archived")
	}
	client.ActingAs(&tm.agent).Get(tm.path+"/plans").AssertOK().AssertInertia("Plans").
		AssertProp("plans.1.active", false)
	admin.Post(fmt.Sprintf("%s/plans/%d/restore", tm.path, plan.ID), nil).AssertRedirect(tm.path + "/plans")
	if restored, _ := model.Find[models.Plan](client.Context(), plan.ID); !restored.Active {
		t.Error("plan was not restored")
	}
}

func TestPlanValidationAndRateRules(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	admin := client.ActingAs(&tm.admin)
	path := tm.path + "/plans"

	// A rate without settlement is not stored.
	noUnit := planForm("Sin unidad", "0", func(form url.Values) {
		addRateForm(form, 0, "credit", 1, 10, "", "4,19", "")
	})
	admin.Post(path, noUnit).AssertInvalid("rates.0.settlement_unit")

	noDays := url.Values{"name": {"Sin plazo"}, "terminal_fee": {"0"}}
	noDays.Set("rates[0][method]", "credit")
	noDays.Set("rates[0][installments]", "1")
	noDays.Set("rates[0][settlement_unit]", "calendar")
	noDays.Set("rates[0][fee]", "4,19")
	admin.Post(path, noDays).AssertInvalid("rates.0.settlement_days")

	// Same method, installments and settlement twice is refused even
	// when the percentages differ.
	dupes := planForm("Duplicado", "0", func(form url.Values) {
		addRateForm(form, 0, "credit", 1, 10, "calendar", "4,19", "")
		addRateForm(form, 1, "credit", 1, 10, "calendar", "5,19", "")
	})
	admin.Post(path, dupes).AssertInvalidMessage("rates.1.method", "Ya hay una tasa")

	// Different settlement for the same method and installments is fine.
	distinct := planForm("Distinto plazo", "0", func(form url.Values) {
		addRateForm(form, 0, "credit", 1, 10, "calendar", "4,19", "")
		addRateForm(form, 1, "credit", 1, 2, "business", "3,00", "")
	})
	admin.Post(path, distinct).AssertRedirect(path)
	if count, _ := model.Query[models.Plan]().WhereEq("workspace_id", tm.workspace.ID).Count(client.Context()); count != 1 {
		t.Errorf("plans = %d, want only the valid one", count)
	}

	for _, bad := range []struct{ field, errorKey, value string }{
		{"rates[0][fee]", "rates.0.fee", "4,999"},
		{"rates[0][financing]", "rates.0.financing", "101"},
	} {
		form := planForm("Porcentaje malo", "0", func(form url.Values) {
			addRateForm(form, 0, "credit", 1, 10, "calendar", "4,19", "")
		})
		form.Set(bad.field, bad.value)
		admin.Post(path, form).AssertInvalid(bad.errorKey)
	}

	// Business days cannot go past 365 calendar days.
	tooLong := planForm("Plazo largo", "0", func(form url.Values) {
		addRateForm(form, 0, "debit", 1, 300, "business", "1,00", "")
	})
	admin.Post(path, tooLong).AssertInvalid("rates.0.settlement_days")

	noRates := url.Values{"name": {"Vacío"}, "terminal_fee": {"0"}}
	admin.Post(path, noRates).AssertInvalid("rates")

	admin.Post(path, planForm("", "0", creditRate("4,19"))).AssertInvalid("name")
	badFee := planForm("Abono malo", "12,34,5", creditRate("4,19"))
	admin.Post(path, badFee).AssertInvalid("terminal_fee")

	if count, _ := model.Query[models.Plan]().WhereEq("workspace_id", tm.workspace.ID).Count(client.Context()); count != 1 {
		t.Errorf("invalid forms were saved: %d plans", count)
	}
}

func TestArchivingAPlanDoesNotChangeSharedProposals(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	before := *shared.SnapshotJSON

	client.ActingAs(&w.tm.admin).Post(fmt.Sprintf("%s/plans/%d/archive", w.tm.path, w.plan.ID), nil).
		AssertRedirect(w.tm.path + "/plans")

	archived, err := model.Find[models.Plan](client.Context(), w.plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.Active {
		t.Error("plan was not archived")
	}
	guest := client.NewBrowser()
	guest.Get("/p/"+*shared.Token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("proposal.headline", "Ahorrás $ 121.000 por mes")
	after := findProposal(t, client.Context(), shared.ID)
	if after.SnapshotJSON == nil || *after.SnapshotJSON != before {
		t.Error("the snapshot changed after archiving the plan")
	}

	// New drafts cannot start from the archived plan.
	client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", specDraftForm("Nuevo", w.plan.ID)).
		AssertInvalidMessage("plan_id", "plan activo")
}

func TestPlansAndPresetsPermissions(t *testing.T) {
	client := tests.New(t)
	tm, other := newTeam(client), newTeam(client)
	plan := client.Create(factories.Plan, func(p *models.Plan) { p.WorkspaceID = tm.workspace.ID })
	preset := client.Create(factories.Preset, func(p *models.Preset) { p.WorkspaceID = tm.workspace.ID })
	planEdit := fmt.Sprintf("%s/plans/%d/edit", tm.path, plan.ID)
	presetEdit := fmt.Sprintf("%s/presets/%d/edit", tm.path, preset.ID)
	rate := creditRate("4,19")

	agent := client.ActingAs(&tm.agent)
	agent.Get(tm.path + "/plans").AssertOK()
	agent.Get(tm.path + "/presets").AssertOK()
	for _, path := range []string{tm.path + "/plans/new", planEdit, tm.path + "/presets/new", presetEdit} {
		agent.Get(path).AssertForbidden()
	}
	for _, path := range []string{tm.path + "/plans", tm.path + "/presets"} {
		agent.Post(path, planForm("Malo", "0", rate)).AssertForbidden()
	}
	for _, path := range []string{
		fmt.Sprintf("%s/plans/%d", tm.path, plan.ID),
		fmt.Sprintf("%s/plans/%d/duplicate", tm.path, plan.ID),
		fmt.Sprintf("%s/plans/%d/archive", tm.path, plan.ID),
		fmt.Sprintf("%s/presets/%d", tm.path, preset.ID),
		fmt.Sprintf("%s/presets/%d/duplicate", tm.path, preset.ID),
		fmt.Sprintf("%s/presets/%d/archive", tm.path, preset.ID),
	} {
		agent.Post(path, planForm("Malo", "0", rate)).AssertForbidden()
	}

	// Outsiders do not even learn whether the plan exists.
	outsider := client.ActingAs(&other.admin)
	outsider.Get(planEdit).AssertNotFound()
	outsider.Get(presetEdit).AssertNotFound()
	outsider.Get(other.path+"/plans").AssertOK().AssertInertia("Plans").AssertPropCount("plans", 0)
	outsider.Post(fmt.Sprintf("%s/plans/%d/duplicate", other.path, plan.ID), nil).AssertNotFound()

	client.NewBrowser().Get(tm.path + "/plans").AssertRedirect("/login")
	client.NewBrowser().Get(tm.path + "/presets").AssertRedirect("/login")
}
