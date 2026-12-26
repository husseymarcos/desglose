// Package proposals is the gestor's side of a proposal: starting a
// draft from a plan, seeing it, sharing it by WhatsApp, duplicating
// it to correct it, and giving its link de baja. Agents see only
// their own proposals; admins see every proposal in the workspace.
package proposals

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/activity"
	"app/internal/money"
	"app/internal/percent"
	"app/internal/proposalpdf"
	"app/internal/rates"
	"app/logos"
	"app/models"
	propsvc "app/proposals"
)

func service(r *web.Request) propsvc.Service {
	return propsvc.NewWithClock(func() time.Time { return date.Now(r) })
}

// load fetches the routed proposal inside the caller's visibility:
// their own as an agent, any of the workspace's as an admin. Anyone
// else gets the same 404 as a proposal that does not exist.
func load(a access.Access, r *web.Request) (models.Proposal, error) {
	query := access.Scoped[models.Proposal](a)
	if !a.Member.IsAdmin() {
		query = query.WhereEq("agent_member_id", a.Member.ID)
	}
	return query.FromRoute(r, "proposal")
}

type planOption struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	TerminalFeeCents int64  `json:"terminal_fee_cents"`
}

// Create shows the new-proposal form.
func Create(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	plans, err := access.Scoped[models.Plan](a).WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	options := make([]planOption, 0, len(plans))
	for _, plan := range plans {
		options = append(options, planOption{plan.ID, plan.Name, plan.TerminalFeeCents})
	}
	return a.Render(r, "ProposalCreate", inertia.Props{"plans": options})
}

type draftForm struct {
	MerchantName       string  `json:"merchant_name"`
	TaxStatus          string  `json:"tax_status"`
	PlanID             int64   `json:"plan_id"`
	VolumeTotal        string  `json:"volume_total"`
	CurrentSource      string  `json:"current_source"`
	Note               *string `json:"note"`
	CurrentTerminalFee string  `json:"current_terminal_fee"`
	MixDebit           string  `json:"mix_debit"`
	MixCredit          string  `json:"mix_credit"`
	MixQR              string  `json:"mix_qr"`
	FeeDebit           string  `json:"fee_debit"`
	FeeCredit          string  `json:"fee_credit"`
	FeeQR              string  `json:"fee_qr"`
	DaysDebit          int64   `json:"days_debit"`
	DaysCredit         int64   `json:"days_credit"`
	DaysQR             int64   `json:"days_qr"`
	UnitDebit          string  `json:"unit_debit"`
	UnitCredit         string  `json:"unit_credit"`
	UnitQR             string  `json:"unit_qr"`
}

func (f *draftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MerchantName, rule.Required, rule.Max(120)),
		rule.Field(&f.TaxStatus, rule.Required, rule.In("monotributista", "exempt", "responsable_inscripto")),
		rule.Field(&f.PlanID, rule.Required, rule.Min(1)),
		rule.Field(&f.VolumeTotal, rule.Required, rule.Max(20)),
		rule.Field(&f.CurrentSource, rule.Required, rule.Max(160)),
		rule.Field(&f.Note, rule.Max(1000)),
		rule.Field(&f.CurrentTerminalFee, rule.Max(20)),
		rule.Field(&f.MixDebit, rule.Required, rule.Max(20)),
		rule.Field(&f.MixCredit, rule.Required, rule.Max(20)),
		rule.Field(&f.MixQR, rule.Required, rule.Max(20)),
		rule.Field(&f.FeeDebit, rule.Max(20)),
		rule.Field(&f.FeeCredit, rule.Max(20)),
		rule.Field(&f.FeeQR, rule.Max(20)),
		rule.Field(&f.DaysDebit, rule.Between(int64(0), 365)),
		rule.Field(&f.DaysCredit, rule.Between(int64(0), 365)),
		rule.Field(&f.DaysQR, rule.Between(int64(0), 365)),
		rule.Field(&f.UnitDebit, rule.In("", "business", "calendar")),
		rule.Field(&f.UnitCredit, rule.In("", "business", "calendar")),
		rule.Field(&f.UnitQR, rule.In("", "business", "calendar")),
	)
}

