package models

import (
	"encoding/json"
	"errors"
	"time"

	"go.laravel.com/model"

	"app/internal/rates"
)

// ProposalStatus is where a proposal stands: a draft the gestor can
// still change, or shared. Sharing freezes the Snapshot and the
// proposal is never edited again; corrections duplicate it.
type ProposalStatus string

const (
	Draft  ProposalStatus = "draft"
	Shared ProposalStatus = "shared"
)

// Situation is where the current costs come from: copied from the
// merchant's settlement statement, or estimated from rates.
type Situation string

const (
	Real      Situation = "real"
	Estimated Situation = "estimated"
)

var ErrNoSnapshot = errors.New("models: proposal has no snapshot")

// Proposal is the comparison between a merchant's current situation
// and a plan. InputJSON holds the draft's engine input; SnapshotJSON
// holds the frozen Snapshot once shared. The public page and any
// later display read only the snapshot.
type Proposal struct {
	model.Model

	ID             int64           `json:"id"`
	WorkspaceID    int64           `json:"-"`
	AgentMemberID  int64           `json:"-"`
	PlanID         *int64          `json:"-"`
	MerchantName   string          `json:"merchant_name"`
	TaxStatus      rates.TaxStatus `json:"tax_status"`
	Situation      Situation       `json:"situation"`
	StatementMonth *string         `json:"statement_month"`
	CurrentSource  *string         `json:"current_source"`
	VATBps         int64           `json:"vat_bps"`
	Note           *string         `json:"note"`
	InputJSON      string          `json:"-"`
	Status         ProposalStatus  `json:"status"`
	Token          *string         `json:"-"`
	SnapshotJSON   *string         `json:"-"`
	SharedAt       *time.Time      `json:"shared_at"`
	ExpiresAt      *time.Time      `json:"expires_at"`
	RevokedAt      *time.Time      `json:"revoked_at"`
	CreatedAt      time.Time       `json:"-"`
	UpdatedAt      time.Time       `json:"-"`

	Workspace *Workspace       `json:"-" model:"belongs_to"`
	Agent     *WorkspaceMember `json:"-" model:"belongs_to"`
	Plan      *Plan            `json:"-" model:"belongs_to"`
}

// IsDraft reports whether the proposal can still be edited.
func (p Proposal) IsDraft() bool { return p.Status == Draft }

// IsShared reports whether the proposal was shared (revoked proposals
// stay shared: the revocation is a mark, not a state change).
func (p Proposal) IsShared() bool { return p.Status == Shared && p.SnapshotJSON != nil }

// Revoked reports whether the gestor gave the link de baja. A revoked
// proposal answers the same 404 as a token that never existed.
func (p Proposal) Revoked() bool { return p.RevokedAt != nil }

// ExpiredAt reports whether the sharing validity ran out at now.
// Expiry is deduced from the date, never stored as a state.
func (p Proposal) ExpiredAt(now time.Time) bool {
	return p.ExpiresAt != nil && !now.Before(*p.ExpiresAt)
}

// AvailableAt reports whether a buyer may open the proposal at now:
// shared, not revoked, and not expired. Expired proposals still show
// their contents with a notice, so the public page checks Revoked and
// ExpiredAt separately instead of using this.
func (p Proposal) AvailableAt(now time.Time) bool {
	return p.IsShared() && p.Token != nil && !p.Revoked() && !p.ExpiredAt(now)
}

// DecodeInput reads the draft's stored engine input.
func (p Proposal) DecodeInput() (rates.Input, error) {
	var in rates.Input
	err := json.Unmarshal([]byte(p.InputJSON), &in)
	return in, err
}

// EncodeInput serializes an engine input for storage.
func EncodeInput(in rates.Input) (string, error) {
	data, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// SnapshotFrom decodes the frozen snapshot, or ErrNoSnapshot on a
// draft.
func (p Proposal) SnapshotFrom() (Snapshot, error) {
	if p.SnapshotJSON == nil {
		return Snapshot{}, ErrNoSnapshot
	}
	var snap Snapshot
	err := json.Unmarshal([]byte(*p.SnapshotJSON), &snap)
	return snap, err
}

// EncodeSnapshot serializes a snapshot for storage.
func EncodeSnapshot(snap Snapshot) (string, error) {
	data, err := json.Marshal(snap)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Snapshot is the frozen copy of a shared proposal: the inputs and
// results of the comparison, the workspace brand, the gestor and the
// sources, exactly as they were when the proposal was shared. Later
// edits to the plan, the logo or the reference rate never reach it.
type Snapshot struct {
	Version        int             `json:"version"`
	MerchantName   string          `json:"merchant_name"`
	TaxStatus      rates.TaxStatus `json:"tax_status"`
	VATBps         int64           `json:"vat_bps"`
	Situation      Situation       `json:"situation"`
	StatementMonth string          `json:"statement_month,omitempty"`
	StatementVAT   *bool           `json:"statement_vat,omitempty"`
	CurrentSource  string          `json:"current_source,omitempty"`
	Note           string          `json:"note,omitempty"`
	PlanName       string          `json:"plan_name"`
	WorkspaceID    int64           `json:"workspace_id"`
	WorkspaceName  string          `json:"workspace_name"`
	LogoPath       *string         `json:"logo_path,omitempty"`
	BrandColor     string          `json:"brand_color"`
	AgentMemberID  int64           `json:"agent_member_id"`
	AgentName      string          `json:"agent_name"`
	AnnualRateBps  *int64          `json:"annual_rate_bps,omitempty"`
	Input          rates.Input     `json:"input"`
	Result         rates.Result    `json:"result"`
}
