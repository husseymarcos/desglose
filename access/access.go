// Package access decides who may act in a workspace. Every handler under
// /w/{workspace} starts here, and reaches the workspace's rows through Scoped.
package access

import (
	"context"
	"maps"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/internal/brandcolor"
	"app/logos"
	"app/models"
)

// Access is the workspace of a request and the member acting in it.
type Access struct {
	Workspace models.Workspace
	Member    models.WorkspaceMember
}

// Resolve loads the route's workspace and the signed-in user's place in it.
// Outsiders and deactivated members get a 404, so nobody can probe IDs.
func Resolve(r *web.Request) (Access, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return Access{}, auth.DenyAsNotFound()
	}
	workspace, err := model.FromRoute[models.Workspace](r, "workspace")
	if err != nil {
		return Access{}, err
	}
	member, err := activeMember(r, user.ID, workspace.ID)
	if err != nil {
		return Access{}, err
	}
	return Access{Workspace: workspace, Member: member}, nil
}

// ResolveAdmin is Resolve for pages that agents may not enter.
func ResolveAdmin(r *web.Request) (Access, error) {
	a, err := Resolve(r)
	if err != nil {
		return Access{}, err
	}
	return a, requireAdmin(a.Member)
}

// WriteAsAdmin runs apply in a transaction, after checking again that the
// member is still an active admin. SQLite runs write transactions one at a
// time, so nobody can lose the role halfway. The request that apply gets
// carries the transaction.
func (a Access) WriteAsAdmin(r *web.Request, apply func(*web.Request) error) error {
	return db.Transaction(r, func(ctx context.Context) error {
		member, err := activeMember(ctx, a.Member.UserID, a.Workspace.ID)
		if err != nil {
			return err
		}
		if err := requireAdmin(member); err != nil {
			return err
		}
		return apply(r.WithContext(ctx))
	})
}

// Scoped limits a query to the workspace's rows.
func Scoped[T any](a Access) *model.Builder[T] {
	return model.Query[T]().WhereEq("workspace_id", a.Workspace.ID)
}

// Render renders a page with what the workspace layout needs.
func (a Access) Render(r *web.Request, page string, props inertia.Props) *web.Response {
	brand, err := BrandOf(r, a.Workspace)
	if err != nil {
		return web.Fail(err)
	}
	all := inertia.Props{"workspace": brand, "is_admin": a.Member.IsAdmin()}
	maps.Copy(all, props)
	return inertia.Render(page, all)
}

// Brand is how a workspace presents itself.
type Brand struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	LogoURL   *string `json:"logo_url"`
	Color     string  `json:"color"`
	TextColor string  `json:"text_color"`
}

func BrandOf(ctx context.Context, w models.Workspace) (Brand, error) {
	logo, err := logos.URL(ctx, w)
	if err != nil {
		return Brand{}, err
	}
	return Brand{ID: w.ID, Name: w.Name, LogoURL: logo, Color: w.BrandColor, TextColor: brandcolor.Text(w.BrandColor)}, nil
}

func activeMember(ctx context.Context, userID, workspaceID int64) (models.WorkspaceMember, error) {
	member, err := models.ActiveMember(ctx, userID, workspaceID)
	if db.IsNotFound(err) {
		return member, auth.DenyAsNotFound()
	}
	return member, err
}

func requireAdmin(member models.WorkspaceMember) error {
	if !member.IsAdmin() {
		return auth.Deny("Solo un admin puede entrar acá.")
	}
	return nil
}
