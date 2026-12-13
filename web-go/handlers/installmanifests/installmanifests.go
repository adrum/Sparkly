package installmanifests

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show serves the plist installd reads to find the IPA.
func Show(r *web.Request) *web.Response {
	build, err := model.Query[models.Build]().With("feed").FromRoute(r, "build")
	if err != nil {
		return web.Fail(err)
	}
	if !build.IsInstallable() {
		return web.Abort(http.StatusNotFound)
	}

	manifest, err := actions.InstallManifest(r, build)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(manifest).
		WithHeader("Content-Type", "application/xml").
		WithHeader("Cache-Control", "no-store")
}
