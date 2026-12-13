package syncs

import (
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/support/toast"
)

type StartSync struct {
	App string `json:"app"`
}

// Store queues a rescan of the build disk, for one app or all of them.
func Store(r *web.Request) *web.Response {
	form, err := r.Bind[StartSync]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, actions.SyncCatalogJob{Slug: form.App}); err != nil {
		return web.Fail(err)
	}

	toast.Info(r, "Sync queued. Builds will appear as they are found.")

	return web.Back()
}
