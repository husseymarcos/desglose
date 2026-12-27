// Package proposals owns the proposal lifecycle: creating a draft
// from a plan and a current situation, freezing the snapshot when the
// gestor shares it, revoking or duplicating it, and resolving a
// public token to what a merchant may see.
//
// A shared proposal never changes. Sharing again returns the same
// snapshot and token; correcting a shared proposal means duplicating
// it into a new draft. The snapshot carries everything the public
// page reads — inputs, results, brand, sources — so later edits to
// the plan, the logo or the reference rate cannot reach it.
//
// Like Bulto's sharelinks, a Service never opens a transaction
// itself; callers run writes inside their request transaction. Rule
// failures are sentinel errors (matching with errors.Is); anything
// else is infrastructure and passes through as-is.
package proposals

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/money"
	"app/internal/phone"
	"app/internal/rates"
	"app/models"
	"app/tokens"
)

var (
	ErrNotFound       = errors.New("proposals: not found in this workspace")
	ErrPlanNotFound   = errors.New("proposals: plan not found in this workspace")
	ErrRevoked        = errors.New("proposals: proposal was revoked")
	ErrNotShared      = errors.New("proposals: proposal is not shared")
	ErrNotDraft       = errors.New("proposals: proposal is not a draft")
	ErrTokenCollision = errors.New("proposals: could not generate a unique token")
)

// Service performs proposal operations. Build one with New.
type Service struct {
	now func() time.Time
}

// New returns a Service reading the real clock. Handlers that need the
// application clock (so tests can travel in time) use NewWithClock.
func New() Service { return Service{now: time.Now} }

// NewWithClock returns a Service reading now.
func NewWithClock(now func() time.Time) Service { return Service{now: now} }

func (s Service) nowTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// DraftInput is everything a gestor enters to start a proposal. The
// proposed side comes from the plan named here; Lines and Current are
// the merchant's situation today.
type DraftInput struct {
	MerchantName   string
	TaxStatus      rates.TaxStatus
	VATBps         int64 // 0 means the default 21%
	Situation      models.Situation
	StatementMonth string
	CurrentSource  string
	Note           string
	PlanID         int64
	Lines          []rates.Line
	Current        rates.Offer
}

// CreateDraft stores a new draft owned by member. The plan must belong
// to the workspace and be active, and the comparison must compute:
// a missing rate is an error the gestor has to fix before saving.
func (s Service) CreateDraft(ctx context.Context, workspace models.Workspace, member models.WorkspaceMember, in DraftInput) (models.Proposal, error) {
	plan, err := activePlanRates(ctx, workspace.ID, in.PlanID)
	if err != nil {
		return models.Proposal{}, err
	}
	input, err := EngineInput(workspace, plan, in)
	if err != nil {
		return models.Proposal{}, err
	}
	return s.storeDraft(ctx, draftFields{
		workspaceID: workspace.ID, agentMemberID: member.ID, planID: &plan.ID,
		in: in, input: input,
	})
}

// EngineInput is the engine input for a draft from the plan and the
// merchant's current situation. The plan's rates are copied in, never
// read live later.
func EngineInput(workspace models.Workspace, plan models.Plan, in DraftInput) (rates.Input, error) {
	vat := in.VATBps
	if vat == 0 {
		vat = rates.DefaultVATBps
	}
	input := rates.Input{
		Lines:         in.Lines,
		TaxStatus:     in.TaxStatus,
		VATBps:        vat,
		AnnualRateBps: refRate(workspace),
		Current:       in.Current,
		Proposed:      plan.EngineOffer(),
	}
	if _, err := rates.Compare(input); err != nil {
		return rates.Input{}, err
	}
	return input, nil
}

// UpdateDraft replaces an editable draft's inputs. A draft whose plan
// was archived can still be saved with the same plan; switching plans
// needs an active one. Shared proposals are never edited.
func (s Service) UpdateDraft(ctx context.Context, workspace models.Workspace, proposal models.Proposal, in DraftInput) (models.Proposal, error) {
	if proposal.WorkspaceID != workspace.ID {
		return models.Proposal{}, ErrNotFound
	}
	if !proposal.IsDraft() {
		return models.Proposal{}, ErrNotDraft
	}
	plan, err := planRatesFor(ctx, workspace.ID, in.PlanID, proposal.PlanID)
	if err != nil {
		return models.Proposal{}, err
	}
	input, err := EngineInput(workspace, plan, in)
	if err != nil {
		return models.Proposal{}, err
	}
	encoded, err := models.EncodeInput(input)
	if err != nil {
		return models.Proposal{}, err
	}
	values := db.Values{
		"merchant_name": strings.TrimSpace(in.MerchantName), "tax_status": in.TaxStatus,
		"situation": in.Situation, "vat_bps": input.VATBps,
		"input_json": encoded, "plan_id": plan.ID,
		"statement_month": nil, "current_source": nil, "note": nil,
	}
	if month := strings.TrimSpace(in.StatementMonth); month != "" {
		values["statement_month"] = month
	}
	if source := strings.TrimSpace(in.CurrentSource); source != "" {
		values["current_source"] = source
	}
	if note := strings.TrimSpace(in.Note); note != "" {
		values["note"] = note
	}
	if err := model.Update(ctx, &proposal, values); err != nil {
		return models.Proposal{}, err
	}
	return proposal, nil
}

