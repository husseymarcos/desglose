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
	"app/handlers/invitations"
	"app/handlers/members"
	"app/handlers/passwordlinks"
	"app/handlers/passwords"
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

			route.Get("/proposals/new", proposals.Create).Name("workspaces.proposals.create")
			route.Post("/proposals", proposals.Store).Name("workspaces.proposals.store").
				Middleware(middleware.ThrottlePerMinute(20).WithBucket("proposal-create"))
			route.Get("/proposals/{proposal}", proposals.Show).Name("workspaces.proposals.show")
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

	route.Get("/invitations/{token}", invitations.Show).Name("invitations.show")
	route.Post("/invitations/{token}", invitations.Accept).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("invitation-accepts"))

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
