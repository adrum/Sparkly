package feature_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/urls"
	"go.laravel.com/webtest"

	"app/actions"
	"app/appstoreconnect"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

const enrollUDID = "00008110-001A2B3C4D5E801E"

// enrollmentBody is what iOS posts back: a CMS envelope around a plist. Only
// the plist matters, so binary noise stands in for the signature around it.
func enrollmentBody(attributes map[string]string) []byte {
	var pairs strings.Builder
	for key, value := range attributes {
		fmt.Fprintf(&pairs, "<key>%s</key><string>%s</string>", key, value)
	}

	return []byte("\x30\x80\x06\x09\x2a\x86\x48\x86\xf7\x0d\x01\x07\x02\xa0\x80" +
		`<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` +
		`<plist version="1.0"><dict>` + pairs.String() + `</dict></plist>` +
		"\x00\x00\xa0\x82\x0c\x01")
}

func callbackURL(t *testing.T, client *laraveltest.Client, user models.User) string {
	t.Helper()

	link, err := urls.TemporarySignedRoute(client.Context(), "devices.enroll.callback", time.Hour, "user", user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return link
}

func postEnrollment(t *testing.T, client *laraveltest.Client, user models.User, body []byte) *webtest.Response {
	t.Helper()

	return client.WithoutRedirects().PostBody(callbackURL(t, client, user), "application/pkcs7-signature", body)
}

func configureAppStoreConnect(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	apple := &services.From(client.Context()).AppStoreConnect
	apple.KeyID = "KEY123"
	apple.IssuerID = "issuer-uuid"
	apple.PrivateKey = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	apple.RegisterDevices = true
	apple.BaseURL = "https://asc.test"
}

func TestTheProfileCallbackIsSignedForTheTester(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	res := client.ActingAs(&user).Get("/devices/enroll").AssertOK().
		AssertHeaderContains("Content-Type", "application/x-apple-aspen-config")

	for _, want := range []string{"<string>Profile Service</string>", "<string>UDID</string>", "/devices/enroll/" + itoa(user.ID) + "?", "signature="} {
		if !strings.Contains(res.Body, want) {
			t.Errorf("profile has no %q", want)
		}
	}
}

func TestTheProfileRequiresSigningIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/devices/enroll").AssertRedirect("/login")
}

func TestEnrollmentRecordsTheDeviceAndRedirectsSafari(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	res := postEnrollment(t, client, user, enrollmentBody(map[string]string{
		"UDID": enrollUDID, "PRODUCT": "iPhone17,1", "VERSION": "23A341", "DEVICE_NAME": "Ana’s iPhone",
	}))

	device, err := model.Query[models.Device]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	res.AssertMovedPermanently().AssertRedirectContains("/devices/enroll/done/" + itoa(device.ID))

	if device.UserID != user.ID || *device.UDID != strings.ToLower(enrollUDID) || device.Name != "Ana’s iPhone" ||
		*device.DeviceModel != "iPhone17,1" || *device.OSVersion != "23A341" || device.EnrolledAt == nil {
		t.Errorf("device: %+v", device)
	}
}

func TestEnrollingAgainUpdatesTheDeviceInPlace(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	existing := client.Create(factories.Device.For(user, "user"), func(d *models.Device) {
		d.Name = "Work phone"
		d.UDID = new(strings.ToUpper(enrollUDID))
	})

	postEnrollment(t, client, user, enrollmentBody(map[string]string{"UDID": enrollUDID, "PRODUCT": "iPhone17,1"})).AssertMovedPermanently()

	client.AssertDatabaseCount("devices", 1)
	client.AssertDatabaseHas("devices", db.Values{"id": existing.ID, "name": "Work phone", "model": "iPhone17,1"})
}

func TestADeviceIsNamedAfterItsProductWhenIOSWithholdsTheName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	postEnrollment(t, client, user, enrollmentBody(map[string]string{"UDID": enrollUDID, "PRODUCT": "iPad16,3"})).AssertMovedPermanently()

	client.AssertDatabaseHas("devices", db.Values{"name": "iPad"})
}

func TestAnUnsignedCallbackIsRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostBody("/devices/enroll/"+itoa(user.ID), "application/pkcs7-signature", enrollmentBody(map[string]string{"UDID": enrollUDID})).
		AssertForbidden()
	client.AssertDatabaseCount("devices", 0)
}

