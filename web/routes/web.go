package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/admin"
	"app/handlers/adminapps"
	"app/handlers/admindevices"
	"app/handlers/appwatches"
	"app/handlers/catalog"
	"app/handlers/deviceenrollments"
	"app/handlers/deviceregistrations"
	"app/handlers/devices"
	"app/handlers/enrolleddevices"
	"app/handlers/indexfeeds"
	"app/handlers/installdownloads"
	"app/handlers/installevents"
	"app/handlers/installmanifests"
	"app/handlers/installs"
	"app/handlers/oidclogins"
	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/pushsubscriptions"
	"app/handlers/recoverycodes"
	"app/handlers/registrations"
	"app/handlers/security"
	"app/handlers/sessions"
	"app/handlers/syncs"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/twofactorqrcodes"
	"app/handlers/twofactorsecretkeys"
	"app/handlers/verification"
	"app/handlers/welcome"
	"app/signin"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	guestRoutes(route)
	authRoutes(route)
	settingsRoutes(route)
	installRoutes(route)
	testerRoutes(route)
	adminRoutes(route)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func guestRoutes(route *routing.Router) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")

		route.Get("/auth/{provider}/redirect", oidclogins.Create).Name("oidc.redirect")
		route.Get("/auth/{provider}/callback", oidclogins.Store).Name("oidc.callback")

		route.Middleware(signin.Passwords{}).Group(func(route *routing.Router) {
			route.Post("/login", sessions.Store).Name("login.store")

			route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
			route.Post("/forgot-password", passwordresetlinks.Store).Name("password.email")
			route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
			route.Post("/reset-password", passwordresets.Store).Name("password.update")

			route.Get("/two-factor-challenge", twofactorchallenges.Create).Name("two-factor.login")
			route.Post("/two-factor-challenge", twofactorchallenges.Store).Name("two-factor.login.store")
		})

		route.Middleware(signin.Registration{}).Group(func(route *routing.Router) {
			route.Get("/register", registrations.Create).Name("register")
			route.Post("/register", registrations.Store).Name("register.store")
		})
	})
}

func authRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Store).Name("verification.send").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Middleware(signin.Passwords{}).Group(func(route *routing.Router) {
			route.Get("/user/confirm-password", passwordconfirmations.Show).Name("password.confirm")
			route.Post("/user/confirm-password", passwordconfirmations.Store).Name("password.confirm.store")
			route.Get("/user/confirmed-password-status", passwordconfirmations.Status).Name("password.confirmation")
		})

		route.Middleware(auth.RequireVerifiedEmail{}).Redirect("/dashboard", "/apps").Name("dashboard")
	})
}

func settingsRoutes(route *routing.Router) {
	signedIn := route.Middleware(auth.Authenticate{})

	signedIn.Redirect("/settings", "/settings/profile")
	signedIn.Get("/settings/profile", profile.Edit).Name("profile.edit")
	signedIn.Patch("/settings/profile", profile.Update).Name("profile.update")

	verified := signedIn.Middleware(auth.RequireVerifiedEmail{})

	verified.Inertia("/settings/appearance", "settings/appearance").Name("appearance.edit")

	// Deleting the account, the security page and two-factor all ask for the
	// password, so they go when passwords do.
	withPassword := verified.Middleware(signin.Passwords{})

	withPassword.Delete("/settings/profile", profile.Destroy).Name("profile.destroy")
	withPassword.Get("/settings/security", security.Edit).Name("security.edit").
		Middleware(passwordconfirmations.Required{})
	withPassword.Put("/settings/password", passwords.Update).Name("user-password.update").
		Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-update"))

	confirmed := withPassword.Middleware(passwordconfirmations.Required{})

	confirmed.Post("/user/two-factor-authentication", twofactor.Store).Name("two-factor.enable")
	confirmed.Delete("/user/two-factor-authentication", twofactor.Destroy).Name("two-factor.disable")
	confirmed.Post("/user/confirmed-two-factor-authentication", twofactorconfirmations.Store).Name("two-factor.confirm")
	confirmed.Get("/user/two-factor-qr-code", twofactorqrcodes.Show).Name("two-factor.qr-code")
	confirmed.Get("/user/two-factor-secret-key", twofactorsecretkeys.Show).Name("two-factor.secret-key")
	confirmed.Get("/user/two-factor-recovery-codes", recoverycodes.Index).Name("two-factor.recovery-codes")
	confirmed.Post("/user/two-factor-recovery-codes", recoverycodes.Store).Name("two-factor.regenerate-recovery-codes")
}

// installRoutes are signed rather than authenticated: iOS hands these URLs to
// installd and the profile installer, which carry none of Safari's cookies...
func installRoutes(route *routing.Router) {
	signed := route.Middleware(middleware.ValidateSignature{})

	signed.Get("/install/{build}/manifest.plist", installmanifests.Show).Name("install.manifest")
	signed.Get("/install/{build}/download", installdownloads.Show).Name("install.download")
	signed.Post("/devices/enroll/{user}", deviceenrollments.Store).Name("devices.enroll.callback").
		Without(middleware.ValidateCSRFToken{})
}

func testerRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/apps", catalog.Index).Name("catalog.index")
		route.Get("/apps/{app}", catalog.Show).Name("catalog.show")
		route.Post("/apps/{app}/watch", appwatches.Store).Name("catalog.watch.store")
		route.Delete("/apps/{app}/watch", appwatches.Destroy).Name("catalog.watch.destroy")

		route.Post("/builds/{build}/install", installs.Store).Name("install.store")

		route.Get("/devices/enroll", deviceenrollments.Show).Name("devices.enroll")
		route.Get("/devices/enroll/done/{device}", enrolleddevices.Show).Name("devices.enroll.done")
		route.Post("/devices", devices.Store).Name("devices.store")
		route.Put("/devices/{device}", devices.Update).Name("devices.update")
		route.Delete("/devices/{device}", devices.Destroy).Name("devices.destroy")

		route.Post("/push", pushsubscriptions.Store).Name("push.store")
		route.Delete("/push", pushsubscriptions.Destroy).Name("push.destroy")
	})
}

func adminRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}, admin.Required{}).Group(func(route *routing.Router) {
		route.Get("/admin/apps", adminapps.Index).Name("admin.apps.index")
		route.Get("/admin/apps/{app}", adminapps.Show).Name("admin.apps.show")
		route.Put("/admin/apps/{app}", adminapps.Update).Name("admin.apps.update")

		route.Post("/admin/sync", syncs.Store).Name("admin.sync")

		route.Get("/admin/index-feed", indexfeeds.Show).Name("admin.index-feed.show")
		route.Post("/admin/index-feed", indexfeeds.Store).Name("admin.index-feed.store")

		route.Get("/admin/installs", installevents.Index).Name("admin.installs.index")
		route.Get("/admin/devices", admindevices.Index).Name("admin.devices.index")
		route.Post("/admin/devices/{device}/register", deviceregistrations.Store).Name("admin.devices.register")
	})
}
