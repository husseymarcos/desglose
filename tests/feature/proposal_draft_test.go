package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/internal/rates"
	"app/models"
	"app/tests"
)

func realDraftForm(merchant string, planID int64) url.Values {
	return url.Values{
		"merchant_name": {merchant}, "tax_status": {"monotributista"},
		"plan_id": {strconv.FormatInt(planID, 10)}, "situation": {"real"},
		"statement_month": {"noviembre de 2026"}, "statement_vat": {"with"},
		"current_terminal_fee":    {"0"},
		"statement_volume_credit": {"10000000"},
		"statement_charge_credit": {"627.990"},
		"days_debit":              {"10"}, "unit_debit": {"calendar"},
		"days_credit": {"10"}, "unit_credit": {"calendar"},
		"days_qr": {"10"}, "unit_qr": {"calendar"},
	}
}

func TestRealSituationDraftUsesTheCopiedChargeAsIs(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	agent := client.ActingAs(&w.tm.agent)

	agent.Post(w.tm.path+"/proposals", realDraftForm("Almacén Sur", w.plan.ID)).
		AssertRedirectContains(w.tm.path + "/proposals/")
	proposal, err := model.Query[models.Proposal]().WhereEq("workspace_id", w.tm.workspace.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if proposal.Situation != models.Real || proposal.StatementMonth == nil || *proposal.StatementMonth != "noviembre de 2026" {
		t.Errorf("proposal = %+v", proposal)
	}
	input, err := proposal.DecodeInput()
	if err != nil {
		t.Fatal(err)
	}
	if len(input.Lines) != 1 || input.Lines[0].Charge == nil {
		t.Fatalf("input lines = %+v, want one copied charge", input.Lines)
	}
	charge := *input.Lines[0].Charge
	if input.Lines[0].Volume != 1_000_000_000 || charge.Amount != 62_799_000 || !charge.IncludesVAT ||
		charge.Settlement.Days != 10 || charge.Settlement.Unit != rates.CalendarDays {
		t.Errorf("charge = %+v volume=%d", charge, input.Lines[0].Volume)
	}

	detail := agent.Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, proposal.ID)).AssertOK().
		AssertInertia("ProposalDetail").
		AssertProp("view.situation_label", "Calculado sobre tu liquidación de noviembre de 2026").
		AssertProp("view.situation_detail", "Copiamos la comisión de tu liquidación, con IVA incluido.").
		AssertProp("view.headline", "Ahorrás $ 121.000 por mes").
		AssertProp("view.monthly_label", "+$ 121.000").
		AssertProp("view.lines.0.current_label", "$ 627.990").
		AssertProp("view.lines.0.current_rate_label",
			"Tasa deducida de tu liquidación: 5,19% de arancel · 10 días corridos")
	if !strings.Contains(detail.Body, "Tasa deducida de tu liquidación") {
		t.Error("the deduced rate is not shown")
	}
}

func TestRealSituationWithoutVATIsClarified(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	form := realDraftForm("Almacén Sur", w.plan.ID)
	form.Set("statement_vat", "without")
	form.Set("statement_charge_credit", "519.000")
	client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", form).
		AssertRedirectContains(w.tm.path + "/proposals/")

	p, err := model.Query[models.Proposal]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	input, _ := p.DecodeInput()
	if input.Lines[0].Charge == nil || input.Lines[0].Charge.IncludesVAT {
		t.Fatalf("charge = %+v, want without VAT", input.Lines[0].Charge)
	}
	client.ActingAs(&w.tm.agent).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, p.ID)).
		AssertProp("view.situation_detail", "Copiamos la comisión de tu liquidación, sin IVA.")
}

