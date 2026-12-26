package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/internal/money"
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

type proposalRow struct {
	ID           int64  `json:"id"`
	MerchantName string `json:"merchant_name"`
	StatusLabel  string `json:"status_label"`
	MonthlyLabel string `json:"monthly_label"`
	UpdatedLabel string `json:"updated_label"`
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
	now := date.Now(r)
	rows := make([]proposalRow, 0, len(found))
	for _, proposal := range found {
		rows = append(rows, proposalRow{
			ID: proposal.ID, MerchantName: proposal.MerchantName,
			StatusLabel:  propsvc.StatusLabel(proposal, now),
			MonthlyLabel: monthlyLabel(proposal),
			UpdatedLabel: propsvc.FormatDateES(proposal.UpdatedAt),
		})
	}
	return a.Render(r, "Dashboard", inertia.Props{
		"has_whatsapp": a.Member.Whatsapp != nil,
		"proposals":    rows,
	})
}

// monthlyLabel is the saving as the gestor last computed it: from
// the frozen snapshot when shared, from the stored draft input
// while it is a draft.
func monthlyLabel(p models.Proposal) string {
	if p.IsShared() {
		snap, err := p.SnapshotFrom()
		if err != nil {
			return ""
		}
		return money.Signed(snap.Result.MonthlySavings)
	}
	input, err := p.DecodeInput()
	if err != nil {
		return ""
	}
	res, err := rates.Compare(input)
	if err != nil {
		return ""
	}
	return money.Signed(res.MonthlySavings)
}
