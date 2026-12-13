package security

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Edit(r *web.Request) *web.Response {
	return inertia.Render("settings/security", inertia.Props{
		"canManageTwoFactor":   true,
		"requiresConfirmation": true,
		"twoFactorEnabled":     r.User[models.User]().HasEnabledTwoFactor(),
		"passwordRules":        models.PasswordRules,
	})
}
