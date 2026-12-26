package proposals

import (
	"strings"
	"time"

	"app/internal/brandcolor"
	"app/internal/proposalpdf"
	"app/models"
)

// Disclaimer is the line every surface shows under the table: the
// comparison never includes taxes withheld by third parties.
const Disclaimer = "No incluye retenciones ni percepciones."

// PDFMeta carries what only the proposal row and the request know:
// the sharing dates, the link address and the logo bytes.
type PDFMeta struct {
	SharedAt  *time.Time
	ExpiresAt *time.Time
	Expired   bool
	PublicURL string
	LogoPNG   []byte
}

// BuildPDF renders the frozen snapshot as a one-page PDF. It goes
// through BuildView with the snapshot's own result — never a
// recomputation — so the PDF amounts are the page amounts.
func BuildPDF(snap models.Snapshot, meta PDFMeta) []byte {
	view := BuildView(snap, snap.Result, false)
	doc := proposalpdf.Doc{
		WorkspaceName:       snap.WorkspaceName,
		BrandColor:          snap.BrandColor,
		BrandTextColor:      brandcolor.Text(snap.BrandColor),
		LogoPNG:             meta.LogoPNG,
		MerchantName:        view.MerchantName,
		SituationLabel:      view.SituationLabel,
		SituationDetail:     view.SituationDetail,
		PlanName:            view.PlanName,
		TaxLabel:            view.TaxLabel,
		VATLabel:            view.VATLabel,
		VATNote:             view.VATNote,
		Headline:            view.Headline,
		HeadlineKind:        view.HeadlineKind,
		AnnualLabel:         view.AnnualLabel,
		DaysLabel:           view.DaysLabel,
		CommissionCurrent:   view.Totals.CommissionCurrent,
		CommissionProposed:  view.Totals.CommissionProposed,
		VATCurrent:          view.Totals.VATCurrent,
		VATProposed:         view.Totals.VATProposed,
		TerminalCurrent:     view.Totals.TerminalCurrent,
		TerminalProposed:    view.Totals.TerminalProposed,
		TerminalVATCurrent:  view.Totals.TerminalVATCurrent,
		TerminalVATProposed: view.Totals.TerminalVATProposed,
		TotalCurrent:        view.Totals.TotalCurrent,
		TotalProposed:       view.Totals.TotalProposed,
		MonthlyLabel:        view.MonthlyLabel,
		AgentName:           snap.AgentName,
		Expired:             meta.Expired,
		PublicURL:           meta.PublicURL,
		Disclaimer:          Disclaimer,
	}
	if view.Note != nil {
		doc.Note = *view.Note
	}
	if meta.SharedAt != nil {
		doc.SharedLabel = FormatDateES(*meta.SharedAt)
	}
	if meta.ExpiresAt != nil {
		doc.ExpiresLabel = FormatDateES(*meta.ExpiresAt)
	}
	for _, ln := range view.Lines {
		doc.Lines = append(doc.Lines, proposalpdf.Line{
			Method:       ln.MethodLabel,
			Volume:       ln.VolumeLabel,
			Current:      ln.CurrentLabel,
			Proposed:     ln.ProposedLabel,
			Savings:      ln.SavingsLabel,
			CurrentRate:  ln.CurrentRateLabel,
			ProposedRate: ln.ProposedRateLabel,
		})
	}
	return proposalpdf.Render(doc)
}

// PublicURLString joins an app base URL with a proposal token.
func PublicURLString(base, token string) string {
	return strings.TrimRight(base, "/") + "/p/" + token
}
