package feature_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/database/factories"
	"app/models"
	"app/proposals"
	"app/tests"
)

func eventsForProposal(t *testing.T, ctx context.Context, workspaceID, proposalID int64) []models.ProposalEvent {
	t.Helper()
	rows, err := model.Query[models.ProposalEvent]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("proposal_id", proposalID).
		OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func beaconOpened(t *testing.T, guest *laraveltest.Client, token string) {
	t.Helper()
	guest.PostJSON("/p/"+token+"/events", map[string]any{"type": "opened"}).AssertNoContent()
}

// createSharedFor shares a fresh spec draft as the given user.
func createSharedFor(t *testing.T, client *laraveltest.Client, user models.User, w propWorld, merchant string) models.Proposal {
	t.Helper()
	client.ActingAs(&user).Post(w.tm.path+"/proposals", specDraftForm(merchant, w.plan.ID)).
		AssertRedirectContains(fmt.Sprintf("%s/proposals/", w.tm.path))
	p, err := model.Query[models.Proposal]().
		WhereEq("workspace_id", w.tm.workspace.ID).WhereEq("merchant_name", merchant).
		Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Post(fmt.Sprintf("%s/proposals/%d/share", w.tm.path, p.ID), nil).
		AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, p.ID))
	return findProposal(t, client.Context(), p.ID)
}

// A WhatsApp preview fetches the page HTML without running it, so it
// must not count: only the browser beacon records an open.
func TestPageViewAloneRecordsNothing(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	guest := client.NewBrowser()
	guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("activity_notice", "Avisamos a quien te mandó la propuesta cuando se abre acá, cuando usás el simulador, cuando bajás el PDF y cuando tocás WhatsApp. No guardamos tu IP.")
	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 0 {
		t.Fatalf("a plain page view recorded %d events, want 0 (preview must not count)", len(rows))
	}

	beaconOpened(t, guest, token)
	rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID)
	if len(rows) != 1 {
		t.Fatalf("after the beacon, events = %d, want 1", len(rows))
	}
	if rows[0].Type != models.EventOpened {
		t.Errorf("event type = %q, want opened", rows[0].Type)
	}
	if len(rows[0].VisitHash) != 64 {
		t.Errorf("stored visit hash = %q, want a 64-char hash, never the raw visit", rows[0].VisitHash)
	}
}

func TestOpensDeduplicatePerVisitForThirtyMinutes(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	guest := client.NewBrowser()
	guest.Get("/p/" + token).AssertOK()
	beaconOpened(t, guest, token)
	beaconOpened(t, guest, token)
	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 1 {
		t.Fatalf("same visit twice = %d opens, want 1", len(rows))
	}

	other := client.NewBrowser()
	other.Get("/p/" + token).AssertOK()
	beaconOpened(t, other, token)
	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 2 {
		t.Fatalf("a second visit = %d opens, want 2", len(rows))
	}

	client.Travel(29 * time.Minute)
	beaconOpened(t, guest, token)
	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 2 {
		t.Fatalf("same visit at 29 minutes = %d opens, want still 2", len(rows))
	}

	client.Travel(2 * time.Minute)
	beaconOpened(t, guest, token)
	rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID)
	if len(rows) != 3 {
		t.Fatalf("same visit at 31 minutes = %d opens, want 3", len(rows))
	}
	if rows[2].VisitHash != rows[0].VisitHash {
		t.Error("the third open should belong to the first visit again")
	}
	if rows[1].VisitHash == rows[0].VisitHash {
		t.Error("distinct visits must not share a visit hash")
	}
}

func TestWorkspaceMembersOnlineDoNotRecord(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	agent := client.ActingAs(&w.tm.agent)
	agent.Get("/p/" + token).AssertOK()
	agent.PostJSON("/p/"+token+"/events", map[string]any{"type": "opened"}).AssertNoContent()

	admin := client.ActingAs(&w.tm.admin)
	admin.Get("/p/" + token).AssertOK()
	admin.PostJSON("/p/"+token+"/events", map[string]any{"type": "whatsapp"}).AssertNoContent()

	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 0 {
		t.Fatalf("member beacons recorded %d events, want 0", len(rows))
	}

	// A signed-in user from another workspace is not a member here:
	// their visit counts like any merchant's.
	outsider := client.Create(factories.User)
	stranger := client.ActingAs(&outsider)
	stranger.Get("/p/" + token).AssertOK()
	stranger.PostJSON("/p/"+token+"/events", map[string]any{"type": "opened"}).AssertNoContent()
	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 1 {
		t.Fatalf("a non-member visit recorded %d events, want 1", len(rows))
	}
}

// Recording must never break the surface: with the events table
// gone, the page still renders with its WhatsApp button and the
// beacon still answers without error.
func TestRecordingFailureDoesNotBreakPageOrButton(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	setMemberPhone(t, client.Context(), w.agentMember, agentPhone)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	if err := schema.Drop(client.Context(), "proposal_events"); err != nil {
		t.Fatal(err)
	}

	guest := client.NewBrowser()
	res := guest.Get("/p/" + token).AssertOK().AssertInertia("PublicProposal")
	if !strings.Contains(res.Body, agentPhone) {
		t.Error("the WhatsApp button vanished when recording failed")
	}
	guest.PostJSON("/p/"+token+"/events", map[string]any{"type": "opened"}).AssertNoContent()
	guest.PostJSON("/p/"+token+"/events", map[string]any{"type": "whatsapp"}).AssertNoContent()
}

