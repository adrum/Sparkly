package admindevices

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/present"
)

// Index lists every tester device: the list to feed into provisioning
// profiles when a build won't install.
func Index(r *web.Request) *web.Response {
	devices, err := model.Query[models.Device]().
		With("user", "push_subscriptions").
		OrderByRaw("last_seen_at desc nulls last").
		OrderByDesc("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/devices", inertia.Props{
		"devices": devices.Map(func(device models.Device) present.Device {
			return present.DeviceOf(device, true)
		}),
		"canRegisterWithApple": services.From(r).AppStoreConnect.IsConfigured(),
	})
}
