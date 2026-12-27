package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/internal/rates"
	"app/models"
	"app/proposals"
	"app/tests"
)

const (
	agentPhone     = "5491155550142"
	workspacePhone = "5491100000000"
)

// propWorld is a workspace with a named brand, a reference rate, and
// one plan with a single credit rate.
type propWorld struct {
	tm          team
	plan        models.Plan
	creditRate  models.Rate
	agentMember models.WorkspaceMember
}

func newPropWorld(t *testing.T, client *laraveltest.Client) propWorld {
	t.Helper()
	tm := newTeam(client)
	ref := int64(3650)
	ws := tm.workspace
	if err := model.Update(client.Context(), &ws, db.Values{
		"name": "Red Sur", "whatsapp": workspacePhone, "reference_rate_bps": ref,
	}); err != nil {
		t.Fatal(err)
	}
	tm.workspace = reload(t, client.Context(), ws)

	plan := client.Create(factories.Plan, func(p *models.Plan) {
		p.WorkspaceID = tm.workspace.ID
		p.Name = "Plan Sur"
	})
	rate := addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.Credit, 419, 0, 10, rates.CalendarDays)
	return propWorld{tm: tm, plan: plan, creditRate: rate, agentMember: memberOf(t, client.Context(), tm.workspace, tm.agent)}
}

func addPlanRate(t *testing.T, ctx context.Context, workspaceID, planID int64, method rates.Method, feeBps, financingBps, days int64, unit rates.DayUnit) models.Rate {
	t.Helper()
	rate := models.Rate{
		WorkspaceID: workspaceID, PlanID: &planID, Method: method, Installments: 1,
		SettlementDays: days, SettlementUnit: unit, FeeBps: feeBps, FinancingBps: financingBps,
	}
	if err := model.Create(ctx, &rate); err != nil {
		t.Fatal(err)
	}
	return rate
}

