package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/designsystem"
	"app/handlers/invitations"
	"app/handlers/members"
	"app/handlers/passwordlinks"
	"app/handlers/passwords"
	"app/handlers/plans"
	"app/handlers/presets"
	"app/handlers/profile"
	"app/handlers/proposals"
	"app/handlers/publicproposal"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	if cfg.App.Env == config.Local || cfg.App.Env == config.Testing {
		route.Get("/design-system", designsystem.Show).Name("design_system")
	}

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("register"))
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/forgot-password", passwordlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-links"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-resets"))
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Index).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/invitations/{token}/login", invitations.Login).Name("invitations.login")

		route.Prefix("/w/{workspace}").Group(func(route *routing.Router) {
			route.Get("/", dashboard.Show).Name("workspaces.show")
			route.Get("/profile", profile.Edit).Name("workspaces.profile")
			route.Post("/profile", profile.Update)

			route.Get("/plans", plans.Index).Name("workspaces.plans.index")
			route.Get("/plans/new", plans.Create).Name("workspaces.plans.create")
			route.Post("/plans", plans.Store).Name("workspaces.plans.store").
				Middleware(middleware.ThrottlePerMinute(30).WithBucket("plan-write"))
			route.Get("/plans/{plan}/edit", plans.Edit).Name("workspaces.plans.edit")
			route.Post("/plans/{plan}", plans.Update).Name("workspaces.plans.update").
				Middleware(middleware.ThrottlePerMinute(30).WithBucket("plan-write"))
			route.Post("/plans/{plan}/duplicate", plans.Duplicate).Name("workspaces.plans.duplicate").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("plan-write"))
			route.Post("/plans/{plan}/archive", plans.Archive).Name("workspaces.plans.archive").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("plan-write"))
			route.Post("/plans/{plan}/restore", plans.Restore).Name("workspaces.plans.restore").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("plan-write"))

			route.Get("/presets", presets.Index).Name("workspaces.presets.index")
			route.Get("/presets/new", presets.Create).Name("workspaces.presets.create")
			route.Post("/presets", presets.Store).Name("workspaces.presets.store").
				Middleware(middleware.ThrottlePerMinute(30).WithBucket("preset-write"))
			route.Get("/presets/{preset}/edit", presets.Edit).Name("workspaces.presets.edit")
			route.Post("/presets/{preset}", presets.Update).Name("workspaces.presets.update").
				Middleware(middleware.ThrottlePerMinute(30).WithBucket("preset-write"))
			route.Post("/presets/{preset}/duplicate", presets.Duplicate).Name("workspaces.presets.duplicate").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("preset-write"))
			route.Post("/presets/{preset}/archive", presets.Archive).Name("workspaces.presets.archive").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("preset-write"))
			route.Post("/presets/{preset}/restore", presets.Restore).Name("workspaces.presets.restore").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("preset-write"))

			route.Get("/proposals/new", proposals.Create).Name("workspaces.proposals.create")
			route.Post("/proposals/preview", proposals.Preview).Name("workspaces.proposals.preview").
				Middleware(middleware.ThrottlePerMinute(120).WithBucket("proposal-preview"))
			route.Post("/proposals", proposals.Store).Name("workspaces.proposals.store").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("proposal-create"))
			route.Get("/proposals/{proposal}", proposals.Show).Name("workspaces.proposals.show")
			route.Get("/proposals/{proposal}/edit", proposals.Edit).Name("workspaces.proposals.edit")
			route.Post("/proposals/{proposal}", proposals.Update).Name("workspaces.proposals.update").
				Middleware(middleware.ThrottlePerMinute(60).WithBucket("proposal-update"))
			route.Get("/proposals/{proposal}/pdf", proposals.PDF).Name("workspaces.proposals.pdf")
			route.Post("/proposals/{proposal}/share", proposals.Share).Name("workspaces.proposals.share").
				Middleware(middleware.ThrottlePerMinute(10).WithBucket("proposal-share"))
			route.Post("/proposals/{proposal}/duplicate", proposals.Duplicate).Name("workspaces.proposals.duplicate").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("proposal-duplicate"))
			route.Post("/proposals/{proposal}/revoke", proposals.Revoke).Name("workspaces.proposals.revoke").
				Middleware(middleware.ThrottlePerMinute(10).WithBucket("proposal-revoke"))

			// Admins only.
			route.Get("/settings", settings.Edit).Name("workspaces.settings")
			route.Post("/settings", settings.Update)
			route.Delete("/settings/logo", settings.DestroyLogo)
			route.Get("/members", members.Index).Name("workspaces.members")
			route.Patch("/members/{member}", members.Update)
			route.Post("/invitations", invitations.Store).
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("invitations"))
			route.Delete("/invitations/{invitation}", invitations.Destroy)
		})
	})

	route.Get("/p/{token}", publicproposal.Show).Name("public.proposals.show")
	route.Get("/p/{token}/pdf", publicproposal.PDF).Name("public.proposals.pdf")

	// The beacon keeps the session (so workspace members are not
	// counted) but skips CSRF and Inertia, like Bulto's buyer beacon.
	// Recording failures never reach the response: see activity.TryRecord.
	route.Post("/p/{token}/events", publicproposal.RecordEvent).Name("public.proposals.events").
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("proposal-activity")).
		Without(middleware.ValidateCSRFToken{}, inertia.Middleware{})
	route.Post("/p/{token}/simulate", publicproposal.Simulate).Name("public.proposals.simulate").
		Middleware(middleware.ThrottlePerMinute(120).WithBucket("proposal-simulate-ip"), publicproposal.SimulateThrottle{}).
		Without(middleware.ValidateCSRFToken{}, inertia.Middleware{})

	route.Get("/invitations/{token}", invitations.Show).Name("invitations.show")
	route.Post("/invitations/{token}", invitations.Accept).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("invitation-accepts"))

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