func planRatesFor(ctx context.Context, workspaceID, planID int64, current *int64) (models.Plan, error) {
	if current == nil || *current != planID {
		return activePlanRates(ctx, workspaceID, planID)
	}
	plan, err := model.Query[models.Plan]().
		WhereEq("workspace_id", workspaceID).WhereEq("id", planID).With("rates").First(ctx)
	if db.IsNotFound(err) {
		return models.Plan{}, ErrPlanNotFound
	}
	return plan, err
}

type draftFields struct {
	workspaceID   int64
	agentMemberID int64
	planID        *int64
	in            DraftInput
	input         rates.Input
}

// storeDraft inserts a validated draft.
func (s Service) storeDraft(ctx context.Context, f draftFields) (models.Proposal, error) {
	encoded, err := models.EncodeInput(f.input)
	if err != nil {
		return models.Proposal{}, err
	}
	proposal := models.Proposal{
		WorkspaceID: f.workspaceID, AgentMemberID: f.agentMemberID, PlanID: f.planID,
		MerchantName: strings.TrimSpace(f.in.MerchantName), TaxStatus: f.in.TaxStatus,
		Situation: f.in.Situation, VATBps: f.input.VATBps, InputJSON: encoded,
		Status: models.Draft,
	}
	if month := strings.TrimSpace(f.in.StatementMonth); month != "" {
		proposal.StatementMonth = &month
	}
	if source := strings.TrimSpace(f.in.CurrentSource); source != "" {
		proposal.CurrentSource = &source
	}
	if note := strings.TrimSpace(f.in.Note); note != "" {
		proposal.Note = &note
	}
	if err := model.Create(ctx, &proposal); err != nil {
		return models.Proposal{}, err
	}
	return proposal, nil
}

// Share freezes a draft into a shared proposal: it generates the
// token, computes the result with the workspace's reference rate at
// this moment, and stores the snapshot. Sharing an already shared
// proposal returns it unchanged, token included. A revoked proposal
// answers ErrRevoked and stays revoked.
func (s Service) Share(ctx context.Context, workspace models.Workspace, proposal models.Proposal) (models.Proposal, models.Snapshot, error) {
	if proposal.WorkspaceID != workspace.ID {
		return models.Proposal{}, models.Snapshot{}, ErrNotFound
	}
	if proposal.Revoked() {
		return models.Proposal{}, models.Snapshot{}, ErrRevoked
	}
	if proposal.IsShared() {
		snap, err := proposal.SnapshotFrom()
		return proposal, snap, err
	}
	if !proposal.IsDraft() {
		return models.Proposal{}, models.Snapshot{}, ErrNotFound
	}

	input, err := proposal.DecodeInput()
	if err != nil {
		return models.Proposal{}, models.Snapshot{}, err
	}
	input.AnnualRateBps = refRate(workspace)
	input.WaitingCost = false
	result, err := rates.Compare(input)
	if err != nil {
		return models.Proposal{}, models.Snapshot{}, err
	}

	planName := ""
	if proposal.PlanID != nil {
		plan, err := model.Query[models.Plan]().
			WhereEq("workspace_id", workspace.ID).WhereEq("id", *proposal.PlanID).First(ctx)
		if err == nil {
			planName = plan.Name
		} else if !db.IsNotFound(err) {
			return models.Proposal{}, models.Snapshot{}, err
		}
	}
	agentName, err := agentName(ctx, workspace.ID, proposal.AgentMemberID)
	if err != nil {
		return models.Proposal{}, models.Snapshot{}, err
	}

	snap := models.Snapshot{
		Version:       rates.Version,
		MerchantName:  proposal.MerchantName,
		TaxStatus:     proposal.TaxStatus,
		VATBps:        proposal.VATBps,
		Situation:     proposal.Situation,
		PlanName:      planName,
		WorkspaceID:   workspace.ID,
		WorkspaceName: workspace.Name,
		LogoPath:      workspace.LogoPath,
		BrandColor:    workspace.BrandColor,
		AgentMemberID: proposal.AgentMemberID,
		AgentName:     agentName,
		AnnualRateBps: workspace.ReferenceRateBps,
		Input:         input,
		Result:        result,
	}
	if proposal.StatementMonth != nil {
		snap.StatementMonth = *proposal.StatementMonth
	}
	if proposal.CurrentSource != nil {
		snap.CurrentSource = *proposal.CurrentSource
	}
	if proposal.Note != nil {
		snap.Note = *proposal.Note
	}
	snap.StatementVAT = StatementVAT(input)

	now := s.nowTime()
	expires := now.Add(time.Duration(workspace.ValidityDays) * 24 * time.Hour)
	encodedInput, err := models.EncodeInput(input)
	if err != nil {
		return models.Proposal{}, models.Snapshot{}, err
	}
	encodedSnap, err := models.EncodeSnapshot(snap)
	if err != nil {
		return models.Proposal{}, models.Snapshot{}, err
	}

	if _, err := s.freshToken(ctx, func(token string) error {
		return model.Update(ctx, &proposal, db.Values{
			"status": models.Shared, "token": token, "snapshot_json": encodedSnap,
			"input_json": encodedInput, "shared_at": now, "expires_at": expires,
		})
	}); err != nil {
		return models.Proposal{}, models.Snapshot{}, err
	}
	return proposal, snap, nil
}