func findProposal(t *testing.T, ctx context.Context, id int64) models.Proposal {
	t.Helper()
	p, err := model.Find[models.Proposal](ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// specDraftForm is the spec example through the gestor form:
// $ 10.000.000 in single-payment credit, from 5,19% today.
func specDraftForm(merchant string, planID int64) url.Values {
	return url.Values{
		"merchant_name": {merchant}, "tax_status": {"monotributista"},
		"plan_id": {strconv.FormatInt(planID, 10)}, "volume_total": {"10000000"},
		"current_source": {"Preset de prueba, lista de diciembre de 2026"},
		"mix_debit":      {"0"},
		"mix_credit":     {"100"},
		"mix_qr":         {"0"},
		"fee_credit":     {"5,19"},
		"days_debit":     {"10"},
		"days_credit":    {"10"},
		"days_qr":        {"10"},
		"unit_debit":     {"calendar"},
		"unit_credit":    {"calendar"},
		"unit_qr":        {"calendar"},
	}
}

func createSpecDraft(t *testing.T, client *laraveltest.Client, w propWorld, merchant string) models.Proposal {
	t.Helper()
	client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", specDraftForm(merchant, w.plan.ID)).
		AssertRedirectContains(fmt.Sprintf("%s/proposals/", w.tm.path))
	p, err := model.Query[models.Proposal]().WhereEq("workspace_id", w.tm.workspace.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func shareAs(t *testing.T, client *laraveltest.Client, w propWorld, p models.Proposal) models.Proposal {
	t.Helper()
	client.ActingAs(&w.tm.agent).Post(fmt.Sprintf("%s/proposals/%d/share", w.tm.path, p.ID), nil).
		AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, p.ID))
	return findProposal(t, client.Context(), p.ID)
}

func setMemberPhone(t *testing.T, ctx context.Context, member models.WorkspaceMember, digits string) {
	t.Helper()
	if err := model.Update(ctx, &member, db.Values{"whatsapp": &digits}); err != nil {
		t.Fatal(err)
	}
}

func TestSharingFreezesTheSnapshot(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	setMemberPhone(t, client.Context(), w.agentMember, agentPhone)

	draft := createSpecDraft(t, client, w, "Almacén Sur")
	client.ActingAs(&w.tm.agent).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID)).
		AssertOK().AssertInertia("ProposalDetail").
		AssertProp("proposal.status_label", "Borrador").
		AssertProp("view.monthly_label", "+$ 121.000")

	shared := shareAs(t, client, w, draft)
	if shared.Token == nil || len(*shared.Token) != 64 {
		t.Fatalf("token = %v, want 64 chars", shared.Token)
	}
	if shared.SnapshotJSON == nil || shared.SharedAt == nil || shared.ExpiresAt == nil {
		t.Fatalf("shared proposal incomplete: %+v", shared)
	}
	token := *shared.Token
	snapshotBefore := *shared.SnapshotJSON

	guest := client.NewBrowser()
	guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("workspace_name", "Red Sur").
		AssertProp("expired", false).
		AssertProp("proposal.headline", "Ahorrás $ 121.000 por mes").
		AssertProp("proposal.monthly_label", "+$ 121.000").
		AssertProp("proposal.annual_label", "Una proyección de $ 1.452.000 en 12 meses").
		AssertProp("proposal.days_label", "El plazo promedio de acreditación no cambia").
		AssertProp("proposal.situation_label", "Estimado").
		AssertProp("proposal.lines.0.method_label", "Crédito en un pago").
		AssertProp("proposal.lines.0.current_label", "$ 627.990").
		AssertProp("proposal.lines.0.proposed_label", "$ 506.990").
		AssertProp("proposal.totals.total_current", "$ 627.990").
		AssertProp("disclaimer", "No incluye retenciones ni percepciones.").
		AssertTitle("Propuesta para Almacén Sur").
		AssertMeta("og:title", "Propuesta para Almacén Sur").
		AssertMeta("og:description", "Almacén Sur: ahorrás $ 121.000 por mes con el plan de Red Sur.").
		AssertMeta("og:image", "http://example.com/icon-512.png").
		AssertMeta("robots", "noindex, nofollow")

	// The gestor's WhatsApp handoff carries the link and the saving.
	detail := client.ActingAs(&w.tm.agent).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID)).AssertOK()
	for _, want := range []string{"wa.me", "/p/" + token, "%24%20121.000"} {
		if !strings.Contains(detail.Body, want) {
			t.Errorf("share handoff missing %q", want)
		}
	}

	// From now on, changing the plan, the brand or the TNA cannot
	// reach the shared proposal.
	rate := w.creditRate
	if err := model.Update(client.Context(), &rate, db.Values{"fee_bps": int64(999)}); err != nil {
		t.Fatal(err)
	}
	ws := w.tm.workspace
	logo := "logos/1/cambiado.png"
	newRef := int64(9000)
	if err := model.Update(client.Context(), &ws, db.Values{
		"name": "Red Cambiada", "brand_color": "#ff0000", "logo_path": logo, "reference_rate_bps": newRef,
	}); err != nil {
		t.Fatal(err)
	}

	guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("workspace_name", "Red Sur").
		AssertProp("proposal.headline", "Ahorrás $ 121.000 por mes").
		AssertProp("proposal.lines.0.current_label", "$ 627.990").
		AssertProp("proposal.lines.0.proposed_label", "$ 506.990").
		AssertMeta("og:description", "Almacén Sur: ahorrás $ 121.000 por mes con el plan de Red Sur.")

	after := findProposal(t, client.Context(), draft.ID)
	if after.SnapshotJSON == nil || *after.SnapshotJSON != snapshotBefore {
		t.Error("the snapshot changed after plan, brand and TNA edits")
	}

	// Sharing again is a no-op: same token, same snapshot.
	again := shareAs(t, client, w, draft)
	if again.Token == nil || *again.Token != token {
		t.Error("re-sharing changed the token")
	}
	if again.SnapshotJSON == nil || *again.SnapshotJSON != snapshotBefore {
		t.Error("re-sharing changed the snapshot")
	}
}

