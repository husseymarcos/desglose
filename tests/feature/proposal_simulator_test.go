package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/internal/rates"
	"app/models"
	"app/proposals"
	"app/tests"
)

func TestPublicSimulatorCalculatesOnTheServerAndKeepsTheSnapshot(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token
	snapshotBefore := *shared.SnapshotJSON

	guest := client.NewBrowser()
	guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("simulator.volume_input", "10000000").
		AssertProp("simulator.volume_label", "$ 10.000.000").
		AssertProp("simulator.deduced", false).
		AssertPropCount("simulator.lines", 1).
		AssertProp("simulator.lines.0.label", "Crédito en un pago").
		AssertProp("simulator.lines.0.mix_bps", int64(10000)).
		AssertProp("simulator.lines.0.mix_label", "100%")

	guest.PostJSON("/p/"+token+"/simulate", map[string]any{
		"volume": "20000000", "mix": []int64{10000},
	}).AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("deduced", false).
		AssertJSONPath("view.headline", "Ahorrás $ 242.000 por mes").
		AssertJSONPath("view.monthly_label", "+$ 242.000").
		AssertJSONPath("view.totals.total_current", "$ 1.255.980").
		AssertJSONPath("view.totals.total_proposed", "$ 1.013.980")
	after := findProposal(t, client.Context(), shared.ID)
	if after.SnapshotJSON == nil || *after.SnapshotJSON != snapshotBefore {
		t.Error("simulating changed the snapshot")
	}
	events := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID)
	if len(events) != 1 || events[0].Type != models.EventSimulated {
		t.Fatalf("activity after simulate = %+v, want one simulated event", events)
	}

	// Members testing their own link are not merchant activity.
	client.ActingAs(&w.tm.agent).PostJSON("/p/"+token+"/simulate", map[string]any{
		"volume": "20000000", "mix": []int64{10000},
	}).AssertOK().AssertJSONPath("ok", true)
	if again := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(again) != 1 {
		t.Errorf("a member's simulation recorded activity: %+v", again)
	}

	// Limits and mix validation answer 422 without touching the snapshot.
	for _, bad := range []struct {
		body  map[string]any
		field string
		err   string
	}{
		{map[string]any{"volume": "", "mix": []int64{10000}}, "volume", "Ingresá un volumen mensual mayor que cero."},
		{map[string]any{"volume": "-100", "mix": []int64{10000}}, "volume", "Ingresá un volumen mensual mayor que cero."},
		{map[string]any{"volume": "10000000000,01", "mix": []int64{10000}}, "volume", "El volumen no puede superar $ 10.000 millones."},
		{map[string]any{"volume": "1000000", "mix": []int64{9000}}, "mix", "El mix tiene que sumar 100%."},
		{map[string]any{"volume": "1000000", "mix": []int64{9000, 1000}}, "mix", "El mix tiene que sumar 100%."},
	} {
		guest.PostJSON("/p/"+token+"/simulate", bad.body).AssertUnprocessable().
			AssertJSONPath("ok", false).
			AssertJSONPath("field", bad.field).
			AssertJSONPath("error", bad.err)
	}
	guest.PostJSON("/p/"+strings.Repeat("0", 64)+"/simulate", map[string]any{"volume": "1000000", "mix": []int64{10000}}).
		AssertNotFound()
	if after := findProposal(t, client.Context(), shared.ID); *after.SnapshotJSON != snapshotBefore {
		t.Error("failed simulations changed the snapshot")
	}
}

