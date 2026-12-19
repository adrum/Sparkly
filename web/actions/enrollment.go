package actions

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/appstoreconnect"
	"app/models"
	"app/services"
)

// ProfileContentType makes Safari offer to install the profile.
const ProfileContentType = "application/x-apple-aspen-config"

// DeviceAttributes is what iOS reports back to the profile's callback.
type DeviceAttributes struct {
	UDID       string
	Product    string
	Version    string
	DeviceName string
}

// ErrUnreadableEnrollment means the callback body held no usable device.
var ErrUnreadableEnrollment = errors.New("the enrollment response has no valid device")

var udidPattern = regexp.MustCompile(`^(?i:[0-9a-f]{40}|[0-9a-f]{8}-[0-9a-f]{16})$`)

// EnrollmentProfile is the .mobileconfig that asks iOS for the device's UDID:
// a "Profile Service" payload. iOS posts the attributes to the callback while
// it installs and keeps nothing on the device. The callback is signed for this
// tester, because iOS posts it from a process with none of Safari's cookies.
func EnrollmentProfile(ctx context.Context, user models.User) ([]byte, error) {
	settings := services.From(ctx).Enrollment

	callback, err := urls.TemporarySignedRoute(ctx, "devices.enroll.callback", settings.TTL, "user", user.ID)
	if err != nil {
		return nil, err
	}

	profile := plist(map[string]any{
		"PayloadContent": orderedDict{
			{"URL", callback},
			{"DeviceAttributes", []string{"UDID", "PRODUCT", "VERSION", "DEVICE_NAME"}},
			{"Challenge", rand.Text()},
		},
		"PayloadOrganization": settings.Organization,
		"PayloadDisplayName":  "Register this device",
		"PayloadDescription":  settings.Organization + " reads this device's identifier so test builds can be signed for it. Nothing stays installed.",
		"PayloadIdentifier":   settings.Identifier,
		"PayloadUUID":         strings.ToUpper(uuid.NewV4().String()),
		"PayloadType":         "Profile Service",
		"PayloadVersion":      1,
	})

	if settings.Certificate == "" || settings.Key == "" {
		return profile, nil
	}

	return signProfile(ctx, profile, settings)
}

// signProfile wraps the profile in DER CMS so iOS shows it as verified. Go's
// standard library can't produce CMS, and openssl (or macOS's LibreSSL) is on
// every server that has the certificate...
func signProfile(ctx context.Context, profile []byte, settings services.Enrollment) ([]byte, error) {
	dir, err := os.MkdirTemp("", "enrollment")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	in := filepath.Join(dir, "profile.mobileconfig")
	out := filepath.Join(dir, "profile.signed")
	if err := os.WriteFile(in, profile, 0o600); err != nil {
		return nil, err
	}

	args := []string{"smime", "-sign", "-nodetach", "-binary", "-outform", "der",
		"-signer", settings.Certificate, "-inkey", settings.Key, "-in", in, "-out", out}
	if settings.Chain != "" {
		args = append(args, "-certfile", settings.Chain)
	}

	res, err := process.Run(ctx, "openssl", args...)
	if err != nil {
		return nil, fmt.Errorf("signing the enrollment profile: %w", err)
	}
	if err := res.EnsureSuccessful(); err != nil {
		return nil, fmt.Errorf("signing the enrollment profile: %w: %s", err, res.ErrorOutput)
	}

	return os.ReadFile(out)
}

// ReadDeviceAttributes pulls the device out of what iOS posts back: a CMS
// envelope, signed by the device, around an XML plist that sits in it
// uncompressed. The signature isn't checked: the URL is signed for one
// tester, and a UDID isn't a secret.
func ReadDeviceAttributes(body []byte) (DeviceAttributes, error) {
	start := bytes.Index(body, []byte("<?xml"))
	end := bytes.Index(body, []byte("</plist>"))
	if start < 0 || end < start {
		return DeviceAttributes{}, ErrUnreadableEnrollment
	}

	values, err := readDict(body[start : end+len("</plist>")])
	if err != nil {
		return DeviceAttributes{}, ErrUnreadableEnrollment
	}

	attributes := DeviceAttributes{
		UDID:       values["UDID"],
		Product:    values["PRODUCT"],
		Version:    values["VERSION"],
		DeviceName: values["DEVICE_NAME"],
	}

	// 40 hex characters, or 8-dash-16 on devices since the iPhone XS...
	if !udidPattern.MatchString(attributes.UDID) {
		return DeviceAttributes{}, ErrUnreadableEnrollment
	}

	return attributes, nil
}

