// Package proposalpdf renders a shared proposal as a one-page A4 PDF
// in pure Go, with Geist embedded. It draws only what it is handed:
// every amount arrives pre-formatted from the frozen snapshot, so
// the PDF can never disagree with the public page.
package proposalpdf

import (
	"strings"
	"unicode"
)

// Line is one payment method row, amounts already formatted.
type Line struct {
	Method       string
	Volume       string
	Current      string
	Proposed     string
	Savings      string
	CurrentRate  string
	ProposedRate string
}

// Doc is the whole page. Texts are in Spanish, amounts formatted.
type Doc struct {
	WorkspaceName  string
	BrandColor     string // #rrggbb of the workspace
	BrandTextColor string // readable text color on BrandColor
	LogoPNG        []byte // nil or invalid draws the initial tile

	MerchantName        string
	SituationLabel      string
	SituationDetail     string
	PlanName            string
	TaxLabel            string
	VATLabel            string
	VATNote             string
	Headline            string
	HeadlineKind        string // saving, same or extra (hero colors)
	AnnualLabel         string
	DaysLabel           string
	Note                string
	Lines               []Line
	CommissionCurrent   string
	CommissionProposed  string
	VATCurrent          string
	VATProposed         string
	TerminalCurrent     string
	TerminalProposed    string
	TerminalVATCurrent  string
	TerminalVATProposed string
	TotalCurrent        string
	TotalProposed       string
	MonthlyLabel        string

	AgentName    string
	SharedLabel  string
	ExpiresLabel string
	Expired      bool
	PublicURL    string
	Disclaimer   string
}

const (
	topY        = 38.0
	bottomY     = pageH - 58.0
	headerH     = 32.0
	headerLineY = 80.0
)

// FileName returns the download name: "Propuesta <Comercio>.pdf"
// with characters that are invalid in file names removed.
func FileName(merchant string) string {
	var b strings.Builder
	for _, r := range merchant {
		if r < 32 || r == 127 || strings.ContainsRune(`\/:*?"<>|`, r) {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
	}
	name := strings.Join(strings.Fields(b.String()), " ")
	name = strings.Trim(name, " .")
	if name == "" {
		return "Propuesta.pdf"
	}
	for len("Propuesta "+name+".pdf") > 200 {
		runes := []rune(name)
		name = string(runes[:len(runes)-1])
	}
	name = strings.Trim(name, " .")
	if name == "" {
		return "Propuesta.pdf"
	}
	return "Propuesta " + name + ".pdf"
}

func (doc Doc) brand() rgb {
	if c, ok := parseHexColor(doc.BrandColor); ok {
		return c
	}
	return colorBrand
}

func (doc Doc) brandText() rgb {
	if c, ok := parseHexColor(doc.BrandTextColor); ok {
		return c
	}
	return colorWhite
}

func firstInitial(s string) string {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return strings.ToUpper(string(r))
		}
	}
	return "?"
}

// Render draws doc on a single A4 page.
func Render(doc Doc) []byte {
	b := &builder{}
	renderHeader(b, doc)
	y := headerLineY + 12
	if doc.Expired {
		y = renderExpired(b, doc, y) + 14
	}
	y = renderTitle(b, doc, y)
	y = renderMeta(b, doc, y)
	y = renderHero(b, doc, y+10)
	y = renderBody(b, doc, y+12)
	renderFooter(b, doc)
	return b.assemble(doc.LogoPNG)
}

func renderHeader(b *builder, doc Doc) {
	x := margin
	if lw, lh, ok := imageSizeOf(doc.LogoPNG); ok {
		scale := 32.0 / float64(lh)
		if w := float64(lw) * scale; w > 150 {
			scale = 150 / float64(lw)
		}
		dw, dh := float64(lw)*scale, float64(lh)*scale
		b.image("Logo", x, topY+(headerH-dh)/2, dw, dh)
		x += dw + 10
	} else {
		b.fillRound(x, topY+1, 30, 30, 8, doc.brand())
		st := style{medium, 15, doc.brandText(), 0}
		initial := firstInitial(doc.WorkspaceName)
		b.text(x+15-st.width(initial)/2, st.baseline(topY+1, 30), st, initial)
		x += 40
	}
	name := style{medium, 13, colorInk, -0.02}
	b.text(x, name.baseline(topY, headerH), name, name.fit(doc.WorkspaceName, margin+usableW-x))
	b.line(margin, headerLineY, margin+usableW, headerLineY, colorLine, 0.9)
}

