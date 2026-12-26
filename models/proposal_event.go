package models

import (
	"time"

	"go.laravel.com/model"
)

// ProposalEventType is one thing a merchant did with a shared
// proposal. Simulated and PDF are recorded by the server when those
// surfaces run; Opened and WhatsApp arrive as browser beacons.
type ProposalEventType string

const (
	EventOpened    ProposalEventType = "opened"
	EventSimulated ProposalEventType = "simulated"
	EventPDF       ProposalEventType = "pdf"
	EventWhatsApp  ProposalEventType = "whatsapp"
)

// ProposalEvent is one recorded activity on a shared proposal. It
// stores only the hash of the visitor's random visit cookie: no IP
// address and nothing identifying the visitor is kept. Activity says
// a link was opened, never who opened it.
type ProposalEvent struct {
	model.Model

	ID          int64             `json:"id"`
	WorkspaceID int64             `json:"-"`
	ProposalID  int64             `json:"proposal_id"`
	Type        ProposalEventType `json:"type"`
	VisitHash   string            `json:"-"`
	OccurredAt  time.Time         `json:"occurred_at"`

	Workspace *Workspace `json:"-" model:"belongs_to"`
	Proposal  *Proposal  `json:"-" model:"belongs_to"`
}