func TestBeaconRejectsServerSideTypesAndUnknownTokens(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token

	guest := client.NewBrowser()
	guest.Get("/p/" + token).AssertOK()
	for _, typ := range []string{"simulated", "pdf", "click"} {
		guest.PostJSON("/p/"+token+"/events", map[string]any{"type": typ}).
			AssertUnprocessable().AssertInvalid("type")
	}

	guest.PostJSON("/p/"+strings.Repeat("0", 64)+"/events", map[string]any{"type": "opened"}).
		AssertNotFound()
	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 0 {
		t.Fatalf("rejected beacons recorded %d events, want 0", len(rows))
	}

	client.ActingAs(&w.tm.agent).Post(fmt.Sprintf("%s/proposals/%d/revoke", w.tm.path, shared.ID), nil)
	guest.PostJSON("/p/"+token+"/events", map[string]any{"type": "opened"}).AssertNotFound()
	if rows := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID); len(rows) != 0 {
		t.Fatalf("a revoked link's beacon recorded %d events, want 0", len(rows))
	}
}

func TestListOrdersByLastActivityAndScopesByAgent(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	other := client.Create(factories.User)
	join(client, w.tm.workspace, other, models.RoleAgent)

	a := createSharedFor(t, client, w.tm.agent, w, "Almacén Uno")
	b := createSharedFor(t, client, w.tm.agent, w, "Almacén Dos")
	c := createSharedFor(t, client, other, w, "Almacén Tres")

	guestB := client.NewBrowser()
	guestB.Get("/p/" + *b.Token).AssertOK()
	beaconOpened(t, guestB, *b.Token)

	client.Travel(time.Hour)
	guestA := client.NewBrowser()
	guestA.Get("/p/" + *a.Token).AssertOK()
	beaconOpened(t, guestA, *a.Token)
	guestA.PostJSON("/p/"+*a.Token+"/events", map[string]any{"type": "whatsapp"}).AssertNoContent()

	eventsA := eventsForProposal(t, client.Context(), w.tm.workspace.ID, a.ID)
	eventsB := eventsForProposal(t, client.Context(), w.tm.workspace.ID, b.ID)
	if len(eventsA) != 2 || len(eventsB) != 1 {
		t.Fatalf("setup events A=%d B=%d, want 2 and 1", len(eventsA), len(eventsB))
	}

	// A was shared before B but moved last, so A leads the list.
	client.ActingAs(&w.tm.agent).Get(w.tm.path).AssertOK().AssertInertia("Dashboard").
		AssertPropCount("proposals", 2).
		AssertProp("proposals.0.id", a.ID).
		AssertProp("proposals.0.ticket.plan", "Plan Sur").
		AssertProp("proposals.0.ticket.estimated", true).
		AssertProp("proposals.0.ticket.lines.0.savings", "+$ 121.000").
		AssertProp("proposals.0.opens_count", int64(1)).
		AssertProp("proposals.0.activity_label", fmt.Sprintf("Se abrió 1 vez · Última el %s", proposals.FormatDateES(eventsA[0].OccurredAt))).
		AssertProp("proposals.1.id", b.ID).
		AssertProp("proposals.1.activity_label", fmt.Sprintf("Se abrió 1 vez · Última el %s", proposals.FormatDateES(eventsB[0].OccurredAt)))

	otherAgent := client.ActingAs(&other)
	otherAgent.Get(w.tm.path).AssertOK().
		AssertPropCount("proposals", 1).
		AssertProp("proposals.0.id", c.ID).
		AssertProp("proposals.0.opens_count", int64(0)).
		AssertProp("proposals.0.activity_label", "")

	client.ActingAs(&w.tm.admin).Get(w.tm.path).AssertOK().
		AssertPropCount("proposals", 3).
		AssertProp("proposals.0.id", a.ID)
}

func TestDetailShowsTimelineAndScopesByAgent(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := createSharedFor(t, client, w.tm.agent, w, "Almacén Sur")
	token := *shared.Token

	guest := client.NewBrowser()
	guest.Get("/p/" + token).AssertOK()
	beaconOpened(t, guest, token)
	client.Travel(5 * time.Minute)
	guest.PostJSON("/p/"+token+"/events", map[string]any{"type": "whatsapp"}).AssertNoContent()

	events := eventsForProposal(t, client.Context(), w.tm.workspace.ID, shared.ID)
	if len(events) != 2 {
		t.Fatalf("setup events = %d, want 2", len(events))
	}

	detail := fmt.Sprintf("%s/proposals/%d", w.tm.path, shared.ID)
	client.ActingAs(&w.tm.agent).Get(detail).AssertOK().AssertInertia("ProposalDetail").
		AssertProp("proposal.opens_count", int64(1)).
		AssertPropCount("activity", 2).
		AssertProp("activity.0.label", "Tocó WhatsApp").
		AssertProp("activity.0.when_label", proposals.FormatDateTimeES(events[1].OccurredAt)).
		AssertProp("activity.1.label", "Se abrió").
		AssertProp("activity.1.when_label", proposals.FormatDateTimeES(events[0].OccurredAt))

	other := client.Create(factories.User)
	join(client, w.tm.workspace, other, models.RoleAgent)
	client.ActingAs(&other).Get(detail).AssertNotFound()

	client.ActingAs(&w.tm.admin).Get(detail).AssertOK().
		AssertPropCount("activity", 2).
		AssertProp("activity.0.label", "Tocó WhatsApp")

	// A draft has no timeline yet.
	client.ActingAs(&w.tm.agent).Post(w.tm.path+"/proposals", specDraftForm("Almacén Borrador", w.plan.ID))
	draft, err := model.Query[models.Proposal]().
		WhereEq("workspace_id", w.tm.workspace.ID).WhereEq("merchant_name", "Almacén Borrador").
		Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&w.tm.agent).Get(fmt.Sprintf("%s/proposals/%d", w.tm.path, draft.ID)).
		AssertOK().AssertPropCount("activity", 0).
		AssertProp("proposal.opens_count", int64(0))
}
