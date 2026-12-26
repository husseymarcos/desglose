package proposals

import (
	"fmt"
	"time"

	"app/internal/money"
	"app/internal/percent"
	"app/internal/rates"
	"app/models"
)

// View is a snapshot spelled out for a screen. Every amount is
// already formatted by the server; pages display, never calculate.
type View struct {
	MerchantName    string     `json:"merchant_name"`
	Note            *string    `json:"note"`
	PlanName        string     `json:"plan_name"`
	SituationLabel  string     `json:"situation_label"`
	SituationDetail string     `json:"situation_detail"`
	TaxLabel        string     `json:"tax_label"`
	VATLabel        string     `json:"vat_label"`
	VATNote         string     `json:"vat_note,omitempty"`
	Headline        string     `json:"headline"`
	HeadlineKind    string     `json:"headline_kind"`
	MonthlyLabel    string     `json:"monthly_label"`
	AnnualLabel     string     `json:"annual_label"`
	DaysLabel       string     `json:"days_label"`
	WaitingOn       bool       `json:"waiting_on"`
	AnnualRateLabel *string    `json:"annual_rate_label"`
	Lines           []LineView `json:"lines"`
	Totals          TotalsView `json:"totals"`
}

// LineView is one payment method in the Hoy / Propuesta table.
type LineView struct {
	MethodLabel       string `json:"method_label"`
	VolumeLabel       string `json:"volume_label"`
	CurrentLabel      string `json:"current_label"`
	ProposedLabel     string `json:"proposed_label"`
	SavingsLabel      string `json:"savings_label"`
	CurrentRateLabel  string `json:"current_rate_label"`
	ProposedRateLabel string `json:"proposed_rate_label"`
}

// TotalsView breaks each side's total into its parts, so the table
// ties out: commissions + waiting + terminal fee (+ its VAT when VAT
// is a cost) = total.
type TotalsView struct {
	CommissionCurrent   string `json:"commission_current"`
	CommissionProposed  string `json:"commission_proposed"`
	VATCurrent          string `json:"vat_current"`
	VATProposed         string `json:"vat_proposed"`
	WaitingCurrent      string `json:"waiting_current,omitempty"`
	WaitingProposed     string `json:"waiting_proposed,omitempty"`
	TerminalCurrent     string `json:"terminal_current"`
	TerminalProposed    string `json:"terminal_proposed"`
	TerminalVATCurrent  string `json:"terminal_vat_current"`
	TerminalVATProposed string `json:"terminal_vat_proposed"`
	TotalCurrent        string `json:"total_current"`
	TotalProposed       string `json:"total_proposed"`
}

// BuildView spells a snapshot and one of its results (the frozen one,
// or a recomputation with the waiting cost toggled) for display.
func BuildView(snap models.Snapshot, res rates.Result, waiting bool) View {
	view := View{
		MerchantName: snap.MerchantName,
		PlanName:     snap.PlanName,
		VATLabel:     percent.Format(snap.VATBps) + "%",
		WaitingOn:    waiting,
	}
	if snap.Note != "" {
		view.Note = &snap.Note
	}
	view.SituationLabel, view.SituationDetail = situationLabels(snap)
	view.TaxLabel = TaxLabel(snap.TaxStatus)
	if snap.TaxStatus == rates.ResponsableInscripto {
		view.VATNote = "Como responsable inscripto, el IVA se muestra aparte y no entra en el ahorro."
	}
	if snap.AnnualRateBps != nil {
		label := percent.Format(*snap.AnnualRateBps) + "% anual"
		view.AnnualRateLabel = &label
	}

	switch {
	case res.MonthlySavings > 0:
		view.HeadlineKind = "saving"
		view.Headline = "Ahorrás " + money.Format(res.MonthlySavings) + " por mes"
		view.AnnualLabel = "Una proyección de " + money.Format(res.AnnualSavings) + " en 12 meses"
	case res.MonthlySavings < 0:
		view.HeadlineKind = "extra"
		view.Headline = "Con el plan pagás " + money.Format(-res.MonthlySavings) + " más por mes"
		view.AnnualLabel = "Son " + money.Format(-res.AnnualSavings) + " más en 12 meses (proyección)"
	default:
		view.HeadlineKind = "same"
		view.Headline = "Pagás lo mismo que hoy: " + money.Format(res.Current.Total) + " por mes"
		view.AnnualLabel = "La proyección anual queda igual."
	}
	view.MonthlyLabel = money.Signed(res.MonthlySavings)
	view.DaysLabel = daysLabel(res.DaysGainedTenths)

	for _, line := range res.Lines {
		if line.Volume == 0 {
			continue
		}
		view.Lines = append(view.Lines, LineView{
			MethodLabel:       methodLabel(line.Method, line.Installments),
			VolumeLabel:       money.Format(line.Volume),
			CurrentLabel:      money.Format(line.Current.Total),
			ProposedLabel:     money.Format(line.Proposed.Total),
			SavingsLabel:      money.Signed(line.Savings),
			CurrentRateLabel:  rateLabel(line.Current),
			ProposedRateLabel: rateLabel(line.Proposed),
		})
	}

	view.Totals = TotalsView{
		CommissionCurrent:   money.Format(res.Current.Fee + res.Current.Financing),
		CommissionProposed:  money.Format(res.Proposed.Fee + res.Proposed.Financing),
		VATCurrent:          money.Format(res.Current.VAT - res.Current.TerminalVAT),
		VATProposed:         money.Format(res.Proposed.VAT - res.Proposed.TerminalVAT),
		TerminalCurrent:     money.Format(res.Current.TerminalFee),
		TerminalProposed:    money.Format(res.Proposed.TerminalFee),
		TerminalVATCurrent:  money.Format(res.Current.TerminalVAT),
		TerminalVATProposed: money.Format(res.Proposed.TerminalVAT),
		TotalCurrent:        money.Format(res.Current.Total),
		TotalProposed:       money.Format(res.Proposed.Total),
	}
	if waiting {
		view.Totals.WaitingCurrent = money.Format(res.Current.Waiting)
		view.Totals.WaitingProposed = money.Format(res.Proposed.Waiting)
	}
	return view
}

