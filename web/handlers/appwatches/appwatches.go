package appwatches

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	app, err := model.FromRoute[models.App](r, "app")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	exists, err := model.Query[models.AppWatch]().WhereEq("user_id", user.ID).WhereEq("app_id", app.ID).WhereNull("feed_kind").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		if err := model.Create(r, &models.AppWatch{UserID: user.ID, AppID: app.ID}); err != nil {
			return web.Fail(err)
		}
	}

	toast.Success(r, "You will be notified about new "+app.Name+" builds.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	app, err := model.FromRoute[models.App](r, "app")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if _, err := model.Query[models.AppWatch]().WhereEq("user_id", user.ID).WhereEq("app_id", app.ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	toast.Info(r, "Notifications turned off for "+app.Name+".")

	return web.Back()
}
