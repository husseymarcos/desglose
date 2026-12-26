// Package activity records what happened on a shared proposal:
// opening it, simulating, downloading the PDF, or tapping WhatsApp.
//
// Recording is best-effort. TryRecord is the one hook every surface
// calls (the public page beacon today; the simulator and PDF
// handlers when they land): a failed record is logged and swallowed,
// so the page, the PDF and the WhatsApp button keep working.
//
// No visitor identity is stored. The public page sets a random
// browser-session visit cookie and only its SHA-256 hash reaches the
// database — never an IP address or a user agent. Opens deduplicate
// per visit: the same visit opening the same proposal again within
// OpenWindow counts once.
package activity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/tokens"
)

// OpenWindow is how long repeat opens from one visit count as one.
const OpenWindow = 30 * time.Minute

// VisitCookie is the browser-session cookie holding the random visit
// token. A new browser session is a new visit, so it counts afresh.
const VisitCookie = "desglose_visit"

var ErrNoVisit = errors.New("activity: event needs a visit")

// Service records proposal events. Build one with New.
type Service struct {
	now    func() time.Time
	create func(ctx context.Context, event *models.ProposalEvent) error
}

// New returns a Service reading the real clock. Handlers that need
// the application clock (so tests can travel in time) use NewWithClock.
func New() Service { return Service{now: time.Now} }

// NewWithClock returns a Service reading now.
func NewWithClock(now func() time.Time) Service { return Service{now: now} }

func (s Service) nowTime() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s Service) createEvent(ctx context.Context, event *models.ProposalEvent) error {
	if s.create != nil {
		return s.create(ctx, event)
	}
	return model.Create(ctx, event)
}

// Record stores one event on proposal. An opened event from a visit
// that already opened the proposal within OpenWindow is skipped: the
// merchant reloading the page does not inflate the count. Every
// other type records as delivered.
func (s Service) Record(ctx context.Context, proposal models.Proposal, typ models.ProposalEventType, visitHash string) error {
	if typ == models.EventOpened {
		if visitHash == "" {
			return ErrNoVisit
		}
		return s.recordOpened(ctx, proposal, visitHash)
	}
	return s.createEvent(ctx, &models.ProposalEvent{
		WorkspaceID: proposal.WorkspaceID, ProposalID: proposal.ID,
		Type: typ, VisitHash: visitHash, OccurredAt: s.nowTime(),
	})
}

func (s Service) recordOpened(ctx context.Context, proposal models.Proposal, visitHash string) error {
	now := s.nowTime()
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Proposal]().LockForUpdate().Find(ctx, proposal.ID); err != nil {
			return err
		}
		recent, err := model.Query[models.ProposalEvent]().
			WhereEq("workspace_id", proposal.WorkspaceID).
			WhereEq("proposal_id", proposal.ID).
			WhereEq("type", models.EventOpened).
			WhereEq("visit_hash", visitHash).
			OrderByDesc("occurred_at").OrderByDesc("id").
			First(ctx)
		if err == nil {
			if now.Sub(recent.OccurredAt) < OpenWindow {
				return nil
			}
		} else if !db.IsNotFound(err) {
			return err
		}
		return s.createEvent(ctx, &models.ProposalEvent{
			WorkspaceID: proposal.WorkspaceID, ProposalID: proposal.ID,
			Type: models.EventOpened, VisitHash: visitHash, OccurredAt: now,
		})
	})
}

// TryRecord records best-effort: failures are logged (without the
// visit hash) and swallowed, so recording never breaks the surface
// that triggered it.
func (s Service) TryRecord(ctx context.Context, proposal models.Proposal, typ models.ProposalEventType, visitHash string) {
	if err := s.Record(ctx, proposal, typ, visitHash); err != nil {
		slog.WarnContext(ctx, "no se pudo registrar la actividad de la propuesta",
			"proposal_id", proposal.ID, "type", string(typ), "err", err)
	}
}

// VisitHash returns the hashed visit token from the request cookie,
// or "" when the browser has none yet.
func VisitHash(r *web.Request) string {
	c, err := r.Cookie(VisitCookie)
	if err != nil || strings.TrimSpace(c.Value) == "" {
		return ""
	}
	return hashVisit(c.Value)
}

// EnsureVisitCookie gives a first-time browser the visit token later
// events deduplicate on.
func EnsureVisitCookie(r *web.Request, resp *web.Response) *web.Response {
	if VisitHash(r) != "" {
		return resp
	}
	token, err := tokens.New()
	if err != nil {
		return resp
	}
	return resp.WithCookie(cookie.Session(VisitCookie, token))
}

// FreshVisit mints a visit token and its hash, for a beacon that
// arrived without the cookie. The caller sets the cookie on its
// response when raw is non-empty.
func FreshVisit() (hash string, raw string, err error) {
	raw, err = tokens.New()
	if err != nil {
		return "", "", err
	}
	return hashVisit(raw), raw, nil
}

func hashVisit(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// TypeLabel spells one event type in the gestor's words. It never
// claims to know who acted: activity only proves the link moved.
func TypeLabel(typ models.ProposalEventType) string {
	switch typ {
	case models.EventOpened:
		return "Se abrió"
	case models.EventSimulated:
		return "Usó el simulador"
	case models.EventPDF:
		return "Bajó el PDF"
	case models.EventWhatsApp:
		return "Tocó WhatsApp"
	default:
		return string(typ)
	}
}
