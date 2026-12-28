package dashboard

import (
	"fmt"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/internal/rates"
	"app/models"
	propsvc "app/proposals"
)

// Index sends people to their workspace, or lets them choose one.
func Index(r *web.Request) *web.Response {
	memberships, err := model.Query[models.WorkspaceMember]().
		WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("active", true).
		With("workspace").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(memberships) == 1 {
		return web.RedirectRoute("workspaces.show", "workspace", memberships[0].WorkspaceID)
	}

	brands := make([]access.Brand, 0, len(memberships))
	for _, m := range memberships {
		brand, err := access.BrandOf(r, *m.Workspace)
		if err != nil {
			return web.Fail(err)
		}
		brands = append(brands, brand)
	}
	return inertia.Render("Workspaces", inertia.Props{"workspaces": brands})
}

type ticketLine struct {
	Method  string `json:"method"`
	Savings string `json:"savings"`
}
type ticket struct {
	Plan      string       `json:"plan"`
	Current   string       `json:"current"`
	Proposed  string       `json:"proposed"`
	Days      string       `json:"days"`
	Estimated bool         `json:"estimated"`
	Lines     []ticketLine `json:"lines"`
}
type proposalRow struct {
	Ticket       *ticket `json:"ticket"`
	ID           int64   `json:"id"`
	MerchantName string  `json:"merchant_name"`
	StatusLabel  string  `json:"status_label"`
	MonthlyLabel string  `json:"monthly_label"`
	UpdatedLabel string  `json:"updated_label"`
	OpensCount   int64   `json:"opens_count"`
	// ActivityLabel is "Se abrió 3 veces · Última el ..." or "" when
	// the link was never opened. It never claims to know who opened.
	ActivityLabel string `json:"activity_label"`

	lastActivity time.Time
	updatedAt    time.Time
}

func Show(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	query := access.Scoped[models.Proposal](a)
	if !a.Member.IsAdmin() {
		query = query.WhereEq("agent_member_id", a.Member.ID)
	}
	found, err := query.OrderByDesc("updated_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	stats, err := activityStats(r, a, found)
	if err != nil {
		return web.Fail(err)
	}
	planNames := map[int64]string{}
	var ids []int64
	for _, p := range found {
		if !p.IsShared() && p.PlanID != nil {
			ids = append(ids, *p.PlanID)
		}
	}
	if len(ids) > 0 {
		plans, err := access.Scoped[models.Plan](a).WhereIn("id", ids).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, plan := range plans {
			planNames[plan.ID] = plan.Name
		}
	}
	now := date.Now(r)
	rows := make([]proposalRow, 0, len(found))
	for _, proposal := range found {
		row := proposalRow{
			ID: proposal.ID, MerchantName: proposal.MerchantName,
			StatusLabel: propsvc.StatusLabel(proposal, now),

			UpdatedLabel: propsvc.FormatDateES(proposal.UpdatedAt),
			updatedAt:    proposal.UpdatedAt,
		}
		row.MonthlyLabel, row.Ticket = proposalTicket(proposal, planNames)
		if st, ok := stats[proposal.ID]; ok {
			row.OpensCount = st.opens
			row.ActivityLabel = opensLabel(st.opens, st.lastOpened)
			row.lastActivity = st.lastActivity
		}
		rows = append(rows, row)
	}
	// Most recent activity first; proposals without any activity
	// keep their updated order at the end.
	sort.SliceStable(rows, func(i, j int) bool {
		if !rows[i].lastActivity.Equal(rows[j].lastActivity) {
			return rows[i].lastActivity.After(rows[j].lastActivity)
		}
		if !rows[i].updatedAt.Equal(rows[j].updatedAt) {
			return rows[i].updatedAt.After(rows[j].updatedAt)
		}
		return rows[i].ID > rows[j].ID
	})
	return a.Render(r, "Dashboard", inertia.Props{
		"has_whatsapp": a.Member.Whatsapp != nil,
		"proposals":    rows,
	})
}

type activityStat struct {
	opens        int64
	lastActivity time.Time
	lastOpened   time.Time
}

// activityStats rolls up opens and latest activity per proposal,
// scoped to the workspace and to the proposals on screen (so an
// agent's rollup never sees another agent's events).
func activityStats(r *web.Request, a access.Access, found []models.Proposal) (map[int64]activityStat, error) {
	stats := map[int64]activityStat{}
	if len(found) == 0 {
		return stats, nil
	}
	ids := make([]int64, 0, len(found))
	for _, p := range found {
		ids = append(ids, p.ID)
	}
	events, err := access.Scoped[models.ProposalEvent](a).
		WhereIn("proposal_id", ids).
		OrderBy("occurred_at").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	for _, event := range events {
		st := stats[event.ProposalID]
		if event.Type == models.EventOpened {
			st.opens++
			if event.OccurredAt.After(st.lastOpened) {
				st.lastOpened = event.OccurredAt
			}
		}
		if event.OccurredAt.After(st.lastActivity) {
			st.lastActivity = event.OccurredAt
		}
		stats[event.ProposalID] = st
	}
	return stats, nil
}

func opensLabel(count int64, last time.Time) string {
	if count == 0 {
		return ""
	}
	noun := "veces"
	if count == 1 {
		noun = "vez"
	}
	return fmt.Sprintf("Se abrió %d %s · Última el %s", count, noun, propsvc.FormatDateES(last))
}

// Shared tickets always use the frozen plan and result.
func proposalTicket(p models.Proposal, names map[int64]string) (string, *ticket) {
	var snap models.Snapshot
	if p.IsShared() {
		frozen, err := p.SnapshotFrom()
		if err != nil {
			return "", nil
		}
		snap = frozen
	} else {
		input, err := p.DecodeInput()
		if err != nil {
			return "", nil
		}
		res, err := rates.Compare(input)
		if err != nil {
			return "", nil
		}
		snap = models.Snapshot{Situation: p.Situation, TaxStatus: p.TaxStatus, VATBps: p.VATBps, Input: input, Result: res}
		if p.PlanID != nil {
			snap.PlanName = names[*p.PlanID]
		}
	}
	v := propsvc.BuildView(snap, snap.Result, false)
	t := &ticket{Plan: v.PlanName, Current: v.Totals.TotalCurrent, Proposed: v.Totals.TotalProposed, Days: v.DaysLabel, Estimated: snap.Situation != models.Real, Lines: make([]ticketLine, 0, len(v.Lines))}
	for _, line := range v.Lines {
		t.Lines = append(t.Lines, ticketLine{Method: line.MethodLabel, Savings: line.SavingsLabel})
	}
	return v.MonthlyLabel, t
}
