package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":                       "testing",
			"APP_DEBUG":                     "true",
			"BCRYPT_ROUNDS":                 "4",
			"BROADCAST_CONNECTION":          "discard",
			"CACHE_STORE":                   "memory",
			"FEATURE_STORE":                 "memory",
			"INERTIA_SSR":                   "false",
			"MAIL_MAILER":                   "log",
			"OTEL_SDK_DISABLED":             "true",
			"QUEUE_CONNECTION":              "sync",
			"SEARCH_ENGINE":                 "database",
			"SESSION_DRIVER":                "memory",
			"SMS_SENDER":                    "log",
			"SPARKLY_DISK":                  "public",
			"SPARKLY_PREFIX":                "",
			"VAPID_PUBLIC_KEY":              "",
			"VAPID_PRIVATE_KEY":             "",
			"APP_STORE_CONNECT_KEY_ID":      "",
			"APP_STORE_CONNECT_ISSUER_ID":   "",
			"APP_STORE_CONNECT_PRIVATE_KEY": "",
			"WORKFLOW_STORE":                "memory",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.FakeDisk("public"),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
