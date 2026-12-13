package installdownloads

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Query struct {
	Event string `json:"event"`
}

// Show sends the device to a pre-signed object URL, so the artifact never
// passes through the app, and records that the download happened.
func Show(r *web.Request) *web.Response {
	build, err := model.FromRoute[models.Build](r, "build")
	if err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.MarkDownloaded(r, actions.ParseID(query.Event)); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(actions.ArtifactURL(r, build))
}