func TestRevokedAndUnknownTokensLookTheSame(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	guest := client.NewBrowser()
	guest.Get("/p/" + token).AssertOK()

	client.ActingAs(&w.tm.agent).Post(fmt.Sprintf("%s/proposals/%d/revoke", w.tm.path, shared.ID), nil).
		AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, shared.ID))

	revoked := guest.Get("/p/" + token).AssertNotFound()
	unknown := guest.Get("/p/" + strings.Repeat("0", 64)).AssertNotFound()
	// Identical modulo the URL the caller typed themselves.
	normalize := func(body, tok string) string { return strings.ReplaceAll(body, tok, "TOKEN") }
	if normalize(revoked.Body, token) != normalize(unknown.Body, strings.Repeat("0", 64)) {
		t.Errorf("revoked and unknown tokens differ:\nrevoked: %s\nunknown: %s", revoked.Body, unknown.Body)
	}
	if strings.Contains(revoked.Body, "Almacén Sur") {
		t.Error("the 404 leaks the merchant name")
	}

	// A revoked proposal cannot be shared back to life.
	client.ActingAs(&w.tm.agent).Post(fmt.Sprintf("%s/proposals/%d/share", w.tm.path, shared.ID), nil).
		AssertInvalid("proposal")
}

func TestExpiredProposalShowsTheNotice(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	setMemberPhone(t, client.Context(), w.agentMember, agentPhone)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	client.Travel(16 * 24 * time.Hour)
	guest := client.NewBrowser()
	res := guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("expired", true).
		AssertProp("expires_at_label", proposals.FormatDateES(*shared.ExpiresAt)).
		AssertProp("proposal.headline", "Ahorrás $ 121.000 por mes")
	if !strings.Contains(res.Body, "se%20venci%C3%B3") {
		t.Error("the advance message does not ask for a new proposal")
	}

	client.ActingAs(&w.tm.agent).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, shared.ID)).
		AssertProp("proposal.status_label", "Vencida")
}

func TestZeroAndNegativeSavingsPromiseNothing(t *testing.T) {
	for _, tt := range []struct {
		name     string
		fee      string
		headline string
		monthly  string
	}{
		{"zero", "4,19", "Pagás lo mismo que hoy: $ 506.990 por mes", "$ 0"},
		{"negative", "3,19", "Con el plan pagás $ 121.000 más por mes", "-$ 121.000"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := tests.New(t)
			w := newPropWorld(t, client)
			form := specDraftForm("Almacén Sur", w.plan.ID)
			form.Set("fee_credit", tt.fee)
			client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", form)
			p, err := model.Query[models.Proposal]().Sole(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			shared := shareAs(t, client, w, p)

			res := client.NewBrowser().Get("/p/"+*shared.Token).AssertOK().AssertInertia("PublicProposal").
				AssertProp("proposal.headline", tt.headline).
				AssertProp("proposal.monthly_label", tt.monthly).
				AssertMeta("og:description", "Propuesta de Red Sur para Almacén Sur: tu costo actual comparado con el plan, en pesos.")
			if strings.Contains(res.Body, "horrá") {
				t.Errorf("a %s saving still promises savings somewhere", tt.name)
			}
		})
	}
}

