package installs

import (
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StartInstall struct {
	DeviceID *int64 `json:"device_id"`
}

// Store starts an install and hands the PWA the URL to go to.
func Store(r *web.Request) *web.Response {
	build, err := model.FromRoute[models.Build](r, "build")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Bind[StartInstall]()
	if err != nil {
		return web.Fail(err)
	}

	requester := actions.Requester{
		User:      *models.CurrentUser(r),
		IPAddress: r.IP(),
		UserAgent: r.Header.Get("User-Agent"),
	}
	if form.DeviceID != nil {
		requester.DeviceID = *form.DeviceID
	}

	install, err := actions.StartInstall(r, build, requester)
	var refused actions.ErrNotInstallable
	if errors.As(err, &refused) {
		return web.JSON(map[string]string{"message": refused.Message}).WithStatus(http.StatusUnprocessableEntity)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(install)
}