type methodRow struct {
	field    string
	method   rates.Method
	mix      string
	fee      string
	days     int64
	unit     string
	feeField string
}

func (f draftForm) rows() []methodRow {
	return []methodRow{
		{"mix_debit", rates.Debit, f.MixDebit, f.FeeDebit, f.DaysDebit, f.UnitDebit, "fee_debit"},
		{"mix_credit", rates.Credit, f.MixCredit, f.FeeCredit, f.DaysCredit, f.UnitCredit, "fee_credit"},
		{"mix_qr", rates.QR, f.MixQR, f.FeeQR, f.DaysQR, f.UnitQR, "fee_qr"},
	}
}

// Store saves a new estimated draft and goes to its detail, where the
// gestor sees the saving before sharing.
func Store(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[draftForm]()
	if err != nil {
		return web.Fail(err)
	}

	volume, err := money.Parse(form.VolumeTotal)
	if err != nil || volume <= 0 || volume > rates.MaxVolume {
		return web.Invalid("volume_total", "Ingresá el volumen mensual en pesos, mayor que cero.")
	}
	terminal, err := optionalPesos(form.CurrentTerminalFee)
	if err != nil || terminal > rates.MaxVolume {
		return web.Invalid("current_terminal_fee", "Ingresá el abono actual en pesos.")
	}

	rows := form.rows()
	mix := make([]int64, 0, len(rows))
	for _, row := range rows {
		bps, err := percent.Parse(row.mix)
		if err != nil {
			return web.Invalid(row.field, "Ingresá un porcentaje válido.")
		}
		mix = append(mix, bps)
	}
	parts, err := rates.SplitVolume(volume, mix)
	if err != nil {
		return web.Invalid("mix_debit", "Los porcentajes del mix tienen que sumar 100%.")
	}

	in := propsvc.DraftInput{
		MerchantName:  strings.TrimSpace(form.MerchantName),
		TaxStatus:     rates.TaxStatus(form.TaxStatus),
		Situation:     models.Estimated,
		CurrentSource: strings.TrimSpace(form.CurrentSource),
		Note:          strings.TrimSpace(deref(form.Note)),
		PlanID:        form.PlanID,
		Current:       rates.Offer{TerminalFee: terminal},
	}
	for i, row := range rows {
		if parts[i] == 0 {
			continue
		}
		fee, err := percent.Parse(row.fee)
		if err != nil {
			return web.Invalid(row.feeField, "Ingresá la tasa actual de este medio, en %.")
		}
		unit := rates.DayUnit(row.unit)
		if unit == "" {
			unit = rates.CalendarDays
		}
		settlement := rates.Settlement{Days: row.days, Unit: unit}
		in.Current.Rates = append(in.Current.Rates, rates.Rate{
			Method: row.method, Installments: 1, Settlement: settlement, FeeBps: fee,
		})
		in.Lines = append(in.Lines, rates.Line{Method: row.method, Installments: 1, Volume: parts[i]})
	}

	var created models.Proposal
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		created, err = service(r).CreateDraft(ctx, a.Workspace, a.Member, in)
		return err
	})
	if err != nil {
		return failDraft(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", created.ID).
		With("status", "Guardamos el borrador.")
}

// failDraft turns a draft or share failure into the form field the
// gestor has to fix.
func failDraft(err error) *web.Response {
	if errors.Is(err, propsvc.ErrPlanNotFound) {
		return web.Invalid("plan_id", "Elegí un plan activo de tu red.")
	}
	var lineErr *rates.LineError
	if errors.As(err, &lineErr) {
		return web.Invalid("proposal", lineMessage(lineErr))
	}
	return web.Fail(err)
}

func lineMessage(e *rates.LineError) string {
	method := map[rates.Method]string{
		rates.Debit: "débito", rates.Credit: "crédito", rates.QR: "QR",
	}[e.Method]
	what := method
	if e.Installments > 1 {
		what = fmt.Sprintf("%s en %d cuotas", method, e.Installments)
	}
	switch {
	case errors.Is(e.Err, rates.ErrMissingRate) && e.Side == rates.ProposedSide:
		return "Falta la tasa del plan para " + what + ". Pedile a un admin que la cargue en el plan."
	case errors.Is(e.Err, rates.ErrMissingRate):
		return "Falta la tasa actual de " + what + "."
	case errors.Is(e.Err, rates.ErrAmbiguousRate):
		return "Hay varias tasas para " + what + " con distinto plazo. Dejá una sola por medio y cuotas."
	default:
		return "Revisá los datos de " + what + " e intentá de nuevo."
	}
}

type summary struct {
	ID             int64   `json:"id"`
	MerchantName   string  `json:"merchant_name"`
	Status         string  `json:"status"`
	StatusLabel    string  `json:"status_label"`
	TaxLabel       string  `json:"tax_label"`
	ExpiresAtLabel string  `json:"expires_at_label,omitempty"`
	PublicURL      *string `json:"public_url"`
	ShareURL       *string `json:"share_url"`
	CanShare       bool    `json:"can_share"`
	CanRevoke      bool    `json:"can_revoke"`
	OpensCount     int64   `json:"opens_count"`
}

type timelineItem struct {
	Label     string `json:"label"`
	WhenLabel string `json:"when_label"`
}

// timeline loads the proposal's activity newest first. The load() in
// Show already scoped the proposal to the caller, and this query is
// scoped to the workspace again, so counts never leak across agents.
func timeline(r *web.Request, a access.Access, proposal models.Proposal) ([]timelineItem, int64, error) {
	if !proposal.IsShared() {
		return []timelineItem{}, 0, nil
	}
	events, err := access.Scoped[models.ProposalEvent](a).
		WhereEq("proposal_id", proposal.ID).
		OrderByDesc("occurred_at").OrderByDesc("id").Get(r)
	if err != nil {
		return nil, 0, err
	}
	items := make([]timelineItem, 0, len(events))
	var opens int64
	for _, event := range events {
		if event.Type == models.EventOpened {
			opens++
		}
		items = append(items, timelineItem{
			Label:     activity.TypeLabel(event.Type),
			WhenLabel: propsvc.FormatDateTimeES(event.OccurredAt),
		})
	}
	return items, opens, nil
}

// Show is the gestor's view of one proposal: the frozen picture when
// shared, the live draft picture while it is a draft.
func Show(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)

	out := summary{
		ID: proposal.ID, MerchantName: proposal.MerchantName, Status: string(proposal.Status),
		StatusLabel: propsvc.StatusLabel(proposal, now), TaxLabel: propsvc.TaxLabel(proposal.TaxStatus),
		CanShare:  !proposal.Revoked(),
		CanRevoke: proposal.IsShared() && !proposal.Revoked(),
	}
	if proposal.ExpiresAt != nil && proposal.IsShared() {
		out.ExpiresAtLabel = propsvc.FormatDateES(*proposal.ExpiresAt)
	}

	var view *propsvc.View
	var errorLabel string
	if proposal.IsShared() {
		snap, err := proposal.SnapshotFrom()
		if err != nil {
			return web.Fail(err)
		}
		v := propsvc.BuildView(snap, snap.Result, false)
		view = &v
		if !proposal.Revoked() && proposal.Token != nil {
			url := publicURL(r, *proposal.Token)
			out.PublicURL = &url
			share := propsvc.ShareURL(snap, url)
			out.ShareURL = &share
		}
	} else {
		input, err := proposal.DecodeInput()
		if err != nil {
			return web.Fail(err)
		}
		res, err := rates.Compare(input)
		if err != nil {
			errorLabel = "Este borrador quedó sin una tasa. Recargalo o borralo y empezá de nuevo."
		} else {
			snap := models.Snapshot{
				MerchantName: proposal.MerchantName, TaxStatus: proposal.TaxStatus, VATBps: proposal.VATBps,
				Situation: proposal.Situation, Note: deref(proposal.Note), Input: input, Result: res,
				PlanName: planName(r, proposal), AnnualRateBps: &input.AnnualRateBps,
			}
			if proposal.StatementMonth != nil {
				snap.StatementMonth = *proposal.StatementMonth
			}
			if proposal.CurrentSource != nil {
				snap.CurrentSource = *proposal.CurrentSource
			}
			v := propsvc.BuildView(snap, res, false)
			view = &v
		}
	}

	timelineItems, opens, err := timeline(r, a, proposal)
	if err != nil {
		return web.Fail(err)
	}
	out.OpensCount = opens

	return a.Render(r, "ProposalDetail", inertia.Props{
		"proposal":    out,
		"view":        view,
		"error_label": errorLabel,
		"activity":    timelineItems,
	})
}