func TestWaitingCostToggleRecomputesFromTheSnapshot(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	ref := int64(3650)
	ws := tm.workspace
	if err := model.Update(client.Context(), &ws, db.Values{
		"name": "Red Sur", "reference_rate_bps": ref,
	}); err != nil {
		t.Fatal(err)
	}
	plan := client.Create(factories.Plan, func(p *models.Plan) {
		p.WorkspaceID = tm.workspace.ID
		p.Name = "Plan Sur"
	})
	addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.Credit, 419, 0, 2, rates.CalendarDays)
	w := propWorld{tm: tm, plan: plan}

	form := specDraftForm("Almacén Sur", plan.ID)
	form.Set("days_credit", "15")
	client.ActingAs(&tm.agent).Post(tm.path+"/proposals", form)
	p, err := model.Query[models.Proposal]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	shared := shareAs(t, client, w, p)
	snapshotBefore := *shared.SnapshotJSON

	guest := client.NewBrowser()
	guest.Get("/p/"+*shared.Token).AssertOK().
		AssertProp("waiting_on", false).
		AssertPropMissing("proposal.totals.waiting_current").
		AssertProp("proposal.annual_rate_label", "36,50% anual")

	guest.Get("/p/"+*shared.Token+"?espera=1").AssertOK().AssertInertia("PublicProposal").
		AssertProp("waiting_on", true).
		AssertProp("proposal.totals.waiting_current", "$ 150.000").
		AssertProp("proposal.totals.waiting_proposed", "$ 20.000").
		AssertProp("proposal.headline", "Ahorrás $ 251.000 por mes")

	after := findProposal(t, client.Context(), p.ID)
	if after.SnapshotJSON == nil || *after.SnapshotJSON != snapshotBefore {
		t.Error("toggling the waiting cost changed the snapshot")
	}
}

func TestAdvanceFallsBackToTheWorkspace(t *testing.T) {
	t.Run("agent without a number writes to the workspace", func(t *testing.T) {
		client := tests.New(t)
		w := newPropWorld(t, client)
		shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
		res := client.NewBrowser().Get("/p/" + *shared.Token).AssertOK()
		if !strings.Contains(res.Body, workspacePhone) {
			t.Error("advance URL does not carry the workspace number")
		}
	})

	t.Run("deactivated agent falls back to the workspace", func(t *testing.T) {
		client := tests.New(t)
		w := newPropWorld(t, client)
		setMemberPhone(t, client.Context(), w.agentMember, agentPhone)
		shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
		res := client.NewBrowser().Get("/p/" + *shared.Token).AssertOK()
		if !strings.Contains(res.Body, agentPhone) {
			t.Fatal("advance URL does not carry the agent number while active")
		}

		member := w.agentMember
		if err := model.Update(client.Context(), &member, db.Values{"active": false}); err != nil {
			t.Fatal(err)
		}
		res = client.NewBrowser().Get("/p/" + *shared.Token).AssertOK()
		if strings.Contains(res.Body, agentPhone) {
			t.Error("a deactivated agent still receives advance messages")
		}
		if !strings.Contains(res.Body, workspacePhone) {
			t.Error("advance URL did not fall back to the workspace")
		}
	})

	t.Run("nobody has a number", func(t *testing.T) {
		client := tests.New(t)
		tm := newTeam(client)
		plan := client.Create(factories.Plan, func(p *models.Plan) { p.WorkspaceID = tm.workspace.ID })
		addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.Credit, 419, 0, 10, rates.CalendarDays)
		w := propWorld{tm: tm, plan: plan}
		shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
		client.NewBrowser().Get("/p/"+*shared.Token).AssertOK().AssertProp("advance_url", nil)
	})
}

func TestPublicPageEscapesMerchantAndAgentTexts(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	setMemberPhone(t, client.Context(), w.agentMember, agentPhone)
	ws := w.tm.workspace
	if err := model.Update(client.Context(), &ws, db.Values{"name": `Red "Sur" <script>`}); err != nil {
		t.Fatal(err)
	}
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "<script>alert(1)</script>"))

	res := client.NewBrowser().Get("/p/"+*shared.Token).AssertOK().
		AssertTitle("Propuesta para <script>alert(1)</script>").
		AssertMeta("og:title", "Propuesta para <script>alert(1)</script>")
	if strings.Contains(res.Body, "<script>alert(1)</script>") {
		t.Error("the merchant name went in unescaped")
	}
	if !strings.Contains(res.Body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Error("the merchant name is not escaped either")
	}
	if !strings.Contains(res.Body, "%3Cscript%3E") {
		t.Error("the WhatsApp message does not URL-encode the merchant name")
	}
}

