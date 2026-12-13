package deviceregistrations

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

// Store registers a device with the Apple Developer account, or retries one
// that failed.
func Store(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r, "device")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RegisterDeviceWithApple(r, &device); err != nil {
		toast.Error(r, err.Error())
		return web.Back()
	}

	toast.Success(r, device.Name+" is registered with Apple.")

	return web.Back()
}
