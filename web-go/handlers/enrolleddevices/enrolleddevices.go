package enrolleddevices

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
)

// Show is where Safari lands after iOS reports an enrolled device.
func Show(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r, "device")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageDevice(&device)); err != nil {
		return web.Fail(err)
	}

	toast.Success(r, device.Name+" is registered. New builds will include it.")

	return web.RedirectRoute("catalog.index")
}
