// Package publicproposal serves the merchant-facing proposal page at
// /p/{token}, with no account. Everything it shows comes from the
// frozen snapshot; the only live lookup is the WhatsApp number the
// "Avanzar" button writes to, because a deactivated gestor must stop
// receiving those messages.
package publicproposal

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/activity"
	"app/internal/brandcolor"
	"app/internal/money"
	"app/internal/proposalpdf"
	"app/logos"
	"app/models"
	"app/proposals"
)

const activityNotice = "Avisamos a quien te mandó la propuesta cuando se abre acá, cuando usás el simulador, " +
	"cuando bajás el PDF y cuando tocás WhatsApp. No guardamos tu IP."

// Show renders the shared proposal behind the route token. Unknown
// and revoked tokens answer the same 404. An expired proposal still
// shows its contents, with the notice and a fresh WhatsApp ask.
func Show(r *web.Request) *web.Response {
	svc := proposals.NewWithClock(func() time.Time { return date.Now(r) })
	pub, err := svc.ResolvePublic(r, r.PathValue("token"))
	if errors.Is(err, proposals.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	snap := pub.Snapshot

	waiting := r.URL.Query().Get("espera") == "1"
	res := snap.Result
	if waiting {
		if recomputed, err := proposals.Recompute(snap, true); err == nil {
			res = recomputed
		} else {
			waiting = false
		}
	}
	view := proposals.BuildView(snap, res, waiting)

	logoURL, err := logos.URL(r, models.Workspace{LogoPath: snap.LogoPath})
	if err != nil {
		return web.Fail(err)
	}
	advance, err := proposals.AdvanceURL(r, snap, pub.Expired)
	if err != nil {
		return web.Fail(err)
	}

	mergeHead(r, snap, logoURL)
	resp := inertia.Render("PublicProposal", inertia.Props{
		"proposal":         view,
		"workspace_name":   snap.WorkspaceName,
		"logo_url":         logoURL,
		"brand_color":      snap.BrandColor,
		"text_color":       brandcolor.Text(snap.BrandColor),
		"token":            r.PathValue("token"),
		"expired":          pub.Expired,
		"expires_at_label": dateLabel(pub.Proposal.ExpiresAt),
		"waiting_on":       waiting,
		"disclaimer":       proposals.Disclaimer,
		"activity_notice":  activityNotice,
		"advance_url":      advance,
		"advance_label":    "Avanzar por WhatsApp",
		"simulator":        proposals.SimulatorFor(snap),
	})
	return activity.EnsureVisitCookie(r, resp)
}

// mergeHead writes the tags WhatsApp previews read from the server
// HTML: merchant, monthly saving when there is one, and the image.
// With zero or negative savings nothing promises savings here.
func mergeHead(r *web.Request, snap models.Snapshot, logoURL *string) {
	description := fmt.Sprintf("Propuesta de %s para %s: tu costo actual comparado con el plan, en pesos.",
		snap.WorkspaceName, snap.MerchantName)
	if snap.Result.MonthlySavings > 0 {
		description = fmt.Sprintf("%s: ahorrás %s por mes con el plan de %s.",
			snap.MerchantName, money.Format(snap.Result.MonthlySavings), snap.WorkspaceName)
	}
	image := "/icon-512.png"
	if logoURL != nil && *logoURL != "" {
		image = *logoURL
	}
	head.Merge(r, head.Head{
		Title:         "Propuesta para " + snap.MerchantName,
		TitleTemplate: "%s",
		Description:   description,
		Type:          "website",
		SiteName:      snap.WorkspaceName,
		Robots:        "noindex, nofollow",
		Images:        []head.Image{{URL: image, Alt: snap.WorkspaceName}},
	})
}

// PDF downloads the one-page PDF of the shared proposal. Unknown
// and revoked tokens answer the same 404 as the page; an expired
// proposal still downloads, with the expiry notice on it.
func PDF(r *web.Request) *web.Response {
	svc := proposals.NewWithClock(func() time.Time { return date.Now(r) })
	pub, err := svc.ResolvePublic(r, r.PathValue("token"))
	if errors.Is(err, proposals.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	snap := pub.Snapshot
	logoPNG, _ := logos.Bytes(r, snap.LogoPath)
	base := strings.TrimRight(config.From(r).App.URL, "/")
	if base == "" {
		base = r.Root()
	}
	pdf := proposals.BuildPDF(snap, proposals.PDFMeta{
		SharedAt:  pub.Proposal.SharedAt,
		ExpiresAt: pub.Proposal.ExpiresAt,
		Expired:   pub.Expired,
		PublicURL: proposals.PublicURLString(base, r.PathValue("token")),
		LogoPNG:   logoPNG,
	})
	return web.Attachment(proposalpdf.FileName(snap.MerchantName), bytes.NewReader(pdf)).
		WithHeader("X-Robots-Tag", "noindex, nofollow")
}

func dateLabel(t *time.Time) string {
	if t == nil {
		return ""
	}
	return proposals.FormatDateES(*t)
}