// EnrollDevice records a device iOS reported, updating it in place if the
// tester enrolled it before, and hands it to the developer account when App
// Store Connect is configured.
func EnrollDevice(ctx context.Context, user models.User, attributes DeviceAttributes) (models.Device, error) {
	udid := strings.ToLower(attributes.UDID)
	now := date.Now(ctx)

	device, err := model.Query[models.Device]().
		WhereEq("user_id", user.ID).
		WhereRaw("lower(udid) = ?", udid).
		First(ctx)
	isNew := db.IsNotFound(err)
	if err != nil && !isNew {
		return device, err
	}

	if isNew {
		device = models.Device{UserID: user.ID, Platform: models.IOS, Name: deviceName(attributes), Token: rand.Text() + rand.Text()}
	}

	device.UDID = &udid
	device.EnrolledAt = &now
	device.LastSeenAt = &now
	if attributes.Product != "" {
		device.DeviceModel = &attributes.Product
	}
	// VERSION is the OS build (23A341), the only version iOS reports here...
	if attributes.Version != "" {
		device.OSVersion = &attributes.Version
	}

	if isNew {
		err = model.Create(ctx, &device)
	} else {
		err = model.Save(ctx, &device)
	}
	if err != nil {
		return device, err
	}

	apple := services.From(ctx).AppStoreConnect
	if apple.IsConfigured() && apple.RegisterDevices && device.AppleDeviceID == nil {
		if _, err := queue.Dispatch(ctx, RegisterDevice{DeviceID: device.ID}); err != nil {
			return device, err
		}
	}

	return device, nil
}

// RegisterDevice adds an enrolled device to the Apple Developer account.
type RegisterDevice struct {
	DeviceID int64
}

func (RegisterDevice) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}

func (j RegisterDevice) Handle(ctx context.Context) error {
	device, err := model.Find[models.Device](ctx, j.DeviceID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return RegisterDeviceWithApple(ctx, &device)
}

// RegisterDeviceWithApple registers the device and records the outcome on it,
// so a refusal shows up where an admin will see it, not only in a log.
func RegisterDeviceWithApple(ctx context.Context, device *models.Device) error {
	if device.UDID == nil || *device.UDID == "" {
		return model.Update(ctx, device, db.Values{"apple_registration_error": "This device has no UDID to register."})
	}

	if err := model.Load(ctx, device, "user"); err != nil {
		return err
	}

	// The developer portal shows only the name, so it says whose device it is...
	name := device.Name
	if device.User != nil {
		name = fmt.Sprintf("%s (%s)", device.Name, device.User.Email)
	}

	settings := services.From(ctx).AppStoreConnect
	key := appstoreconnect.Key{KeyID: settings.KeyID, IssuerID: settings.IssuerID, PrivateKey: settings.PrivateKey, BaseURL: settings.BaseURL}

	id, err := appstoreconnect.RegisterDevice(ctx, key, name, *device.UDID)
	if err != nil {
		if recordErr := model.Update(ctx, device, db.Values{"apple_registration_error": err.Error()}); recordErr != nil {
			return errors.Join(err, recordErr)
		}

		return err
	}

	return model.Update(ctx, device, db.Values{
		"apple_device_id":          id,
		"apple_registered_at":      date.Now(ctx),
		"apple_registration_error": nil,
	})
}

func deviceName(attributes DeviceAttributes) string {
	if name := strings.TrimSpace(attributes.DeviceName); name != "" {
		return name
	}

	switch {
	case strings.HasPrefix(attributes.Product, "iPad"):
		return "iPad"
	case strings.HasPrefix(attributes.Product, "iPod"):
		return "iPod touch"
	default:
		return "iPhone"
	}
}

// readDict reads the top-level <dict> of a plist as string values.
func readDict(data []byte) (map[string]string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	values := map[string]string{}

	var key, element string
	depth := 0
	for {
		token, err := decoder.Token()
		if err != nil {
			if len(values) > 0 {
				return values, nil
			}
			return nil, err
		}

		switch t := token.(type) {
		case xml.StartElement:
			depth++
			element = t.Name.Local
		case xml.EndElement:
			depth--
			element = ""
		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if depth != 3 || text == "" {
				continue
			}
			if element == "key" {
				key = text
			} else if key != "" {
				values[key] = text
				key = ""
			}
		}
	}
}

// orderedDict keeps a plist dict's keys in the order written.
type orderedDict [][2]any

func plist(root map[string]any) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">`)
	writePlist(&b, root)
	b.WriteString("</plist>\n")

	return b.Bytes()
}

func writePlist(b *bytes.Buffer, value any) {
	switch v := value.(type) {
	case int:
		fmt.Fprintf(b, "<integer>%d</integer>", v)
	case string:
		b.WriteString("<string>" + escape(v) + "</string>")
	case []string:
		b.WriteString("<array>")
		for _, item := range v {
			writePlist(b, item)
		}
		b.WriteString("</array>")
	case orderedDict:
		b.WriteString("<dict>")
		for _, entry := range v {
			b.WriteString("<key>" + escape(entry[0].(string)) + "</key>")
			writePlist(b, entry[1])
		}
		b.WriteString("</dict>")
	case map[string]any:
		b.WriteString("<dict>")
		for _, key := range slices.Sorted(maps.Keys(v)) {
			b.WriteString("<key>" + escape(key) + "</key>")
			writePlist(b, v[key])
		}
		b.WriteString("</dict>")
	}
}
