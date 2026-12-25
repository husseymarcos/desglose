package welcome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(*web.Request) *web.Response {
	return inertia.Render("Welcome")
}
