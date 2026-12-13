package indexfeeds

import (
	"context"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	settings := services.From(r).Builds

	return inertia.Render("admin/index-feed", inertia.Props{
		"index": inertia.Defer(func(ctx context.Context) (actions.Index, error) {
			return actions.BuildIndex(ctx)
		}),
		"indexKey":    settings.IndexKey,
		"disk":        settings.Disk,
		"autoPublish": settings.PublishIndex,
	})
}

func Store(r *web.Request) *web.Response {
	index, err := actions.PublishIndex(r)
	if err != nil {
		return web.Fail(err)
	}

	toast.Success(r, fmt.Sprintf("%d entries published.", len(index.Apps)))

	return web.Back()
}