func TestEstimatedSituationCanStartFromAPresetAndCorrectItsRates(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	admin := client.ActingAs(&w.tm.admin)
	today := date.Today(client.Context()).String()
	presetForm := presetFormForm("Mercado Pago", "Lista de septiembre de 2026", today, "0", func(form url.Values) {
		addRateForm(form, 0, "credit", 1, 10, "calendar", "5,19", "1,00")
	}, func(form url.Values) {
		addRateForm(form, 1, "debit", 1, 1, "business", "1,00", "")
	})
	admin.Post(w.tm.path+"/presets", presetForm).AssertRedirect(w.tm.path + "/presets")
	preset, err := model.Query[models.Preset]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Selecting a preset without typing a fee fills it from the preset,
	// and the source says it is an estimate.
	form := url.Values{
		"merchant_name": {"Almacén Sur"}, "tax_status": {"monotributista"},
		"plan_id": {strconv.FormatInt(w.plan.ID, 10)}, "situation": {"estimated"},
		"preset_id":    {strconv.FormatInt(preset.ID, 10)},
		"volume_total": {"10000000"},
		"mix_debit":    {"0"}, "mix_credit": {"100"}, "mix_qr": {"0"},
		"fee_debit": {""}, "fee_credit": {""}, "fee_qr": {""},
		"financing_debit": {""}, "financing_credit": {""}, "financing_qr": {""},
		"days_debit": {""}, "days_credit": {""}, "days_qr": {""},
		"unit_debit": {""}, "unit_credit": {""}, "unit_qr": {""},
	}
	client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", form).
		AssertRedirectContains(w.tm.path + "/proposals/")
	p, err := model.Query[models.Proposal]().WhereEq("workspace_id", w.tm.workspace.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	input, _ := p.DecodeInput()
	if len(input.Current.Rates) != 1 || input.Current.Rates[0].FeeBps != 519 || input.Current.Rates[0].FinancingBps != 100 {
		t.Fatalf("current rates = %+v, want the preset's credit rate", input.Current.Rates)
	}
	if p.CurrentSource == nil || !strings.Contains(*p.CurrentSource, "Preset Mercado Pago") {
		t.Errorf("current source = %v, want the preset as source", p.CurrentSource)
	}
	client.ActingAs(&w.tm.agent).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, p.ID)).
		AssertProp("view.situation_label", "Estimado").
		AssertProp("view.lines.0.current_rate_label", "5,19% de arancel + 1% financiero · 10 días corridos")

	// Every rate of the preset can be corrected before saving.
	form.Set("merchant_name", "Almacén Corregido")
	form.Set("fee_credit", "4,00")
	form.Set("financing_credit", "0")
	form.Set("days_credit", "2")
	client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", form).
		AssertRedirectContains(w.tm.path + "/proposals/")
	corrected, err := model.Query[models.Proposal]().WhereEq("merchant_name", "Almacén Corregido").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	input, _ = corrected.DecodeInput()
	if len(input.Current.Rates) != 1 || input.Current.Rates[0].FeeBps != 400 ||
		input.Current.Rates[0].FinancingBps != 0 || input.Current.Rates[0].Settlement.Days != 2 {
		t.Errorf("corrected rates = %+v", input.Current.Rates)
	}
}

func TestDraftPreviewIsServerCalculatedAndSavesNothing(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	agent := client.ActingAs(&w.tm.agent)
	form := specDraftForm("Almacén Sur", w.plan.ID)
	payload := map[string]any{}
	for key, values := range form {
		payload[key] = values[0]
	}

	res := agent.PostJSON(w.tm.path+"/proposals/preview", payload).AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("view.headline", "Ahorrás $ 121.000 por mes").
		AssertJSONPath("view.monthly_label", "+$ 121.000").
		AssertJSONPath("view.totals.total_current", "$ 627.990").
		AssertJSONPath("view.totals.total_proposed", "$ 506.990")
	if strings.Contains(res.Body, "proposals\":") {
		t.Error("preview returned unexpected payload")
	}
	client.AssertDatabaseCount("proposals", 0)

	// A missing rate names which one.
	payload["fee_credit"] = ""
	agent.PostJSON(w.tm.path+"/proposals/preview", payload).AssertOK().
		AssertJSONPath("ok", false).
		AssertJSONPath("field", "fee_credit").
		AssertJSONPath("error", "Falta la tasa actual de crédito en un pago.")

	// Negative savings are shown, never blocked.
	payload["fee_credit"] = "3,19"
	agent.PostJSON(w.tm.path+"/proposals/preview", payload).AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("view.headline_kind", "extra").
		AssertJSONPath("view.headline", "Con el plan pagás $ 121.000 más por mes").
		AssertJSONPath("view.monthly_label", "-$ 121.000")
	client.AssertDatabaseCount("proposals", 0)

	// A real situation previews with the deduced rate too.
	real := map[string]any{}
	for key, values := range realDraftForm("Almacén Sur", w.plan.ID) {
		real[key] = values[0]
	}
	agent.PostJSON(w.tm.path+"/proposals/preview", real).AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("view.headline", "Ahorrás $ 121.000 por mes").
		AssertJSONPath("view.lines.0.current_rate_label",
			"Tasa deducida de tu liquidación: 5,19% de arancel · 10 días corridos")
}

