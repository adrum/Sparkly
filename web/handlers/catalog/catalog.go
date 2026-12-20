package catalog

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/present"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	apps, err := model.Query[models.App]().
		WhereEq("is_hidden", false).
		With("feeds").
		WithMax("builds", "published_at").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	watched, err := model.Query[models.AppWatch]().WhereEq("user_id", user.ID).Pluck[int64](r, "app_id")
	if err != nil {
		return web.Fail(err)
	}

	presented := make([]present.App, 0, len(apps))
	for _, app := range apps {
		presented = append(presented, present.AppOf(r, app, present.Detail{Feeds: true, IsWatched: contains(watched, app.ID)}))
	}

	devices, err := userDevices(r, user)
	if err != nil {
		return web.Fail(err)
	}

	var pushKey *string
	if push := services.From(r).Push; push.IsConfigured() {
		pushKey = &push.PublicKey
	}

	return inertia.Render("catalog/index", inertia.Props{
		"apps":          presented,
		"devices":       devices,
		"pushPublicKey": pushKey,
		"indexURL":      actions.PublicURL(r, services.From(r).Builds.IndexKey),
	})
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	app, err := model.Query[models.App]().
		WithWhere("feeds.builds", models.InFeedOrder).
		WithMax("builds", "published_at").
		FromRoute(r, "app")
	if err != nil {
		return web.Fail(err)
	}
	if app.IsHidden {
		return web.Abort(http.StatusNotFound)
	}

	isWatched, err := model.Query[models.AppWatch]().
		WhereEq("user_id", user.ID).
		WhereEq("app_id", app.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	devices, err := userDevices(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("catalog/show", inertia.Props{
		"app":     present.AppOf(r, app, present.Detail{Feeds: true, Builds: true, IsWatched: isWatched}),
		"devices": devices,
	})
}

func userDevices(r *web.Request, user *models.User) ([]present.Device, error) {
	devices, err := model.Query[models.Device]().
		WhereEq("user_id", user.ID).
		With("push_subscriptions").
		OrderBy("name").
		Get(r)
	if err != nil {
		return nil, err
	}

	return present.Devices(devices, false), nil
}

func contains(ids []int64, id int64) bool {
	for _, candidate := range ids {
		if candidate == id {
			return true
		}
	}

	return false
}
