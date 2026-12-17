package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/admin"
	"app/handlers/dashboard"
	"app/handlers/downloadfiles"
	"app/handlers/downloadretries"
	"app/handlers/downloads"
	"app/handlers/memberdownloaddeletes"
	"app/handlers/memberdownloadfiles"
	"app/handlers/memberdownloadretries"
	"app/handlers/memberdownloads"
	"app/handlers/memberdownloadstatuses"
	"app/handlers/memberdownloadthumbnails"
	"app/handlers/platforms"
	"app/handlers/reportexports"
	"app/handlers/reports"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/signedfiles"
	"app/handlers/telegramcommands"
	"app/handlers/telegramusers"
	"app/handlers/telegramwebhooks"
	"app/handlers/users"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Get("/files/{download}", signedfiles.Show).
		Name("files.show").
		Middleware(middleware.ValidateSignature{})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Middleware(auth.Authenticate{}, admin.RequireActive{}).Group(func(route *routing.Router) {
		route.Get("/downloads", memberdownloads.Index).Name("downloads.index")
		route.Post("/downloads", memberdownloads.Store).Name("downloads.store")
		route.Post("/downloads/bulk-delete", memberdownloaddeletes.Store).Name("downloads.bulk_delete")
		route.Get("/downloads/status", memberdownloadstatuses.Index).Name("downloads.status")
		route.Get("/downloads/{download}", memberdownloads.Show).Name("downloads.show")
		route.Delete("/downloads/{download}", memberdownloads.Destroy).Name("downloads.destroy")
		route.Post("/downloads/{download}/retry", memberdownloadretries.Store).Name("downloads.retry")
		route.Get("/downloads/{download}/file", memberdownloadfiles.Show).Name("downloads.file")
		route.Get("/downloads/{download}/thumbnail", memberdownloadthumbnails.Show).Name("downloads.thumbnail")
	})

	route.Prefix("/admin").
		Middleware(auth.Authenticate{}, admin.RequireActive{}, admin.RequireAdmin{}).
		Group(func(route *routing.Router) {
			route.Get("", dashboard.Index).Name("dashboard")

			route.Get("/downloads", downloads.Index).Name("admin.downloads.index")
			route.Post("/downloads", downloads.Store).Name("admin.downloads.store")
			route.Get("/downloads/{download}", downloads.Show).Name("admin.downloads.show")
			route.Delete("/downloads/{download}", downloads.Destroy).Name("admin.downloads.destroy")
			route.Post("/downloads/{download}/retry", downloadretries.Store).Name("admin.downloads.retry")
			route.Get("/downloads/{download}/file", downloadfiles.Show).Name("admin.downloads.file")

			route.Get("/platforms", platforms.Index).Name("admin.platforms.index")
			route.Patch("/platforms/{platform}", platforms.Update).Name("admin.platforms.update")

			route.Get("/reports", reports.Index).Name("admin.reports.index")
			route.Get("/reports/export", reportexports.Show).Name("admin.reports.export")

			route.Get("/users", users.Index).Name("admin.users.index")
			route.Post("/users", users.Store).Name("admin.users.store")
			route.Patch("/users/{user}", users.Update).Name("admin.users.update")

			route.Get("/telegram", telegramusers.Index).Name("admin.telegram.index")
			route.Patch("/telegram/users/{telegramUser}", telegramusers.Update).Name("admin.telegram.users.update")
			route.Post("/telegram/webhook", telegramwebhooks.Store).Name("admin.telegram.webhook")
			route.Patch("/telegram/commands", telegramcommands.Update).Name("admin.telegram.commands.update")

			route.Get("/settings", settings.Edit).Name("admin.settings.edit")
			route.Patch("/settings", settings.Update).Name("admin.settings.update")
		})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