func TestSimulatorMovesVolumeAndMixAcrossMethods(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	plan := client.Create(factories.Plan, func(p *models.Plan) { p.WorkspaceID = tm.workspace.ID })
	addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.Debit, 100, 0, 10, rates.CalendarDays)
	addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.Credit, 419, 0, 10, rates.CalendarDays)
	addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.QR, 200, 0, 10, rates.CalendarDays)
	w := propWorld{tm: tm, plan: plan}

	form := specDraftForm("Almacén Sur", plan.ID)
	form.Set("mix_debit", "60")
	form.Set("mix_credit", "40")
	form.Set("mix_qr", "0")
	form.Set("fee_debit", "1,00")
	form.Set("fee_credit", "5,19")
	form.Set("fee_qr", "2,00")
	client.ActingAs(&tm.agent).Post(tm.path+"/proposals", form).
		AssertRedirectContains(fmt.Sprintf("%s/proposals/", tm.path))
	draft, err := model.Query[models.Proposal]().WhereEq("workspace_id", tm.workspace.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	shared := shareAs(t, client, w, draft)
	token := *shared.Token

	guest := client.NewBrowser()
	guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertPropCount("simulator.lines", 2).
		AssertProp("simulator.lines.0.label", "Débito").
		AssertProp("simulator.lines.0.mix_bps", int64(6000)).
		AssertProp("simulator.lines.0.mix_label", "60%").
		AssertProp("simulator.lines.1.label", "Crédito en un pago").
		AssertProp("simulator.lines.1.mix_bps", int64(4000))

	guest.PostJSON("/p/"+token+"/simulate", map[string]any{
		"volume": "10000000", "mix": []int64{5000, 5000},
	}).AssertOK().AssertJSONPath("ok", true).
		AssertJSONPath("view.lines.0.volume_label", "$ 5.000.000").
		AssertJSONPath("view.lines.1.volume_label", "$ 5.000.000").
		AssertJSONPath("view.lines.0.method_label", "Débito").
		AssertJSONPath("view.lines.1.method_label", "Crédito en un pago")

	guest.PostJSON("/p/"+token+"/simulate", map[string]any{
		"volume": "10000000", "mix": []int64{0, 10000},
	}).AssertOK().AssertJSONPath("ok", true).
		AssertJSONPath("view.lines.0.method_label", "Crédito en un pago").
		AssertJSONPath("view.lines.0.volume_label", "$ 10.000.000")
}

func TestSimulatorOnARealSituationUsesTheDeducedRate(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", realDraftForm("Almacén Sur", w.plan.ID)).
		AssertRedirectContains(w.tm.path + "/proposals/")
	draft, err := model.Query[models.Proposal]().WhereEq("workspace_id", w.tm.workspace.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	shared := shareAs(t, client, w, draft)
	token := *shared.Token
	snapshotBefore := *shared.SnapshotJSON

	guest := client.NewBrowser()
	guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("simulator.deduced", true).
		AssertProp("simulator.deduced_notice", proposals.DeducedSimulationNotice)

	guest.PostJSON("/p/"+token+"/simulate", map[string]any{
		"volume": "20000000", "mix": []int64{10000},
	}).AssertOK().
		AssertJSONPath("ok", true).
		AssertJSONPath("deduced", true).
		AssertJSONPath("deduced_notice", proposals.DeducedSimulationNotice).
		AssertJSONPath("view.headline", "Ahorrás $ 242.000 por mes").
		AssertJSONPath("view.lines.0.current_rate_label", "5,19% de arancel · 10 días corridos").
		AssertJSONPath("view.totals.total_current", "$ 1.255.980").
		AssertJSONPath("view.totals.total_proposed", "$ 1.013.980")

	if after := findProposal(t, client.Context(), shared.ID); *after.SnapshotJSON != snapshotBefore {
		t.Error("simulating a real proposal changed the snapshot")
	}
}

func TestSimulatorThrottlesPerProposalToken(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	a := createSharedFor(t, client, w.tm.agent, w, "Almacén Uno")
	b := createSharedFor(t, client, w.tm.agent, w, "Almacén Dos")
	guest := client.NewBrowser()
	guest.Get("/p/" + *a.Token).AssertOK()
	guest.Get("/p/" + *b.Token).AssertOK()

	// Invalid bodies still consume the token's budget, keeping the
	// test fast without writing activity rows.
	bad := map[string]any{"volume": "", "mix": []int64{10000}}
	for i := 0; i < 60; i++ {
		guest.PostJSON("/p/"+*a.Token+"/simulate", bad).AssertUnprocessable()
	}
	guest.PostJSON("/p/"+*a.Token+"/simulate", map[string]any{
		"volume": "10000000", "mix": []int64{10000},
	}).AssertStatus(429)

	// Another proposal token has its own budget.
	guest.PostJSON("/p/"+*b.Token+"/simulate", map[string]any{
		"volume": "10000000", "mix": []int64{10000},
	}).AssertOK().AssertJSONPath("ok", true)
}
