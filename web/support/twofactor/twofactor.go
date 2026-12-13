package twofactor

import (
	"crypto/rand"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const recoveryCodeCount = 8

var validateOpts = totp.ValidateOpts{
	Period:    30,
	Skew:      1,
	Digits:    otp.DigitsSix,
	Algorithm: otp.AlgorithmSHA1,
}

func GenerateSecret() (string, error) {
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "app", AccountName: "app", SecretSize: 20})
	if err != nil {
		return "", err
	}

	return key.Secret(), nil
}

func Verify(secret, code string, at time.Time) bool {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 {
		return false
	}

	valid, err := totp.ValidateCustom(code, secret, at, validateOpts)

	return err == nil && valid
}

func URL(issuer, account, secret string) string {
	label := url.PathEscape(issuer) + ":" + url.PathEscape(account)
	query := url.Values{"secret": {secret}, "issuer": {issuer}}

	return "otpauth://totp/" + label + "?" + query.Encode()
}

func QRCodeSVG(content string) (string, error) {
	code, err := qr.Encode(content, qr.M, qr.Auto)
	if err != nil {
		return "", err
	}

	return svg(code, 192, 4), nil
}

func RecoveryCodes() []string {
	codes := make([]string, recoveryCodeCount)
	for i := range codes {
		codes[i] = RecoveryCode()
	}

	return codes
}

func RecoveryCode() string {
	return randomString(10) + "-" + randomString(10)
}

func ReplaceRecoveryCode(codes []string, used string) ([]string, bool) {
	index := slices.Index(codes, used)
	if index < 0 {
		return codes, false
	}

	replaced := slices.Clone(codes)
	replaced[index] = RecoveryCode()

	return replaced, true
}

func svg(code barcode.Barcode, size, margin int) string {
	modules := code.Bounds().Dx()
	total := modules + margin*2

	var path strings.Builder
	for y := range modules {
		for x := range modules {
			if r, _, _, _ := code.At(x, y).RGBA(); r == 0 {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+margin, y+margin)
			}
		}
	}

	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" shape-rendering="crispEdges">`+
			`<rect width="100%%" height="100%%" fill="#ffffff"/><path fill="#2d3748" d="%s"/></svg>`,
		size, size, total, total, path.String(),
	)
}

const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func randomString(length int) string {
	out := make([]byte, length)
	for i := range out {
		out[i] = alphabet[randIndex(len(alphabet))]
	}

	return string(out)
}

func randIndex(n int) int {
	var b [1]byte
	for {
		_, _ = rand.Read(b[:])
		if int(b[0]) < 256-256%n {
			return int(b[0]) % n
		}
	}
}