// freshToken calls save with fresh tokens until one sticks: a save
// that fails because another proposal already holds the token retries
// with a new one, and five collisions answer ErrTokenCollision.
func (s Service) freshToken(ctx context.Context, save func(string) error) (string, error) {
	for attempt := 0; attempt < 5; attempt++ {
		token, err := tokens.New()
		if err != nil {
			return "", err
		}
		if err := save(token); err != nil {
			taken, existsErr := model.Query[models.Proposal]().WhereEq("token", token).Exists(ctx)
			if existsErr == nil && taken {
				continue
			}
			return "", err
		}
		return token, nil
	}
	return "", ErrTokenCollision
}

// Revoke gives a shared proposal de baja: the row stays (history
// survives) but the public token answers the same 404 as an unknown
// one. Revoking twice is a no-op.
func (s Service) Revoke(ctx context.Context, workspaceID int64, proposal models.Proposal) (models.Proposal, error) {
	if proposal.WorkspaceID != workspaceID {
		return models.Proposal{}, ErrNotFound
	}
	if !proposal.IsShared() {
		return models.Proposal{}, ErrNotShared
	}
	if proposal.Revoked() {
		return proposal, nil
	}
	now := s.nowTime()
	err := model.Update(ctx, &proposal, db.Values{"revoked_at": now})
	return proposal, err
}

// Duplicate copies any proposal of the workspace into a new draft
// owned by member, with no token and no snapshot. For a shared
// proposal the copy starts from the frozen snapshot input, so what
// was sent is what gets corrected.
func (s Service) Duplicate(ctx context.Context, workspace models.Workspace, member models.WorkspaceMember, source models.Proposal) (models.Proposal, error) {
	if source.WorkspaceID != workspace.ID {
		return models.Proposal{}, ErrNotFound
	}
	input, err := sourceInput(source)
	if err != nil {
		return models.Proposal{}, err
	}
	if _, err := rates.Compare(input); err != nil {
		return models.Proposal{}, err
	}
	in := DraftInput{
		MerchantName: source.MerchantName, TaxStatus: source.TaxStatus, VATBps: source.VATBps,
		Situation: source.Situation, Note: deref(source.Note),
	}
	if source.StatementMonth != nil {
		in.StatementMonth = *source.StatementMonth
	}
	if source.CurrentSource != nil {
		in.CurrentSource = *source.CurrentSource
	}
	return s.storeDraft(ctx, draftFields{
		workspaceID: workspace.ID, agentMemberID: member.ID, planID: source.PlanID,
		in: in, input: input,
	})
}

func sourceInput(p models.Proposal) (rates.Input, error) {
	if p.IsShared() {
		snap, err := p.SnapshotFrom()
		if err != nil {
			return rates.Input{}, err
		}
		return snap.Input, nil
	}
	return p.DecodeInput()
}

// Public is a shared proposal a merchant may open, with its frozen
// snapshot. Expired proposals still resolve, flagged, so the page can
// show their contents with the expiry notice.
type Public struct {
	Proposal models.Proposal
	Snapshot models.Snapshot
	Expired  bool
}

// ResolvePublic loads the proposal behind a public token. Unknown
// tokens, drafts and revoked proposals all answer ErrNotFound, so a
// revoked link is indistinguishable from one that never existed.
// Tokens are globally unique, so resolution is not workspace-scoped.
func (s Service) ResolvePublic(ctx context.Context, token string) (Public, error) {
	proposal, err := model.Query[models.Proposal]().WhereEq("token", token).First(ctx)
	if db.IsNotFound(err) {
		return Public{}, ErrNotFound
	}
	if err != nil {
		return Public{}, err
	}
	if !proposal.IsShared() || proposal.Revoked() {
		return Public{}, ErrNotFound
	}
	snap, err := proposal.SnapshotFrom()
	if err != nil {
		return Public{}, err
	}
	return Public{Proposal: proposal, Snapshot: snap, Expired: proposal.ExpiredAt(s.nowTime())}, nil
}

