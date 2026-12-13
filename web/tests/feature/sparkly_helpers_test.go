package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/webpush"
)

// enablePush gives the test's application a VAPID key pair.
func enablePush(t *testing.T, client *laraveltest.Client) webpush.Keys {
	t.Helper()

	keys, err := webpush.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}

	push := &services.From(client.Context()).Push
	push.Enabled = true
	push.PublicKey = keys.PublicKey
	push.PrivateKey = keys.PrivateKey
	push.Subject = "mailto:builds@example.com"

	return keys
}

func subscribe(t *testing.T, client *laraveltest.Client, user models.User, endpoint string) models.PushSubscription {
	t.Helper()

	browser, err := webpush.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}

	subscription := models.PushSubscription{
		UserID:       user.ID,
		Endpoint:     endpoint,
		EndpointHash: models.HashEndpoint(endpoint),
		PublicKey:    browser.PublicKey,
		AuthToken:    "c2VjcmV0LWF1dGgtMTIzNA",
	}
	if err := model.Create(client.Context(), &subscription); err != nil {
		t.Fatal(err)
	}

	return subscription
}

func watch(t *testing.T, client *laraveltest.Client, user models.User, app models.App) {
	t.Helper()

	if err := model.Create(client.Context(), &models.AppWatch{UserID: user.ID, AppID: app.ID}); err != nil {
		t.Fatal(err)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