func TestACallbackWithoutAValidUDIDIsRejected(t *testing.T) {
	for name, body := range map[string][]byte{
		"no plist":       []byte("not a profile response"),
		"no UDID":        enrollmentBody(map[string]string{"PRODUCT": "iPhone17,1"}),
		"malformed UDID": enrollmentBody(map[string]string{"UDID": "not-a-udid"}),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)

			postEnrollment(t, client, user, body).AssertBadRequest()
			client.AssertDatabaseCount("devices", 0)
		})
	}
}

func TestTheDonePageIsOnlyForTheDevicesOwner(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	device := client.Create(factories.Device.For(user, "user"))
	stranger := client.Create(factories.User)

	client.ActingAs(&user).Get("/devices/enroll/done/" + itoa(device.ID)).AssertRedirect("/apps")
	client.ActingAs(&stranger).Get("/devices/enroll/done/" + itoa(device.ID)).AssertForbidden()
}

func TestEnrollmentQueuesRegistrationOnceAppStoreConnectIsConfigured(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	configureAppStoreConnect(t, client)
	user := client.Create(factories.User)

	postEnrollment(t, client, user, enrollmentBody(map[string]string{"UDID": enrollUDID})).AssertMovedPermanently()

	queued.AssertPushedTimes[actions.RegisterDevice](1)
}

func TestEnrollmentOnlyCollectsTheUDIDWithoutAppStoreConnect(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	postEnrollment(t, client, user, enrollmentBody(map[string]string{"UDID": enrollUDID})).AssertMovedPermanently()

	queued.AssertNotPushed[actions.RegisterDevice]()
}

func TestADeviceIsRegisteredWithAppStoreConnect(t *testing.T) {
	client := tests.New(t)
	configureAppStoreConnect(t, client)
	apple := httpclienttest.New(client).Respond("asc.test/v1/devices", httpclienttest.JSON(map[string]any{
		"data": map[string]string{"id": "APPLE-1", "type": "devices"},
	}).WithStatus(http.StatusCreated))
	user := client.Create(factories.User, func(u *models.User) { u.Email = "ana@example.com" })
	device := client.Create(factories.Device.For(user, "user"), func(d *models.Device) {
		d.Name = "Ana’s iPhone"
		d.UDID = new(enrollUDID)
	})

	if err := actions.RegisterDeviceWithApple(client.Context(), &device); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("devices", db.Values{"id": device.ID, "apple_device_id": "APPLE-1", "apple_registration_error": nil})
	apple.AssertSent(func(req *httpclienttest.Request) bool {
		var body struct {
			Data struct {
				Attributes map[string]string `json:"attributes"`
			} `json:"data"`
		}
		json.Unmarshal(req.Body, &body)

		return req.Method == http.MethodPost &&
			strings.HasPrefix(req.Header.Get("Authorization"), "Bearer ") &&
			body.Data.Attributes["name"] == "Ana’s iPhone (ana@example.com)" &&
			body.Data.Attributes["platform"] == "IOS" &&
			body.Data.Attributes["udid"] == enrollUDID
	})
}

func TestADeviceAppleAlreadyHasCountsAsRegistered(t *testing.T) {
	client := tests.New(t)
	configureAppStoreConnect(t, client)
	httpclienttest.New(client).
		Respond("asc.test/v1/devices?*", httpclienttest.JSON(map[string]any{"data": []map[string]string{{"id": "APPLE-EXISTING"}}})).
		Respond("asc.test/v1/devices", httpclienttest.JSON(map[string]any{
			"errors": []map[string]string{{"status": "409", "detail": "already exists"}},
		}).WithStatus(http.StatusConflict))
	device := client.Create(factories.Device, func(d *models.Device) { d.UDID = new(enrollUDID) })

	if err := actions.RegisterDeviceWithApple(client.Context(), &device); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("devices", db.Values{"id": device.ID, "apple_device_id": "APPLE-EXISTING"})
}

