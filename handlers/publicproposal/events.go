package publicproposal

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/activity"
	"app/models"
	"app/proposals"
)

type eventForm struct {
	Type string `json:"type"`
}

func (f *eventForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required,
			rule.In(string(models.EventOpened), string(models.EventWhatsApp))),
	)
}

// RecordEvent is the browser beacon for public-page activity. Only
// the navigator can fire it, so a WhatsApp preview fetch — which
// never runs the page — records nothing. Simulated and PDF are not
// accepted here: those surfaces record server-side when they run.
// Recording itself is best-effort (see activity.TryRecord), so a
// failure never reaches this response.
func RecordEvent(r *web.Request) *web.Response {
	svc := proposals.NewWithClock(func() time.Time { return date.Now(r) })
	pub, err := svc.ResolvePublic(r, r.PathValue("token"))
	if errors.Is(err, proposals.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[eventForm]()
	if err != nil {
		return web.Fail(err)
	}

	proposal := pub.Proposal
	if isWorkspaceMember(r, proposal.WorkspaceID) {
		return web.NoContent()
	}

	hash := activity.VisitHash(r)
	resp := web.NoContent()
	if hash == "" {
		freshHash, raw, err := activity.FreshVisit()
		if err != nil {
			return web.NoContent()
		}
		hash = freshHash
		resp = resp.WithCookie(cookie.Session(activity.VisitCookie, raw))
	}

	activity.NewWithClock(func() time.Time { return date.Now(r) }).
		TryRecord(r, proposal, models.ProposalEventType(form.Type), hash)
	return resp
}

// isWorkspaceMember reports whether the signed-in user belongs to
// the proposal's workspace. Their own beacons never count: a gestor
// testing the link is not merchant activity.
func isWorkspaceMember(r *web.Request, workspaceID int64) bool {
	user := models.CurrentUser(r)
	if user == nil {
		return false
	}
	member, err := model.Query[models.WorkspaceMember]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("user_id", user.ID).
		Exists(r)
	return err == nil && member
}
