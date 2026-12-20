package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/hotspotusers"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/dashboard")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Resource("users", routing.Resource{
			Index:     hotspotusers.Index,
			Create:    hotspotusers.Create,
			Store:     hotspotusers.Store,
			Edit:      hotspotusers.Edit,
			Update:    hotspotusers.Update,
			Destroy:   hotspotusers.Destroy,
			Parameter: "id",
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
