package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/profile"
	"app/handlers/snippets"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(guest *routing.Router) {
		guest.Get("/login", authhandlers.ShowLogin).Name("login")
		guest.Post("/login", authhandlers.Login)
		guest.Get("/register", authhandlers.ShowRegister).Name("register")
		guest.Post("/register", authhandlers.Register)
	})

	route.Middleware(auth.Authenticate{}).Group(func(authed *routing.Router) {
		authed.Get("/", snippets.Index).Name("home")
		authed.Post("/snippets", snippets.Store)
		authed.Patch("/snippets/{snippet}", snippets.Update)
		authed.Delete("/snippets/{snippet}", snippets.Destroy)
		authed.Get("/profile", profile.Show)
		authed.Patch("/profile", profile.UpdateInfo)
		authed.Patch("/profile/password", profile.UpdatePassword)
		authed.Post("/profile/avatar", profile.UpdateAvatar)
		authed.Post("/logout", authhandlers.Logout)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
