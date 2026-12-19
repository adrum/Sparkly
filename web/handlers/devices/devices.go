package devices

import (
	"crypto/rand"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
)

// DeviceForm is a device a tester describes by hand. The UDID is optional: a
// browser can't read it, and on iOS enrollment reads it instead.
type DeviceForm struct {
	Name      string          `json:"name"`
	Platform  models.Platform `json:"platform"`
	UDID      *string         `json:"udid"`
	Model     *string         `json:"model"`
	OSVersion *string         `json:"os_version"`
}

func (f *DeviceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Platform, rule.Required, rule.In(models.IOS, models.Android)),
		rule.Field(&f.UDID, rule.Max(64), rule.Regex(`^[0-9A-Fa-f-]+$`)),
		rule.Field(&f.Model, rule.Max(255)),
		rule.Field(&f.OSVersion, rule.Max(64)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[DeviceForm]()
	if err != nil {
		return web.Fail(err)
	}

	device := models.Device{
		UserID:      models.CurrentUser(r).ID,
		Name:        form.Name,
		Platform:    form.Platform,
		UDID:        form.UDID,
		DeviceModel: form.Model,
		OSVersion:   form.OSVersion,
		Token:       rand.Text() + rand.Text(),
	}
	if err := model.Create(r, &device); err != nil {
		return web.Fail(err)
	}

	toast.Success(r, "Device added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r, "device")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageDevice(&device)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DeviceForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &device, db.Values{
		"name":       form.Name,
		"platform":   form.Platform,
		"udid":       form.UDID,
		"model":      form.Model,
		"os_version": form.OSVersion,
	})
	if err != nil {
		return web.Fail(err)
	}

	toast.Success(r, "Device updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	device, err := model.FromRoute[models.Device](r, "device")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageDevice(&device)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &device); err != nil {
		return web.Fail(err)
	}

	toast.Success(r, "Device removed.")

	return web.Back()
}
