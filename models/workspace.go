package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	DefaultBrandColor         = "#0a4dff"
	DefaultValidityDays int64 = 15
)

// Workspace is a POS network, with its brand, plans and people.
type Workspace struct {
	model.Model

	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	LogoPath   *string `json:"-"`
	BrandColor string  `json:"brand_color"`
	// Whatsapp holds international digits, without a plus sign.
	Whatsapp     *string `json:"-"`
	ValidityDays int64   `json:"validity_days"`
	// ReferenceRateBps is the TNA behind the waiting cost.
	ReferenceRateBps *int64    `json:"-"`
	CreatedAt        time.Time `json:"-"`
	UpdatedAt        time.Time `json:"-"`
}

// NewWorkspace returns an unsaved workspace with the default settings.
func NewWorkspace(name string) Workspace {
	return Workspace{Name: name, BrandColor: DefaultBrandColor, ValidityDays: DefaultValidityDays}
}
