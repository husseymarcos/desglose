package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/internal/rates"
)

// PresetStaleDays is how old a preset's source may be before the UI
// warns that it should be reviewed.
const PresetStaleDays = 90

// Preset is a competitor's rates, with the source and date they came
// from. It is a starting point, never a truth: quoting a preset is
// always an estimate. Archived presets (Active=false) stay on record.
type Preset struct {
	model.Model

	ID               int64     `json:"id"`
	WorkspaceID      int64     `json:"-"`
	Competitor       string    `json:"competitor"`
	TerminalFeeCents int64     `json:"terminal_fee_cents"`
	Source           string    `json:"source"`
	DatedOn          date.Date `json:"dated_on"`
	Active           bool      `json:"active"`
	CreatedAt        time.Time `json:"-"`
	UpdatedAt        time.Time `json:"-"`

	Rates []Rate `json:"rates,omitzero" model:"has_many"`
}

// EngineOffer returns the preset's rates and terminal fee as one side
// of a comparison.
func (p Preset) EngineOffer() rates.Offer {
	out := rates.Offer{TerminalFee: p.TerminalFeeCents}
	for _, r := range p.Rates {
		out.Rates = append(out.Rates, r.Engine())
	}
	return out
}

// StaleOn reports whether the source is more than PresetStaleDays old
// on the given day.
func (p Preset) StaleOn(today date.Date) bool {
	return today.DaysUntil(p.DatedOn) < -PresetStaleDays
}