// Recompute runs the engine over a snapshot's inputs with the waiting
// cost on or off. It never touches the snapshot: the shared proposal
// keeps its frozen result whatever the merchant toggles.
func Recompute(snap models.Snapshot, waiting bool) (rates.Result, error) {
	input := snap.Input
	input.WaitingCost = waiting
	return rates.Compare(input)
}

// AdvanceURL builds the merchant's WhatsApp link: to the gestor while
// they are an active member with a number, otherwise to the
// workspace. Both are read live, because a gestor deactivated after
// sharing must stop receiving "avanzar" messages. Nil when neither
// has a number.
func AdvanceURL(ctx context.Context, snap models.Snapshot, expired bool) (*string, error) {
	member, err := model.Query[models.WorkspaceMember]().
		WhereEq("workspace_id", snap.WorkspaceID).WhereEq("id", snap.AgentMemberID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}
	if err == nil && member.Active && member.Whatsapp != nil {
		url := mustWhatsAppURL(*member.Whatsapp, AdvanceMessage(snap.AgentName, snap.MerchantName, expired))
		return &url, nil
	}

	workspace, err := model.Find[models.Workspace](ctx, snap.WorkspaceID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if workspace.Whatsapp == nil {
		return nil, nil
	}
	url := mustWhatsAppURL(*workspace.Whatsapp, AdvanceMessage(workspace.Name, snap.MerchantName, expired))
	if url == "" {
		return nil, nil
	}
	return &url, nil
}

// AdvanceMessage is what the merchant sends when they tap "Avanzar
// por WhatsApp".
func AdvanceMessage(greeting, merchant string, expired bool) string {
	if expired {
		return fmt.Sprintf("Hola %s, se venció la propuesta para %s. ¿Me mandás una nueva?", greeting, merchant)
	}
	return fmt.Sprintf("Hola %s, vi la propuesta para %s y quiero avanzar.", greeting, merchant)
}

// ShareMessage is the pre-written message the gestor sends with the
// proposal link. A proposal that does not save money never promises
// savings in it.
func ShareMessage(snap models.Snapshot, publicURL string) string {
	if snap.Result.MonthlySavings > 0 {
		return fmt.Sprintf("Hola %s, te dejo la propuesta de %s: %s Con este plan ahorrás %s por mes.",
			snap.MerchantName, snap.WorkspaceName, publicURL, money.Format(snap.Result.MonthlySavings))
	}
	return fmt.Sprintf("Hola %s, te dejo la comparación de costos de %s: %s",
		snap.MerchantName, snap.WorkspaceName, publicURL)
}

// ShareURL wraps ShareMessage in a wa.me link with no number, so
// WhatsApp opens its share picker with the message written.
func ShareURL(snap models.Snapshot, publicURL string) string {
	return phone.ShareURL(ShareMessage(snap, publicURL))
}

func mustWhatsAppURL(digits, text string) string {
	url, err := phone.WhatsAppURL(digits, text)
	if err != nil {
		return ""
	}
	return url
}

func refRate(w models.Workspace) int64 {
	if w.ReferenceRateBps == nil {
		return 0
	}
	return *w.ReferenceRateBps
}

func activePlanRates(ctx context.Context, workspaceID, planID int64) (models.Plan, error) {
	plan, err := model.Query[models.Plan]().
		WhereEq("workspace_id", workspaceID).WhereEq("id", planID).WhereEq("active", true).
		With("rates").First(ctx)
	if db.IsNotFound(err) {
		return models.Plan{}, ErrPlanNotFound
	}
	return plan, err
}

func agentName(ctx context.Context, workspaceID, memberID int64) (string, error) {
	member, err := model.Query[models.WorkspaceMember]().
		WhereEq("workspace_id", workspaceID).WhereEq("id", memberID).With("user").First(ctx)
	if db.IsNotFound(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	name := ""
	if member.User != nil {
		name = member.User.Name
	}
	return name, nil
}

// StatementVAT reports whether every copied statement charge includes
// VAT: true or false when they agree, nil when lines differ or there
// are no charges.
func StatementVAT(input rates.Input) *bool {
	var agreed *bool
	for _, line := range input.Lines {
		if line.Charge == nil {
			continue
		}
		v := line.Charge.IncludesVAT
		if agreed == nil {
			agreed = &v
			continue
		}
		if *agreed != v {
			return nil
		}
	}
	return agreed
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
