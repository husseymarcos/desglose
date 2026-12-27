package publicproposal

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/activity"
	"app/internal/money"
	"app/internal/rates"
	"app/models"
	"app/proposals"
)

// SimulateThrottle limits simulations per proposal token, so one link
// cannot be hammered even from many addresses.
type SimulateThrottle struct{}

func (SimulateThrottle) Handle(r *web.Request, next web.Next) *web.Response {
	token := r.PathValue("token")
	return middleware.ThrottlePerMinute(60).WithBucket("proposal-simulate").
		WithKey("token:"+token).Handle(r, next)
}

type simulateForm struct {
	Volume  string  `json:"volume"`
	Mix     []int64 `json:"mix"`
	Waiting *bool   `json:"waiting"`
}

type simulateResponse struct {
	OK            bool            `json:"ok"`
	View          *proposals.View `json:"view,omitempty"`
	Deduced       bool            `json:"deduced"`
	DeducedNotice string          `json:"deduced_notice,omitempty"`
	Field         string          `json:"field,omitempty"`
	Error         string          `json:"error,omitempty"`
}

// Simulate recalculates the proposal with another volume and mix on
// the server, using the frozen snapshot rates and the same engine.
// It writes no proposal data; successful simulations are recorded as
// best-effort activity, never for workspace members.
func Simulate(r *web.Request) *web.Response {
	svc := proposals.NewWithClock(func() time.Time { return date.Now(r) })
	pub, err := svc.ResolvePublic(r, r.PathValue("token"))
	if errors.Is(err, proposals.ErrNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	invalid := func(field, message string) *web.Response {
		return web.JSON(simulateResponse{OK: false, Field: field, Error: message}).WithStatus(http.StatusUnprocessableEntity)
	}
	form, err := r.Bind[simulateForm]()
	if err != nil {
		return invalid("simulation", "Revisá el volumen y el mix.")
	}
	volume, err := money.Parse(form.Volume)
	if err != nil || volume <= 0 {
		return invalid("volume", "Ingresá un volumen mensual mayor que cero.")
	}
	if volume > rates.MaxVolume {
		return invalid("volume", "El volumen no puede superar $ 10.000 millones.")
	}
	waiting := false
	if form.Waiting != nil {
		waiting = *form.Waiting
	}

	res, deduced, err := proposals.Simulate(pub.Snapshot, volume, form.Mix, waiting)
	if err != nil {
		field := "simulation"
		if errors.Is(err, rates.ErrInvalidVolume) || errors.Is(err, rates.ErrVolumeTooLarge) {
			field = "volume"
		}
		if errors.Is(err, rates.ErrInvalidMix) {
			field = "mix"
		}
		return invalid(field, simulationErrorMessage(err))
	}
	view := proposals.BuildView(pub.Snapshot, res, waiting)
	out := simulateResponse{OK: true, View: &view, Deduced: deduced}
	if deduced {
		out.DeducedNotice = proposals.DeducedSimulationNotice
	}

	if !isWorkspaceMember(r, pub.Proposal.WorkspaceID) {
		activity.NewWithClock(func() time.Time { return date.Now(r) }).
			TryRecord(r, pub.Proposal, models.EventSimulated, activity.VisitHash(r))
	}
	return web.JSON(out)
}

func simulationErrorMessage(err error) string {
	switch {
	case errors.Is(err, rates.ErrInvalidVolume):
		return "Ingresá un volumen mensual mayor que cero."
	case errors.Is(err, rates.ErrVolumeTooLarge):
		return "El volumen no puede superar $ 10.000 millones."
	case errors.Is(err, rates.ErrInvalidMix):
		return "El mix tiene que sumar 100%."
	default:
		return "No pudimos calcular la simulación con las tasas de la propuesta."
	}
}
