package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Index sends people to their workspace, or lets them choose one.
func Index(r *web.Request) *web.Response {
	memberships, err := model.Query[models.WorkspaceMember]().
		WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("active", true).
		With("workspace").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(memberships) == 1 {
		return web.RedirectRoute("workspaces.show", "workspace", memberships[0].WorkspaceID)
	}

	brands := make([]access.Brand, 0, len(memberships))
	for _, m := range memberships {
		brand, err := access.BrandOf(r, *m.Workspace)
		if err != nil {
			return web.Fail(err)
		}
		brands = append(brands, brand)
	}
	return inertia.Render("Workspaces", inertia.Props{"workspaces": brands})
}

func Show(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	return a.Render(r, "Dashboard", inertia.Props{"has_whatsapp": a.Member.Whatsapp != nil})
}