func expiredMessage(doc Doc) string {
	if doc.ExpiresLabel != "" {
		return "Esta propuesta venció el " + doc.ExpiresLabel + ". Pedí una nueva por WhatsApp a quien te la mandó."
	}
	return "Esta propuesta venció. Pedí una nueva por WhatsApp a quien te la mandó."
}

func renderExpired(b *builder, doc Doc, y float64) float64 {
	st := style{regular, 9.5, colorDanger, 0}
	lines := st.wrapCap(expiredMessage(doc), usableW-28, 2)
	h := 12 + float64(len(lines))*13 + 11
	b.fillRound(margin, y, usableW, h, 10, colorWhite)
	b.strokeRound(margin, y, usableW, h, 10, colorDanger, 1.0)
	for i, line := range lines {
		b.text(margin+14, y+12+10+float64(i)*13, st, line)
	}
	return y + h
}

func renderTitle(b *builder, doc Doc, y float64) float64 {
	title := style{medium, 19, colorInk, -0.02}
	titleLines := title.wrapCap("Propuesta para "+doc.MerchantName, usableW, 2)
	for i, line := range titleLines {
		b.text(margin, y+19+float64(i)*21, title, line)
	}
	y += float64(len(titleLines)) * 21
	y += 4
	sit := style{regular, 9.5, colorMuted, 0}
	text := doc.SituationLabel
	if doc.SituationDetail != "" {
		if text != "" {
			text += ". "
		}
		text += doc.SituationDetail
	}
	for _, line := range sit.wrapCap(text, usableW, 3) {
		b.text(margin, y+10, sit, line)
		y += 12
	}
	return y + 4
}

func dash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func renderMeta(b *builder, doc Doc, y float64) float64 {
	agent := doc.AgentName
	if strings.TrimSpace(agent) == "" {
		agent = doc.WorkspaceName
	}
	validez := "—"
	if doc.ExpiresLabel != "" {
		if doc.Expired {
			validez = "Venció el " + doc.ExpiresLabel
		} else {
			validez = "Vence el " + doc.ExpiresLabel
		}
	}
	cols := []struct{ label, value string }{
		{"FECHA", dash(doc.SharedLabel)},
		{"VALIDEZ", validez},
		{"GESTOR", dash(agent)},
		{"PLAN", dash(doc.PlanName)},
		{"CONDICIÓN FISCAL", dash(doc.TaxLabel)},
		{"IVA", dash(doc.VATLabel)},
	}
	colW := usableW / 3
	labelSt := style{regular, 7.5, colorMuted, 0.06}
	valueSt := style{medium, 10.5, colorInk, 0}
	for i, c := range cols {
		x := margin + float64(i%3)*colW
		rowY := y + float64(i/3)*32
		b.text(x, rowY+8, labelSt, c.label)
		b.text(x, rowY+22, valueSt, valueSt.fit(c.value, colW-12))
	}
	y += 2*32 + 4
	b.line(margin, y, margin+usableW, y, colorLine, 0.9)
	return y + 4
}

