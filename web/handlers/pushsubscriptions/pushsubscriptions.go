package pushsubscriptions

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Keys struct {
	P256DH string `json:"p256dh"`
	Auth   string `json:"auth"`
}

type Subscribe struct {
	Endpoint string `json:"endpoint"`
	Keys     Keys   `json:"keys"`
	DeviceID *int64 `json:"device_id"`
}

func (f *Subscribe) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required, rule.URL, rule.Max(2048)),
		rule.Field(&f.Keys.P256DH, rule.Required, rule.Max(255)),
		rule.Field(&f.Keys.Auth, rule.Required, rule.Max(255)),
		rule.Field(&f.DeviceID, model.Exists[models.Device]().Where("user_id", models.CurrentUser(r).ID)),
	), nil
}

type Unsubscribe struct {
	Endpoint string `json:"endpoint"`
}

func (f *Unsubscribe) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Endpoint, rule.Required, rule.Max(2048)))
}

// Store keys a subscription on its endpoint, not its user: browsers reissue
// endpoints freely, and one endpoint must never belong to two accounts.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Subscribe]()
	if err != nil {
		return web.Fail(err)
	}

	_, _, err = model.UpdateOrCreate[models.PushSubscription](r,
		db.Values{"endpoint_hash": models.HashEndpoint(form.Endpoint)},
		db.Values{
			"user_id":          models.CurrentUser(r).ID,
			"device_id":        form.DeviceID,
			"endpoint":         form.Endpoint,
			"public_key":       form.Keys.P256DH,
			"auth_token":       form.Keys.Auth,
			"content_encoding": "aes128gcm",
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "subscribed"})
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Unsubscribe]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Query[models.PushSubscription]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("endpoint_hash", models.HashEndpoint(form.Endpoint)).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": "unsubscribed"})
}