func TestWhyAppleRefusedADeviceIsRecorded(t *testing.T) {
	client := tests.New(t)
	configureAppStoreConnect(t, client)
	httpclienttest.New(client).Respond("asc.test/*", httpclienttest.JSON(map[string]any{
		"errors": []map[string]string{{"status": "403", "detail": "The device limit has been reached."}},
	}).WithStatus(http.StatusForbidden))
	device := client.Create(factories.Device, func(d *models.Device) { d.UDID = new(enrollUDID) })

	if err := actions.RegisterDeviceWithApple(client.Context(), &device); err == nil {
		t.Fatal("expected an error")
	}

	stored, err := model.Find[models.Device](client.Context(), device.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.AppleDeviceID != nil || stored.AppleRegistrationError == nil || !strings.Contains(*stored.AppleRegistrationError, "The device limit has been reached.") {
		t.Errorf("device: id %v, error %v", stored.AppleDeviceID, stored.AppleRegistrationError)
	}
}

func TestAppStoreConnectTokensAreES256ForTheConfiguredKey(t *testing.T) {
	client := tests.New(t)
	configureAppStoreConnect(t, client)
	apple := services.From(client.Context()).AppStoreConnect
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	token, err := appstoreconnect.Token(appstoreconnect.Key{KeyID: apple.KeyID, IssuerID: apple.IssuerID, PrivateKey: apple.PrivateKey}, now)
	if err != nil {
		t.Fatal(err)
	}

	parts := strings.Split(token, ".")
	decode := func(part string) map[string]any {
		raw, _ := base64.RawURLEncoding.DecodeString(part)
		var value map[string]any
		json.Unmarshal(raw, &value)
		return value
	}
	header, claims := decode(parts[0]), decode(parts[1])
	signature, _ := base64.RawURLEncoding.DecodeString(parts[2])

	if header["alg"] != "ES256" || header["kid"] != "KEY123" {
		t.Errorf("header: %v", header)
	}
	if claims["iss"] != "issuer-uuid" || claims["aud"] != "appstoreconnect-v1" || claims["exp"].(float64)-claims["iat"].(float64) > 20*60 {
		t.Errorf("claims: %v", claims)
	}
	if len(signature) != 64 {
		t.Errorf("signature is %d bytes; JOSE ES256 wants 64", len(signature))
	}
}

func TestAnAdminCanRetryRegisteringADevice(t *testing.T) {
	client := tests.New(t)
	configureAppStoreConnect(t, client)
	httpclienttest.New(client).Respond("asc.test/v1/devices", httpclienttest.JSON(map[string]any{
		"data": map[string]string{"id": "APPLE-2"},
	}).WithStatus(http.StatusCreated))
	device := client.Create(factories.Device, func(d *models.Device) { d.UDID = new(enrollUDID) })
	tester := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&tester).From("/admin/devices").Post("/admin/devices/"+itoa(device.ID)+"/register", nil).AssertNotFound()
	client.ActingAs(&admin).From("/admin/devices").Post("/admin/devices/"+itoa(device.ID)+"/register", nil).AssertRedirectBack()

	client.AssertDatabaseHas("devices", db.Values{"id": device.ID, "apple_device_id": "APPLE-2"})
}

func TestTheProfileIsSignedWhenACertificateIsConfigured(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("openssl is not installed")
	}

	client := tests.New(t)
	dir := t.TempDir()
	certificate, key := selfSignedCertificate(t, dir)
	enrollment := &services.From(client.Context()).Enrollment
	enrollment.Certificate = certificate
	enrollment.Key = key
	user := client.Create(factories.User)

	res := client.ActingAs(&user).Get("/devices/enroll").AssertOK()

	// DER CMS opens with a SEQUENCE, and still carries the plist inside...
	if res.Body[0] != 0x30 || !strings.Contains(res.Body, "<string>Profile Service</string>") {
		t.Errorf("not a signed profile: % x", []byte(res.Body[:min(16, len(res.Body))]))
	}
}

func selfSignedCertificate(t *testing.T, dir string) (certificate, key string) {
	t.Helper()

	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "builds.example.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &private.PublicKey, private)
	if err != nil {
		t.Fatal(err)
	}

	certificate = filepath.Join(dir, "cert.pem")
	key = filepath.Join(dir, "key.pem")
	os.WriteFile(certificate, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
	os.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(private)}), 0o600)

	return certificate, key
}

func TestThePublishedIndexPointsClientsAtEnrollment(t *testing.T) {
	client := tests.New(t)

	index, err := actions.BuildIndex(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(index.DeviceEnrollmentURL, "/devices/enroll") {
		t.Errorf("got %q", index.DeviceEnrollmentURL)
	}
}