func renderHero(b *builder, doc Doc, y float64) float64 {
	labelSt := style{medium, 9.5, colorInk, 0}
	headSt := style{medium, 22, colorInk, -0.02}
	subSt := style{regular, 10, colorInk, 0}
	headLines := headSt.wrapCap(doc.Headline, usableW-44, 2)
	annualLines := subSt.wrapCap(doc.AnnualLabel, usableW-44, 2)
	daysLines := subSt.wrapCap(doc.DaysLabel, usableW-44, 2)
	h := 14 + 10 + 6 + float64(len(headLines))*26 + 3 +
		float64(len(annualLines))*13 + float64(len(daysLines))*13 + 12
	switch doc.HeadlineKind {
	case "saving":
		b.fillRound(margin, y, usableW, h, 14, colorMint)
	default:
		b.fillRound(margin, y, usableW, h, 14, colorWhite)
		stroke := colorLine
		if doc.HeadlineKind == "extra" {
			stroke = colorDanger
		}
		b.strokeRound(margin, y, usableW, h, 14, stroke, 1.0)
	}
	cy := y + 14
	b.text(margin+22, cy+9, labelSt, "Ahorro por mes")
	cy += 10 + 6
	for _, line := range headLines {
		b.text(margin+22, cy+21, headSt, line)
		cy += 26
	}
	cy += 3
	for _, line := range annualLines {
		b.text(margin+22, cy+10, subSt, line)
		cy += 13
	}
	for _, line := range daysLines {
		b.text(margin+22, cy+10, subSt, line)
		cy += 13
	}
	return y + h
}

func signedColor(s string) rgb {
	switch {
	case strings.HasPrefix(s, "+"):
		return colorSaving
	case strings.HasPrefix(s, "-"):
		return colorDanger
	default:
		return colorInk
	}
}

type lineLayout struct {
	method    []string
	curRates  []string
	propRates []string
	rowH      float64
	line      Line
}

func layoutLines(doc Doc, rateCap, methodCap int, methodW float64) []lineLayout {
	methodSt := style{medium, 9.5, colorInk, 0}
	rateSt := style{regular, 7.8, colorMuted, 0}
	layouts := make([]lineLayout, 0, len(doc.Lines))
	for _, ln := range doc.Lines {
		ll := lineLayout{line: ln}
		ll.method = methodSt.wrap(ln.Method, methodW)
		if len(ll.method) > methodCap {
			ll.method = ll.method[:methodCap]
			ll.method[methodCap-1] = methodSt.fit(ll.method[methodCap-1], methodW)
		}
		if rateCap > 0 {
			if ln.CurrentRate != "" {
				ll.curRates = rateSt.wrapCap("Hoy: "+ln.CurrentRate, methodW, rateCap)
			}
			if ln.ProposedRate != "" {
				ll.propRates = rateSt.wrapCap("Plan: "+ln.ProposedRate, methodW, rateCap)
			}
		}
		rateLines := len(ll.curRates) + len(ll.propRates)
		ll.rowH = 13 + float64(len(ll.method))*11.5 + float64(rateLines)*9.5
		if ll.rowH < 28 {
			ll.rowH = 28
		}
		layouts = append(layouts, ll)
	}
	return layouts
}

func tableHeight(layouts []lineLayout) float64 {
	h := 22.0 + 4*21 + 27
	for _, ll := range layouts {
		h += ll.rowH
	}
	return h
}

var colFracs = []float64{0.34, 0.17, 0.17, 0.17, 0.15}

func colWidths() []float64 {
	inner := usableW - 24
	widths := make([]float64, len(colFracs))
	for i, f := range colFracs {
		widths[i] = f * inner
	}
	return widths
}

// moneyFit draws s right-aligned, shrinking the type until it fits
// so long amounts never push a column over.
func (b *builder) moneyFit(xRight, y float64, st style, dim rgb, s string, maxW float64) {
	for st.width(s) > maxW && st.size > 7.5 {
		st.size--
		dim = dim.mix(colorWhite, 0.15)
	}
	b.money(xRight, y, st, dim, s, true)
}

