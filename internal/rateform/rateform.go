// Package rateform turns the typed rate rows of the admin forms into
// stored rates and back. Percentages are typed with a comma and kept
// in basis points, and a rate without a settlement is never accepted.
package rateform

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/internal/percent"
	"app/internal/rates"
	"app/models"
)

const (
	maxShareBps     = 10_000
	maxInstallments = int64(120)
)

// Input is one rate row as the form sends it. Installments and
// SettlementDays are pointers so a missing field is not read as zero.
type Input struct {
	Method         string `json:"method"`
	Installments   *int64 `json:"installments"`
	SettlementDays *int64 `json:"settlement_days"`
	SettlementUnit string `json:"settlement_unit"`
	Fee            string `json:"fee"`
	Financing      string `json:"financing"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In(rates.Debit, rates.Credit, rates.QR).
			Message("Elegí débito, crédito o QR.")),
		rule.Field(&f.Installments, rule.Required, rule.Between(int64(1), maxInstallments).
			Message("Las cuotas tienen que ser entre 1 y 120.")),
		rule.Field(&f.SettlementDays, rule.Required, rule.Between(int64(0), rates.MaxCalendarDays).
			Message("El plazo tiene que ser entre 0 y 365 días.")),
		rule.Field(&f.SettlementUnit, rule.Required, rule.In(rates.BusinessDays, rates.CalendarDays).
			Message("Elegí días hábiles o corridos.")),
		rule.Field(&f.Fee, rule.Required, percentage),
		rule.Field(&f.Financing, percentage),
	)
}

var percentage = rule.Func(func(_ context.Context, field validation.Field) error {
	bps, err := percent.Parse(field.String())
	if err != nil || bps > maxShareBps {
		return field.Fail("Ingresá un porcentaje entre 0 y 100, con hasta dos decimales.")
	}
	return nil
})

// Parsed is a validated rate row ready to be stored.
type Parsed struct {
	Method         rates.Method
	Installments   int64
	SettlementDays int64
	SettlementUnit rates.DayUnit
	FeeBps         int64
	FinancingBps   int64
}

// Parse reads validated rows into basis points and refuses rows the
// engine would reject: a business-day settlement past 365 calendar
// days, or two rows with the same method, installments and settlement.
// Errors use prefix plus the row path, such as "rates.1.fee".
func Parse(prefix string, inputs []Input) ([]Parsed, validation.Errors) {
	var invalid validation.Errors
	out := make([]Parsed, 0, len(inputs))
	seen := map[string]int{}
	for i, in := range inputs {
		row := prefix + fmt.Sprintf("%d", i)
		parsed := Parsed{
			Method:         rates.Method(in.Method),
			Installments:   deref(in.Installments),
			SettlementDays: deref(in.SettlementDays),
			SettlementUnit: rates.DayUnit(in.SettlementUnit),
		}
		fee, err := percent.Parse(in.Fee)
		if err != nil || fee > maxShareBps {
			invalid.Add(row+".fee", "Ingresá un porcentaje entre 0 y 100, con hasta dos decimales.")
		}
		parsed.FeeBps = fee
		if raw := strings.TrimSpace(in.Financing); raw != "" {
			financing, err := percent.Parse(raw)
			if err != nil || financing > maxShareBps {
				invalid.Add(row+".financing", "Ingresá un porcentaje entre 0 y 100, con hasta dos decimales.")
			}
			parsed.FinancingBps = financing
		}
		settlement := rates.Settlement{Days: parsed.SettlementDays, Unit: parsed.SettlementUnit}
		if (parsed.SettlementUnit == rates.BusinessDays || parsed.SettlementUnit == rates.CalendarDays) &&
			settlement.Calendar() > rates.MaxCalendarDays {
			invalid.Add(row+".settlement_days", "En días hábiles, el plazo no puede superar 260 días.")
		}
		key := fmt.Sprintf("%s|%d|%d|%s", parsed.Method, parsed.Installments, parsed.SettlementDays, parsed.SettlementUnit)
		if first, dup := seen[key]; dup {
			invalid.Add(row+".method", "Ya hay una tasa con este medio, cuotas y plazo (tasa "+fmt.Sprintf("%d", first+1)+").")
		} else {
			seen[key] = i
		}
		out = append(out, parsed)
	}
	return out, invalid
}

// Build creates the stored rate rows for a plan or a preset. Exactly
// one of planID and presetID is set.
func Build(parsed []Parsed, workspaceID int64, planID, presetID *int64) []models.Rate {
	rows := make([]models.Rate, 0, len(parsed))
	for _, p := range parsed {
		rows = append(rows, models.Rate{
			WorkspaceID: workspaceID, PlanID: planID, PresetID: presetID,
			Method: p.Method, Installments: p.Installments,
			SettlementDays: p.SettlementDays, SettlementUnit: p.SettlementUnit,
			FeeBps: p.FeeBps, FinancingBps: p.FinancingBps,
		})
	}
	return rows
}

// Clone copies stored rates onto a new plan or preset.
func Clone(source []models.Rate, workspaceID int64, planID, presetID *int64) []models.Rate {
	rows := make([]models.Rate, 0, len(source))
	for _, r := range source {
		rows = append(rows, models.Rate{
			WorkspaceID: workspaceID, PlanID: planID, PresetID: presetID,
			Method: r.Method, Installments: r.Installments, SettlementDays: r.SettlementDays,
			SettlementUnit: r.SettlementUnit, FeeBps: r.FeeBps, FinancingBps: r.FinancingBps,
		})
	}
	return rows
}

// Draft is a stored rate as the edit form shows it.
type Draft struct {
	Method         string `json:"method"`
	Installments   string `json:"installments"`
	SettlementDays string `json:"settlement_days"`
	SettlementUnit string `json:"settlement_unit"`
	Fee            string `json:"fee"`
	Financing      string `json:"financing"`
}

// Drafts spells stored rates for the edit form.
func Drafts(rows []models.Rate) []Draft {
	sorted := sortedCopy(rows)
	out := make([]Draft, 0, len(sorted))
	for _, r := range sorted {
		financing := ""
		if r.FinancingBps > 0 {
			financing = percent.Format(r.FinancingBps)
		}
		out = append(out, Draft{
			Method: string(r.Method), Installments: fmt.Sprintf("%d", r.Installments),
			SettlementDays: fmt.Sprintf("%d", r.SettlementDays), SettlementUnit: string(r.SettlementUnit),
			Fee: percent.Format(r.FeeBps), Financing: financing,
		})
	}
	return out
}

// View is a stored rate spelled out for a list. Amounts and labels
// arrive formatted from the server.
type View struct {
	Method          string `json:"method"`
	Installments    int64  `json:"installments"`
	SettlementDays  int64  `json:"settlement_days"`
	SettlementUnit  string `json:"settlement_unit"`
	MethodLabel     string `json:"method_label"`
	SettlementLabel string `json:"settlement_label"`
	FeeLabel        string `json:"fee_label"`
	FinancingLabel  string `json:"financing_label"`
}

// Views spells stored rates for display, in a stable order.
func Views(rows []models.Rate) []View {
	sorted := sortedCopy(rows)
	out := make([]View, 0, len(sorted))
	for _, r := range sorted {
		financing := ""
		if r.FinancingBps > 0 {
			financing = percent.Format(r.FinancingBps) + "%"
		}
		out = append(out, View{
			Method: string(r.Method), Installments: r.Installments,
			SettlementDays: r.SettlementDays, SettlementUnit: string(r.SettlementUnit),
			MethodLabel:     methodLabel(r.Method, r.Installments),
			SettlementLabel: settlementLabel(rates.Settlement{Days: r.SettlementDays, Unit: r.SettlementUnit}),
			FeeLabel:        percent.Format(r.FeeBps) + "%",
			FinancingLabel:  financing,
		})
	}
	return out
}

func sortedCopy(rows []models.Rate) []models.Rate {
	out := append([]models.Rate(nil), rows...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if methodRank(a.Method) != methodRank(b.Method) {
			return methodRank(a.Method) < methodRank(b.Method)
		}
		if a.Installments != b.Installments {
			return a.Installments < b.Installments
		}
		if a.SettlementDays != b.SettlementDays {
			return a.SettlementDays < b.SettlementDays
		}
		if a.SettlementUnit != b.SettlementUnit {
			return a.SettlementUnit < b.SettlementUnit
		}
		return a.ID < b.ID
	})
	return out
}

func methodRank(m rates.Method) int {
	switch m {
	case rates.Debit:
		return 0
	case rates.Credit:
		return 1
	case rates.QR:
		return 2
	default:
		return 3
	}
}

func methodLabel(method rates.Method, installments int64) string {
	switch method {
	case rates.Debit:
		return "Débito"
	case rates.QR:
		return "QR"
	case rates.Credit:
		if installments <= 1 {
			return "Crédito en un pago"
		}
		return fmt.Sprintf("Crédito en %d cuotas", installments)
	default:
		return string(method)
	}
}

func settlementLabel(s rates.Settlement) string {
	unit := "días corridos"
	one := "1 día corrido"
	if s.Unit == rates.BusinessDays {
		unit = "días hábiles"
		one = "1 día hábil"
	}
	if s.Days == 1 {
		return one
	}
	return fmt.Sprintf("%d %s", s.Days, unit)
}

func deref(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
