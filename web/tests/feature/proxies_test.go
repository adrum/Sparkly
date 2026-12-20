package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestATrustedProxysHTTPSHeaderIsHonored(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "*", "APP_URL": "https://sparkly.example.com"}))

	client.WithoutRedirects().
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-Host", "sparkly.example.com").
		Get("/apps").
		AssertRedirectContains("https://sparkly.example.com/login")
}

func TestForwardedHeadersAreIgnoredWithoutATrustedProxy(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "", "APP_URL": "http://sparkly.example.com"}))

	res := client.WithoutRedirects().
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-Host", "sparkly.example.com").
		Get("/apps")

	if location := res.Header.Get("Location"); len(location) >= 8 && location[:8] == "https://" {
		t.Errorf("an untrusted X-Forwarded-Proto was honored: %s", location)
	}
}
