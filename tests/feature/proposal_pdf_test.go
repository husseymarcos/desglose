package feature_test

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/internal/proposalpdf"
	"app/models"
	"app/proposals"
	"app/tests"

	"golang.org/x/text/encoding/charmap"
)

// pdfTextsOf extracts the drawn strings of a generated PDF as
// UTF-8, the way a reader copying the page would see them.
func pdfTextsOf(t *testing.T, body string) string {
	t.Helper()
	pdf := []byte(body)
	var parts []string
	for _, seg := range bytes.Split(pdf, []byte("stream\n")) {
		if end := bytes.Index(seg, []byte("\nendstream")); end >= 0 {
			seg = seg[:end]
		}
		if !bytes.Contains(seg, []byte("BT /F")) {
			continue
		}
		for _, raw := range literalStringsOf(seg) {
			text, err := charmap.Windows1252.NewDecoder().String(string(raw))
			if err != nil {
				t.Fatal(err)
			}
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

func literalStringsOf(b []byte) [][]byte {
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

func TestPublicPDFMatchesThePage(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Ñandú"))
	token := *shared.Token
	snap, err := shared.SnapshotFrom()
	if err != nil {
		t.Fatal(err)
	}

	guest := client.NewBrowser()
	guest.Get("/p/"+token).AssertOK().AssertInertia("PublicProposal").
		AssertProp("proposal.headline", "Ahorrás $ 121.000 por mes").
		AssertProp("proposal.totals.total_current", "$ 627.990").
		AssertProp("proposal.totals.total_proposed", "$ 506.990")

	res := guest.Get("/p/"+token+"/pdf").AssertOK().
		AssertHeaderContains("Content-Type", "application/pdf").
		AssertHeaderContains("Content-Disposition", "Propuesta%20Almac%C3%A9n%20%C3%91and%C3%BA.pdf").
		AssertHeaderContains("X-Robots-Tag", "noindex, nofollow")
	if !strings.HasPrefix(res.Body, "%PDF-") {
		t.Fatalf("body does not start with PDF header: %.20q", res.Body)
	}
	if got := strings.Count(res.Body, "/Type /Page "); got != 1 {
		t.Errorf("pages = %d, want exactly 1", got)
	}

	text := pdfTextsOf(t, res.Body)
	for _, want := range []string{
		"Red Sur", snap.AgentName, "Almacén Ñandú",
		"Ahorrás $ 121.000 por mes", "$ 1.452.000",
		"$ 627.990", "$ 506.990", "+$ 121.000",
		"Preset de prueba, lista de diciembre de 2026",
		proposals.FormatDateES(*shared.SharedAt),
		proposals.FormatDateES(*shared.ExpiresAt),
		"/p/" + token,
		"No incluye retenciones ni percepciones.",
		"Hecha con Desglose",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text missing %q", want)
		}
	}
}

func TestGestorPDFVisibility(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	draft := createSpecDraft(t, client, w, "Almacén Sur")
	pdfPath := fmt.Sprintf("%s/proposals/%d/pdf", w.tm.path, draft.ID)

	// A draft has no snapshot to print yet.
	client.ActingAs(&w.tm.agent).Get(pdfPath).AssertNotFound()
	client.NewBrowser().Get(pdfPath).AssertRedirect("/login")

	shareAs(t, client, w, draft)
	res := client.ActingAs(&w.tm.agent).Get(pdfPath).AssertOK().
		AssertHeaderContains("Content-Type", "application/pdf").
		AssertHeaderContains("Content-Disposition", "Propuesta%20Almac%C3%A9n%20Sur.pdf")
	if text := pdfTextsOf(t, res.Body); !strings.Contains(text, "$ 627.990") {
		t.Errorf("gestor PDF missing the current total")
	}

	// Admins see every proposal of the workspace; other agents none.
	client.ActingAs(&w.tm.admin).Get(pdfPath).AssertOK()

	other := client.Create(factories.User)
	join(client, w.tm.workspace, other, models.RoleAgent)
	client.ActingAs(&other).Get(pdfPath).AssertNotFound()
}

func TestExpiredPDFDownloadsAndRevokedPDF404s(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, "Almacén Sur"))
	token := *shared.Token
	pdfPath := fmt.Sprintf("%s/proposals/%d/pdf", w.tm.path, shared.ID)

	client.Travel(16 * 24 * time.Hour)
	guest := client.NewBrowser()
	res := guest.Get("/p/" + token + "/pdf").AssertOK()
	if text := pdfTextsOf(t, res.Body); !strings.Contains(text, "venció el "+proposals.FormatDateES(*shared.ExpiresAt)) {
		t.Errorf("expired PDF missing the notice, text starts: %.300s", pdfTextsOf(t, res.Body))
	}
	client.ActingAs(&w.tm.agent).Get(pdfPath).AssertOK()

	client.ActingAs(&w.tm.agent).Post(fmt.Sprintf("%s/proposals/%d/revoke", w.tm.path, shared.ID), nil).
		AssertRedirect(fmt.Sprintf("%s/proposals/%d", w.tm.path, shared.ID))
	guest.Get("/p/" + token + "/pdf").AssertNotFound()
	guest.Get("/p/" + strings.Repeat("0", 64) + "/pdf").AssertNotFound()
	client.ActingAs(&w.tm.agent).Get(pdfPath).AssertNotFound()
}

func TestPDFFilenameIsSanitized(t *testing.T) {
	client := tests.New(t)
	w := newPropWorld(t, client)
	shared := shareAs(t, client, w, createSpecDraft(t, client, w, `Almacén / Sur: "Dos" <Niños>`))

	client.NewBrowser().Get("/p/"+*shared.Token+"/pdf").AssertOK().
		AssertHeaderContains("Content-Disposition",
			"Propuesta%20Almac%C3%A9n%20Sur%20Dos%20Ni%C3%B1os.pdf")

	if got, want := proposalpdf.FileName(`Almacén / Sur: "Dos" <Niños>`), "Propuesta Almacén Sur Dos Niños.pdf"; got != want {
		t.Errorf("FileName = %q, want %q", got, want)
	}
}