// PDF downloads the one-page PDF of a shared proposal, inside the
// same visibility as Show. Drafts have no snapshot yet and revoked
// links are down: both answer 404.
func PDF(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	if !proposal.IsShared() || proposal.Revoked() || proposal.Token == nil {
		return web.Abort(http.StatusNotFound)
	}
	snap, err := proposal.SnapshotFrom()
	if err != nil {
		return web.Fail(err)
	}
	logoPNG, _ := logos.Bytes(r, snap.LogoPath)
	pdf := propsvc.BuildPDF(snap, propsvc.PDFMeta{
		SharedAt:  proposal.SharedAt,
		ExpiresAt: proposal.ExpiresAt,
		Expired:   proposal.ExpiredAt(date.Now(r)),
		PublicURL: publicURL(r, *proposal.Token),
		LogoPNG:   logoPNG,
	})
	return web.Attachment(proposalpdf.FileName(snap.MerchantName), bytes.NewReader(pdf))
}

// Share freezes the draft and sends the gestor to WhatsApp with the
// message written. Sharing again returns the same link and snapshot.
func Share(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	_, _, err = shareInTx(r, a, proposal)
	if errors.Is(err, propsvc.ErrRevoked) {
		return web.Invalid("proposal", "Esta propuesta está dada de baja. Duplicá para corregirla.")
	}
	if err != nil {
		return failDraft(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", proposal.ID).
		With("status", "Compartimos la propuesta. Abrirá igual aunque cambies el plan, el logo o la TNA.")
}

func shareInTx(r *web.Request, a access.Access, proposal models.Proposal) (models.Proposal, models.Snapshot, error) {
	var out models.Proposal
	var snap models.Snapshot
	err := db.Transaction(r, func(ctx context.Context) error {
		var err error
		out, snap, err = service(r).Share(ctx, a.Workspace, proposal)
		return err
	})
	return out, snap, err
}

// Duplicate starts a new editable draft from this proposal.
func Duplicate(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	source, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	var created models.Proposal
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		created, err = service(r).Duplicate(ctx, a.Workspace, a.Member, source)
		return err
	})
	if err != nil {
		return failDraft(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", created.ID).
		With("status", "Duplicamos la propuesta como borrador.")
}

// Revoke gives the link de baja. The proposal stays on record for
// the gestor and its token answers 404.
func Revoke(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, err := service(r).Revoke(ctx, a.Workspace.ID, proposal)
		return err
	})
	if errors.Is(err, propsvc.ErrNotShared) {
		return web.Invalid("proposal", "Solo se puede dar de baja una propuesta compartida.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", proposal.ID).
		With("status", "Dimos de baja la propuesta. El link ya no abre.")
}

func planName(ctx context.Context, p models.Proposal) string {
	if p.PlanID == nil {
		return ""
	}
	plan, err := model.Query[models.Plan]().WhereEq("workspace_id", p.WorkspaceID).WhereEq("id", *p.PlanID).First(ctx)
	if err != nil {
		return ""
	}
	return plan.Name
}

func optionalPesos(raw string) (int64, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	return money.Parse(raw)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// publicURL builds the merchant link from the configured app URL, or
// from the current request when none is configured. The domain is
// never written literally in code.
func publicURL(r *web.Request, token string) string {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	if base == "" {
		base = r.Root()
	}
	return base + "/p/" + token
}
