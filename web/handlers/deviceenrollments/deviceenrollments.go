// Package deviceenrollments collects an iPhone or iPad's UDID with a Profile
// Service profile, so testers never have to find and type it:
//
//  1. Show: a signed-in tester opens /devices/enroll in Safari on the device
//     and gets the profile, with a callback URL signed for them.
//  2. Store: iOS posts the device's attributes to that URL while the profile
//     installs, and follows the redirect it gets back.
package deviceenrollments

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	profile, err := actions.EnrollmentProfile(r, *models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment("register-device.mobileconfig", bytes.NewReader(profile)).
		WithHeader("Content-Type", actions.ProfileContentType).
		WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return web.Fail(err)
	}

	attributes, err := actions.ReadDeviceAttributes(body)
	if errors.Is(err, actions.ErrUnreadableEnrollment) {
		slog.WarnContext(r, "A device enrollment response could not be read.", "user", user.ID)
		return web.Abort(http.StatusBadRequest)
	}
	if err != nil {
		return web.Fail(err)
	}

	device, err := actions.EnrollDevice(r, user, attributes)
	if err != nil {
		return web.Fail(err)
	}

	// iOS only follows a 301 here; anything else leaves a blank sheet...
	done, err := urls.Route(r, "devices.enroll.done", "device", device.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(done).WithStatus(http.StatusMovedPermanently)
}