func renderBody(b *builder, doc Doc, y float64) float64 {
	widths := colWidths()
	methodW := widths[0] - 8

	noteSt := style{regular, 8.8, colorMuted, 0}
	vatLines := noteSt.wrapCap(doc.VATNote, usableW, 2)
	disclaimerLines := noteSt.wrapCap(doc.Disclaimer, usableW, 2)
	urlSt := style{regular, 9, colorBrand, 0}
	urlLines := urlSt.wrapCap(doc.PublicURL, usableW, 2)

	postH := 0.0
	if len(vatLines) > 0 {
		postH += float64(len(vatLines))*12 + 6
	}
	if len(disclaimerLines) > 0 {
		postH += float64(len(disclaimerLines))*12 + 6
	}
	if doc.PublicURL != "" {
		postH += 10 + 12 + float64(len(urlLines))*12.5
	}

	// Pick the densest layout that still fits the page. A present
	// note keeps at least two lines when any attempt allows it;
	// rate lines give way before the note disappears.
	const tableTitleH = 22.0
	const noteGap = 14.0
	const noteFixed = 31.0
	const noteLineH = 11.5
	hasNote := strings.TrimSpace(doc.Note) != ""
	noteAvail := func(th float64) int {
		free := bottomY - (y + tableTitleH + th + postH) - noteGap - noteFixed
		if free < 0 {
			return -1
		}
		return int(free / noteLineH)
	}
	attempts := []struct{ rateCap, methodCap, noteMin int }{
		{2, 2, 2}, {1, 2, 2}, {2, 2, 1}, {1, 2, 1}, {2, 2, 0}, {1, 2, 0}, {0, 2, 0}, {0, 1, 0},
	}
	var layouts []lineLayout
	for _, att := range attempts {
		ls := layoutLines(doc, att.rateCap, att.methodCap, methodW)
		layouts = ls
		if !hasNote || noteAvail(tableHeight(ls)) >= att.noteMin {
			if y+tableTitleH+tableHeight(ls)+postH <= bottomY || att.rateCap == 0 && att.methodCap == 1 {
				break
			}
		}
	}
	th := tableHeight(layouts)

	if hasNote {
		if maxLines := noteAvail(th); maxLines > 0 {
			bodySt := style{regular, 9, colorInk, 0}
			lines := bodySt.wrapCap(doc.Note, usableW-28, maxLines)
			h := noteFixed + float64(len(lines))*noteLineH
			b.strokeRound(margin, y, usableW, h, 10, colorLine, 0.9)
			b.text(margin+14, y+19, style{medium, 10, colorInk, 0}, "Nota de quien te la mandó")
			for i, line := range lines {
				b.text(margin+14, y+32+float64(i)*noteLineH, bodySt, line)
			}
			y += h + noteGap
		}
	}
	return renderTable(b, doc, y, layouts, widths, vatLines, disclaimerLines, urlLines)
}

