package models

import (
	"time"

	"go.laravel.com/model"

	"app/internal/rates"
)

// Plan is the set of rates a workspace offers. Archived plans
// (Active=false) stay on record because shared proposals name them.
type Plan struct {
	model.Model

	ID               int64     `json:"id"`
	WorkspaceID      int64     `json:"-"`
	Name             string    `json:"name"`
	TerminalFeeCents int64     `json:"terminal_fee_cents"`
	Active           bool      `json:"active"`
	CreatedAt        time.Time `json:"-"`
	UpdatedAt        time.Time `json:"-"`

	Rates []Rate `json:"rates,omitzero" model:"has_many"`
}

// Rate is one stored rate of a plan or a preset: a payment method,
// installments and a settlement, with its fee and financing in basis
// points. A rate without a settlement cannot be stored: the engine
// rejects it. Exactly one of PlanID or PresetID is set.
type Rate struct {
	model.Model

	ID             int64         `json:"id"`
	WorkspaceID    int64         `json:"-"`
	PlanID         *int64        `json:"-"`
	PresetID       *int64        `json:"-"`
	Method         rates.Method  `json:"method"`
	Installments   int64         `json:"installments"`
	SettlementDays int64         `json:"settlement_days"`
	SettlementUnit rates.DayUnit `json:"settlement_unit"`
	FeeBps         int64         `json:"fee_bps"`
	FinancingBps   int64         `json:"financing_bps"`
	CreatedAt      time.Time     `json:"-"`
	UpdatedAt      time.Time     `json:"-"`

	Plan   *Plan   `json:"-" model:"belongs_to"`
	Preset *Preset `json:"-" model:"belongs_to"`
}

// Engine returns the rate as the calculation engine sees it.
func (r Rate) Engine() rates.Rate {
	return rates.Rate{
		Method:       r.Method,
		Installments: r.Installments,
		Settlement:   rates.Settlement{Days: r.SettlementDays, Unit: r.SettlementUnit},
		FeeBps:       r.FeeBps,
		FinancingBps: r.FinancingBps,
	}
}

// EngineOffer returns the plan's rates and terminal fee as one side of
// a comparison.
func (p Plan) EngineOffer() rates.Offer {
	out := rates.Offer{TerminalFee: p.TerminalFeeCents}
	for _, r := range p.Rates {
		out.Rates = append(out.Rates, r.Engine())
	}
	return out
}
