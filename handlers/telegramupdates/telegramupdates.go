package telegramupdates

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/telegram"
)

func Store(r *web.Request) *web.Response {
	expected := services.From(r).Config.TelegramWebhookSecret
	provided := r.Header.Get("X-Telegram-Bot-Api-Secret-Token")

	if expected == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		return web.Abort(http.StatusUnauthorized)
	}

	update, err := r.Bind[telegram.Update]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.HandleTelegramUpdate(r, update); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]bool{"ok": true})
}