func renderTable(b *builder, doc Doc, y float64, layouts []lineLayout, widths []float64, vatLines, disclaimerLines, urlLines []string) float64 {
	titleSt := style{medium, 12.5, colorInk, -0.02}
	b.text(margin, y+14, titleSt, "Hoy comparado con el plan")
	b.textRight(margin+usableW, y+14, style{regular, 8.5, colorMuted, 0}, "Valores por mes")
	y += 22

	th := tableHeight(layouts)
	top := y
	rowsH := th - 22 - 4*21 - 27
	xs := make([]float64, len(widths))
	x := margin + 12
	for i, w := range widths {
		xs[i] = x
		x += w
	}
	right := func(i int) float64 { return xs[i] + widths[i] - 4 }

	// Tinted totals, clipped to the rounded table.
	b.ops("q %s W n\n", roundPath(margin, top, usableW, th, 12))
	b.fillRect(margin, top+22+rowsH, usableW, 4*21+27, colorSurface.mix(colorWhite, 0.35))
	b.ops("Q\n")

	headSt := style{regular, 8, colorMuted, 0}
	heads := []string{"Medio de pago", "Volumen por mes", "Hoy", "Propuesta", "Diferencia"}
	b.text(xs[0], headSt.baseline(top+2, 20), headSt, heads[0])
	for i := 1; i < len(heads); i++ {
		b.textRight(right(i), headSt.baseline(top+2, 20), headSt, heads[i])
	}

	methodSt := style{medium, 9.5, colorInk, 0}
	rateSt := style{regular, 7.8, colorMuted, 0}
	amountSt := style{regular, 9.5, colorInk, 0}
	dim := colorSubtle
	rowTop := top + 22
	for _, ll := range layouts {
		b.line(margin, rowTop, margin+usableW, rowTop, colorLine, 0.75)
		base := rowTop + 7
		for _, line := range ll.method {
			b.text(xs[0], base+9, methodSt, line)
			base += 11.5
		}
		base += 1
		for _, line := range ll.curRates {
			b.text(xs[0], base+7.5, rateSt, line)
			base += 9.5
		}
		for _, line := range ll.propRates {
			b.text(xs[0], base+7.5, rateSt, line)
			base += 9.5
		}
		mid := amountSt.baseline(rowTop+3, ll.rowH-4)
		b.moneyFit(right(1), mid, amountSt, dim, ll.line.Volume, widths[1]-6)
		b.moneyFit(right(2), mid, amountSt, dim, ll.line.Current, widths[2]-6)
		b.moneyFit(right(3), mid, amountSt, dim, ll.line.Proposed, widths[3]-6)
		diffSt := style{medium, 9.5, signedColor(ll.line.Savings), 0}
		b.moneyFit(right(4), mid, diffSt, diffSt.color.mix(colorWhite, 0.4), ll.line.Savings, widths[4]-6)
		rowTop += ll.rowH
	}

	totals := []struct{ label, cur, prop string }{
		{"Comisiones", doc.CommissionCurrent, doc.CommissionProposed},
		{"IVA (" + doc.VATLabel + ")", doc.VATCurrent, doc.VATProposed},
		{"Abono de la terminal", doc.TerminalCurrent, doc.TerminalProposed},
		{"IVA del abono", doc.TerminalVATCurrent, doc.TerminalVATProposed},
	}
	labelSt := style{regular, 8.8, colorMuted, 0}
	for _, t := range totals {
		b.line(margin, rowTop, margin+usableW, rowTop, colorLine, 0.75)
		base := amountSt.baseline(rowTop, 21)
		b.text(xs[0], base, labelSt, t.label)
		b.moneyFit(right(2), base, amountSt, dim, t.cur, widths[2]-6)
		b.moneyFit(right(3), base, amountSt, dim, t.prop, widths[3]-6)
		rowTop += 21
	}

	b.line(margin, rowTop, margin+usableW, rowTop, colorInk.mix(colorWhite, 0.55), 1.2)
	totalSt := style{medium, 10, colorInk, 0}
	base := totalSt.baseline(rowTop, 27)
	b.text(xs[0], base, totalSt, "Total por mes")
	b.moneyFit(right(2), base, totalSt, dim, doc.TotalCurrent, widths[2]-6)
	b.moneyFit(right(3), base, totalSt, dim, doc.TotalProposed, widths[3]-6)
	monthlySt := style{medium, 10, signedColor(doc.MonthlyLabel), 0}
	b.moneyFit(right(4), base, monthlySt, monthlySt.color.mix(colorWhite, 0.4), doc.MonthlyLabel, widths[4]-6)
	rowTop += 27

	b.strokeRound(margin, top, usableW, th, 12, colorLine, 0.9)
	y = top + th + 14

	noteSt := style{regular, 8.8, colorMuted, 0}
	for _, line := range vatLines {
		b.text(margin, y+9, noteSt, line)
		y += 12
	}
	if len(vatLines) > 0 {
		y += 6
	}
	for _, line := range disclaimerLines {
		b.text(margin, y+9, noteSt, line)
		y += 12
	}
	if len(disclaimerLines) > 0 {
		y += 6
	}
	if doc.PublicURL != "" {
		y += 10
		b.text(margin, y+10, style{medium, 9.5, colorInk, 0}, "Ver la propuesta")
		y += 12
		for _, line := range urlLines {
			b.text(margin, y+10, style{regular, 9, colorBrand, 0}, line)
			y += 12.5
		}
	}
	return y
}

func renderFooter(b *builder, doc Doc) {
	st := style{regular, 7.5, colorMuted.mix(colorWhite, 0.2), 0}
	base := pageH - 30
	left := st.fit(doc.WorkspaceName+" · Propuesta para "+doc.MerchantName, usableW-180)
	b.text(margin, base, st, left)
	right := "Hecha con Desglose"
	tw := st.width(right)
	iconX := pageW - margin - tw - 5 - 12
	b.image("Icon", iconX, base-9, 12, 12)
	b.text(iconX+17, base, st, right)
}
