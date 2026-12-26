package proposalpdf

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
)

// pdfText extracts the drawn strings of the content stream as
// UTF-8, the way a reader copying the page would see them.
func pdfText(t *testing.T, pdf []byte) string {
	t.Helper()
	var parts []string
	for _, seg := range bytes.Split(pdf, []byte("stream\n")) {
		if end := bytes.Index(seg, []byte("\nendstream")); end >= 0 {
			seg = seg[:end]
		}
		if !bytes.Contains(seg, []byte("BT /F")) {
			continue
		}
		for _, raw := range literalStrings(seg) {
			text, err := charmap.Windows1252.NewDecoder().String(string(raw))
			if err != nil {
				t.Fatal(err)
			}
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

func literalStrings(b []byte) [][]byte {
	var out [][]byte
	i := 0
	for i < len(b) {
		if b[i] != '(' {
			i++
			continue
		}
		var sb strings.Builder
		depth := 1
		i++
		for i < len(b) && depth > 0 {
			c := b[i]
			switch {
			case c == '\\' && i+1 < len(b):
				if b[i+1] >= '0' && b[i+1] <= '7' {
					end := i + 4
					if end > len(b) {
						end = len(b)
					}
					v, _ := strconv.ParseUint(string(b[i+1:end]), 8, 32)
					sb.WriteByte(byte(v))
					i = end
				} else {
					sb.WriteByte(b[i+1])
					i += 2
				}
			case c == '(':
				depth++
				sb.WriteByte(c)
				i++
			case c == ')':
				depth--
				if depth > 0 {
					sb.WriteByte(c)
				}
				i++
			default:
				sb.WriteByte(c)
				i++
			}
		}
		out = append(out, []byte(sb.String()))
	}
	return out
}

func longestDoc() Doc {
	merchant := strings.Repeat("Almacén Ñandú ", 10)
	merchant = string([]rune(merchant)[:120])
	workspace := strings.Repeat("Red Ñandú ", 9)
	workspace = string([]rune(workspace)[:80])
	longRate := "Tasa deducida de tu liquidación: 5,19% de arancel + 1,23% financiero · 365 días corridos"
	return Doc{
		WorkspaceName:   workspace,
		BrandColor:      "#0a4dff",
		BrandTextColor:  "#ffffff",
		MerchantName:    merchant,
		SituationLabel:  "Estimado",
		SituationDetail: "Tasas actuales según " + strings.Repeat("una lista muy larga de comisiones ", 5) + ".",
		PlanName:        strings.Repeat("Plan ", 20),
		TaxLabel:        "Monotributista",
		VATLabel:        "21%",
		Headline:        "Ahorrás $ 121.000 por mes",
		HeadlineKind:    "saving",
		AnnualLabel:     "Una proyección de $ 1.452.000 en 12 meses",
		DaysLabel:       "Cobrás en promedio 1,5 días antes",
		Note:            strings.Repeat("Nota del gestor con ñ y $ 1.234,56. ", 28),
		Lines: []Line{
			{Method: "Débito", Volume: "$ 2.000.000", Current: "$ 90.000", Proposed: "$ 80.000", Savings: "+$ 10.000", CurrentRate: longRate, ProposedRate: longRate},
			{Method: "Crédito en un pago", Volume: "$ 10.000.000", Current: "$ 627.990", Proposed: "$ 506.990", Savings: "+$ 121.000", CurrentRate: longRate, ProposedRate: longRate},
			{Method: "QR", Volume: "$ 3.000.000", Current: "$ 100.000", Proposed: "$ 95.000", Savings: "+$ 5.000", CurrentRate: longRate, ProposedRate: longRate},
		},
		CommissionCurrent: "$ 800.000", CommissionProposed: "$ 664.000",
		VATCurrent: "$ 168.000", VATProposed: "$ 139.440",
		TerminalCurrent: "$ 0", TerminalProposed: "$ 0",
		TerminalVATCurrent: "$ 0", TerminalVATProposed: "$ 0",
		TotalCurrent: "$ 627.990", TotalProposed: "$ 506.990",
		MonthlyLabel: "+$ 121.000",
		AgentName:    strings.Repeat("Ana Ñandú ", 8),
		SharedLabel:  "26 de diciembre de 2026",
		ExpiresLabel: "10 de enero de 2027",
		PublicURL:    "http://example.com/p/" + strings.Repeat("a", 64),
		Disclaimer:   "No incluye retenciones ni percepciones.",
	}
}

func TestRenderFitsOnePageWithLongestNamesAndMix(t *testing.T) {
	out := Render(longestDoc())
	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("output does not start with PDF header: %q", out[:min(20, len(out))])
	}
	if got := strings.Count(string(out), "/Type /Page "); got != 1 {
		t.Errorf("pages = %d, want exactly 1", got)
	}
	text := pdfText(t, out)
	for _, want := range []string{
		"Almacén", "Ñandú", "$ 627.990", "$ 506.990", "+$ 121.000",
		"26 de diciembre de 2026", "/p/" + strings.Repeat("a", 20),
		"Hecha con Desglose", "No incluye retenciones",
		"Nota de quien te la mandó", "Nota del gestor con ñ",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("page text missing %q", want)
		}
	}
	// WinAnsi octal escapes for Ñ (321) and é (351) ride in the raw stream.
	for _, esc := range []string{`\321`, `\351`} {
		if !strings.Contains(string(out), esc) {
			t.Errorf("raw PDF missing the %s escape", esc)
		}
	}
	if !strings.Contains(text, "1.452.000") {
		t.Error("the annual projection is missing")
	}
}

func TestRenderExpiredCarriesTheNotice(t *testing.T) {
	doc := longestDoc()
	doc.Expired = true
	out := Render(doc)
	if got := strings.Count(string(out), "/Type /Page "); got != 1 {
		t.Fatalf("pages = %d, want exactly 1", got)
	}
	text := pdfText(t, out)
	if !strings.Contains(text, "venció el 10 de enero de 2027") {
		t.Errorf("expired notice missing, text: %.400s", text)
	}
}

func TestFileName(t *testing.T) {
	for _, tt := range []struct{ merchant, want string }{
		{"Almacén Sur", "Propuesta Almacén Sur.pdf"},
		{`Almacén / Sur: "Dos" <Niños>*?`, "Propuesta Almacén Sur Dos Niños.pdf"},
		{"  Espacios   múltiples  ", "Propuesta Espacios múltiples.pdf"},
		{"Casa.", "Propuesta Casa.pdf"},
		{"...", "Propuesta.pdf"},
		{`a/b\c:d*e?f"g<h>i|j`, "Propuesta a b c d e f g h i j.pdf"},
	} {
		if got := FileName(tt.merchant); got != tt.want {
			t.Errorf("FileName(%q) = %q, want %q", tt.merchant, got, tt.want)
		}
	}
	if got := FileName(strings.Repeat("á", 120)); len(got) > 210 {
		t.Errorf("FileName(long) = %d bytes… %q, want a bounded name", len(got), got[:40])
	}
}

func TestEscapePDFEncodesSpanishAndParens(t *testing.T) {
	got := escapePDF("Almacén Ñandú (sur) $ 5")
	for _, want := range []string{`Almac\351n`, `\321and\372`, `\(sur\)`, "$ 5"} {
		if !strings.Contains(got, want) {
			t.Errorf("escapePDF = %q, want substring %q", got, want)
		}
	}
}