func TestDraftIsSavedRetakenAndUpdated(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	draft := createSpecDraft(t, client, w, "Almacén Sur")
	agent := client.ActingAs(&w.tm.agent)

	editPath := fmt.Sprintf("%s/proposals/%d/edit", w.tm.path, draft.ID)
	agent.Get(editPath).AssertOK().AssertInertia("ProposalCreate").
		AssertProp("proposal_id", draft.ID).
		AssertProp("initial.merchant_name", "Almacén Sur").
		AssertProp("initial.situation", "estimated").
		AssertProp("initial.plan_id", strconv.FormatInt(w.plan.ID, 10)).
		AssertProp("initial.fee_credit", "5,19").
		AssertProp("initial.mix_credit", "100").
		AssertProp("initial.days_credit", "10")

	form := specDraftForm("Almacén Sur", w.plan.ID)
	form.Set("fee_credit", "4,19")
	form.Set("merchant_name", "Almacén Sur SRL")
	form.Set("note", "Conversamos el lunes.")
	agent.Post(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID), form).
		AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID))

	updated := findProposal(t, client.Context(), draft.ID)
	if updated.MerchantName != "Almacén Sur SRL" || updated.Note == nil || *updated.Note != "Conversamos el lunes." {
		t.Errorf("updated draft = %+v", updated)
	}
	agent.Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID)).
		AssertProp("view.headline", "Pagás lo mismo que hoy: $ 506.990 por mes").
		AssertProp("view.monthly_label", "$ 0")

	// Negative savings are kept and still save.
	form.Set("fee_credit", "3,19")
	agent.Post(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID), form).
		AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID))
	agent.Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID)).
		AssertProp("view.monthly_label", "-$ 121.000").
		AssertProp("view.headline_kind", "extra")

	// A shared proposal is not edited; it must be duplicated.
	shared := shareAs(t, client, w, updated)
	agent.Get(editPath).AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID))
	agent.Post(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID), form).AssertInvalid("proposal")
	after := findProposal(t, client.Context(), shared.ID)
	if after.SnapshotJSON == nil || *after.SnapshotJSON != *shared.SnapshotJSON {
		t.Error("editing a shared proposal changed its snapshot")
	}
}

func TestAnyOwnProposalCanBeDuplicatedAsDraftAndVisibilityHolds(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	draft := createSpecDraft(t, client, w, "Almacén Sur")
	agent := client.ActingAs(&w.tm.agent)

	agent.Post(fmt.Sprintf("%s/proposals/%d/duplicate", w.tm.path, draft.ID), nil).
		AssertRedirectContains(fmt.Sprintf("%s/proposals/", w.tm.path))
	dups, err := model.Query[models.Proposal]().WhereEq("status", "draft").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(dups) != 2 || dups[1].ID == draft.ID {
		t.Fatalf("drafts after duplicate = %+v", dups)
	}
	agent.Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, dups[1].ID)).
		AssertProp("proposal.merchant_name", "Almacén Sur").
		AssertProp("view.monthly_label", "+$ 121.000")

	// Another agent sees neither the draft nor its edit form.
	other := client.Create(factories.User)
	join(client, w.tm.workspace, other, models.RoleAgent)
	stranger := client.ActingAs(&other)
	stranger.Get(fmt.Sprintf("%s/proposals/%d/edit", w.tm.path, draft.ID)).AssertNotFound()
	stranger.Post(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID), specDraftForm("Ajeno", w.plan.ID)).AssertNotFound()
	stranger.Get(w.tm.path).AssertOK().AssertPropCount("proposals", 0)

	// The admin sees and can edit every draft of the workspace.
	admin := client.ActingAs(&w.tm.admin)
	admin.Get(fmt.Sprintf("%s/proposals/%d/edit", w.tm.path, draft.ID)).AssertOK()
	admin.Get(w.tm.path).AssertOK().AssertPropCount("proposals", 2)
}

func TestDraftWithAnArchivedPlanCanStillBeRetakenAndSaved(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	draft := createSpecDraft(t, client, w, "Almacén Sur")
	client.ActingAs(&w.tm.admin).Post(fmt.Sprintf("%s/plans/%d/archive", w.tm.path, w.plan.ID), nil).
		AssertRedirect(w.tm.path + "/plans")

	agent := client.ActingAs(&w.tm.agent)
	agent.Get(fmt.Sprintf("%s/proposals/%d/edit", w.tm.path, draft.ID)).AssertOK().
		AssertInertia("ProposalCreate").
		AssertProp("plans.0.id", w.plan.ID)
	form := specDraftForm("Almacén Sur", w.plan.ID)
	form.Set("note", "Sigue editable.")
	agent.Post(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID), form).
		AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID))
	if updated := findProposal(t, client.Context(), draft.ID); updated.Note == nil || *updated.Note != "Sigue editable." {
		t.Errorf("archived-plan draft was not saved: %+v", updated)
	}
}

func TestPreviewNamesTheMissingPlanRate(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	plan := client.Create(factories.Plan, func(p *models.Plan) { p.WorkspaceID = tm.workspace.ID })
	addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.Debit, 100, 0, 10, rates.CalendarDays)
	payload := map[string]any{}
	for key, values := range specDraftForm("Almacén Sur", plan.ID) {
		payload[key] = values[0]
	}
	client.ActingAs(&tm.agent).PostJSON(tm.path+"/proposals/preview", payload).AssertOK().
		AssertJSONPath("ok", false).
		AssertJSONPath("error", "Falta la tasa del plan para crédito. Pedile a un admin que la cargue en el plan.")
}
