package feature_test

import (
	"go.laravel.com/laraveltest"
)

func confirmedSession(client *laraveltest.Client) map[string]any {
	return map[string]any{"auth.password_confirmed_at": client.Now().Unix()}
}