func situationLabels(snap models.Snapshot) (string, string) {
	if snap.Situation == models.Real {
		label := "Calculado sobre tu liquidación"
		if snap.StatementMonth != "" {
			label += " de " + snap.StatementMonth
		}
		detail := "Copiamos la comisión de tu liquidación."
		if snap.StatementVAT != nil {
			if *snap.StatementVAT {
				detail = "Copiamos la comisión de tu liquidación, con IVA incluido."
			} else {
				detail = "Copiamos la comisión de tu liquidación, sin IVA."
			}
		}
		return label, detail
	}
	detail := "Tasas actuales estimadas."
	if snap.CurrentSource != "" {
		detail = "Tasas actuales según " + snap.CurrentSource + "."
	}
	return "Estimado", detail
}

// TaxLabel spells a merchant's tax condition in Spanish.
func TaxLabel(status rates.TaxStatus) string {
	switch status {
	case rates.Monotributista:
		return "Monotributista"
	case rates.Exempt:
		return "Exento"
	case rates.ResponsableInscripto:
		return "Responsable inscripto"
	default:
		return string(status)
	}
}

func daysLabel(tenths int64) string {
	switch {
	case tenths > 0:
		return "Cobrás en promedio " + tenthsText(tenths) + " días antes"
	case tenths < 0:
		return "Cobrás en promedio " + tenthsText(-tenths) + " días más tarde"
	default:
		return "El plazo promedio de acreditación no cambia"
	}
}

// tenthsText writes tenths of a day with a comma: 15 becomes "1,5".
func tenthsText(tenths int64) string {
	if tenths%10 == 0 {
		return fmt.Sprintf("%d", tenths/10)
	}
	return fmt.Sprintf("%d,%d", tenths/10, tenths%10)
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

func rateLabel(cost rates.Cost) string {
	if cost.Rate == nil {
		return ""
	}
	r := cost.Rate
	label := percent.Format(r.FeeBps) + "% de arancel"
	if r.FinancingBps > 0 {
		label += " + " + percent.Format(r.FinancingBps) + "% financiero"
	}
	label += " · " + settlementLabel(r.Settlement)
	if cost.RateDeduced {
		label = "Tasa deducida de tu liquidación: " + label
	}
	return label
}

// StatusLabel spells where a proposal stands at now, in the
// gestor's words. Expiry is deduced from the date.
func StatusLabel(p models.Proposal, now time.Time) string {
	switch {
	case p.IsDraft():
		return "Borrador"
	case p.Revoked():
		return "Dada de baja"
	case p.ExpiredAt(now):
		return "Vencida"
	default:
		return "Compartida"
	}
}

var monthsES = [...]string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// FormatDateES writes a date in Spanish: "2 de enero de 2027".
func FormatDateES(t time.Time) string {
	return fmt.Sprintf("%d de %s de %d", t.Day(), monthsES[t.Month()-1], t.Year())
}

// FormatDateTimeES writes a date and time in Spanish: "2 de enero de
// 2027, 14:32".
func FormatDateTimeES(t time.Time) string {
	return fmt.Sprintf("%s, %s", FormatDateES(t), t.Format("15:04"))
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