func TestPublicPageForRealSituation(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	ctx := client.Context()
	workspace := reload(t, ctx, w.tm.workspace)
	member := memberOf(t, ctx, w.tm.workspace, w.tm.agent)

	svc := proposals.New()
	draft, err := svc.CreateDraft(ctx, workspace, member, proposals.DraftInput{
		MerchantName: "Almacén Sur", TaxStatus: rates.Monotributista, Situation: models.Real,
		StatementMonth: "noviembre de 2026", PlanID: w.plan.ID,
		Lines: []rates.Line{{
			Method: rates.Credit, Installments: 1, Volume: 1_000_000_000,
			Charge: &rates.Charge{
				Amount: 62_799_000, IncludesVAT: true,
				Settlement: rates.Settlement{Days: 10, Unit: rates.CalendarDays},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	shared, _, err := svc.Share(ctx, workspace, draft)
	if err != nil {
		t.Fatal(err)
	}
	if shared.Token == nil {
		t.Fatal("no token after share")
	}

	client.NewBrowser().Get("/p/"+*shared.Token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("proposal.situation_label", "Calculado sobre tu liquidación de noviembre de 2026").
		AssertProp("proposal.situation_detail", "Copiamos la comisión de tu liquidación, con IVA incluido.").
		AssertProp("proposal.headline", "Ahorrás $ 121.000 por mes").
		AssertProp("proposal.lines.0.current_label", "$ 627.990")
}

func TestDuplicateStartsFromTheSnapshot(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	rate := w.creditRate
	if err := model.Update(client.Context(), &rate, db.Values{"fee_bps": int64(999)}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&w.tm.agent).Post(fmt.Sprintf("%s/proposals/%d/duplicate", w.tm.path, shared.ID), nil).
		AssertRedirectContains(fmt.Sprintf("%s/proposals/", w.tm.path))
	dup, err := model.Query[models.Proposal]().WhereEq("status", "draft").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if dup.ID == shared.ID || dup.Token != nil {
		t.Fatalf("duplicate = %+v, want a fresh draft", dup)
	}

	client.ActingAs(&w.tm.agent).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, dup.ID)).
		AssertProp("proposal.status_label", "Borrador").
		AssertProp("view.monthly_label", "+$ 121.000")

	client.NewBrowser().Get("/p/"+token).AssertOK().
		AssertProp("proposal.headline", "Ahorrás $ 121.000 por mes")
}

func TestGestorVisibility(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))

	other := client.Create(factories.User)
	join(client, w.tm.workspace, other, models.RoleAgent)
	stranger := client.ActingAs(&other)
	stranger.Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, shared.ID)).AssertNotFound()
	stranger.Post(fmt.Sprintf("%s/proposals/%d/share", w.tm.path, shared.ID), nil).AssertNotFound()
	stranger.Get(w.tm.path).AssertOK().AssertPropCount("proposals", 0)

	client.ActingAs(&w.tm.admin).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, shared.ID)).
		AssertOK().AssertProp("proposal.merchant_name", "Almacén Sur")
	client.ActingAs(&w.tm.admin).Get(w.tm.path).AssertPropCount("proposals", 1)

	client.NewBrowser().Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, shared.ID)).AssertRedirect("/login")
}

func TestDraftNeedsThePlanRate(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	plan := client.Create(factories.Plan, func(p *models.Plan) { p.WorkspaceID = tm.workspace.ID })
	addPlanRate(t, client.Context(), tm.workspace.ID, plan.ID, rates.Debit, 100, 0, 10, rates.CalendarDays)

	client.ActingAs(&tm.agent).Post(tm.path+"/proposals", specDraftForm("Almacén Sur", plan.ID)).
		AssertInvalidMessage("proposal", "Falta la tasa del plan para crédito.")
	client.AssertDatabaseCount("proposals", 0)
}
