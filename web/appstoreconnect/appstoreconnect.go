// Package appstoreconnect is the slice of the App Store Connect API Sparkly
// uses: registering devices, so ad-hoc and development builds are signed for
// them. It authenticates with a team API key, an ES256 JWT at most 20 minutes
// long.
package appstoreconnect

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"go.laravel.com/httpclient"

	"app/webpush"
)

// Key is a team API key from App Store Connect → Users and Access →
// Integrations. PrivateKey holds the .p8's contents or a path to it.
type Key struct {
	KeyID      string
	IssuerID   string
	PrivateKey string
	BaseURL    string
}

func (k Key) IsConfigured() bool {
	return k.KeyID != "" && k.IssuerID != "" && k.PrivateKey != ""
}

type errorBody struct {
	Errors []struct {
		Title  string `json:"title"`
		Detail string `json:"detail"`
	} `json:"errors"`
}

type deviceBody struct {
	Data struct {
		ID string `json:"id"`
	} `json:"data"`
}

type devicesBody struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

// RegisterDevice registers an iPhone or iPad and returns its id in the
// account. A UDID Apple already has isn't an error: its id is looked up
// instead, so enrolling a device twice is harmless.
func RegisterDevice(ctx context.Context, key Key, name, udid string) (string, error) {
	token, err := Token(key, time.Now())
	if err != nil {
		return "", err
	}

	// Apple refuses device names past its limit outright...
	if runes := []rune(name); len(runes) > 50 {
		name = string(runes[:50])
	}

	res, err := httpclient.Token(token).AcceptJSON().Timeout(20*time.Second).
		JSON(map[string]any{
			"data": map[string]any{
				"type":       "devices",
				"attributes": map[string]string{"name": name, "platform": "IOS", "udid": udid},
			},
		}).
		Post(ctx, key.BaseURL+"/v1/devices")
	if err != nil {
		return "", err
	}

	if res.Successful() {
		created, err := res.JSON[deviceBody]()
		if err != nil {
			return "", err
		}

		return created.Data.ID, nil
	}

	if res.Status == http.StatusConflict {
		if id, err := findDevice(ctx, key, token, udid); err != nil || id != "" {
			return id, err
		}
	}

	return "", fmt.Errorf("App Store Connect refused the device (%d): %s", res.Status, detail(res))
}

func findDevice(ctx context.Context, key Key, token, udid string) (string, error) {
	res, err := httpclient.Token(token).AcceptJSON().Timeout(20*time.Second).
		QueryParam("filter[udid]", udid).
		QueryParam("limit", "1").
		EnsureSuccessful().
		Get(ctx, key.BaseURL+"/v1/devices")
	if err != nil {
		return "", err
	}

	found, err := res.JSON[devicesBody]()
	if err != nil || len(found.Data) == 0 {
		return "", err
	}

	return found.Data[0].ID, nil
}

func detail(res *httpclient.Response) string {
	body, err := res.JSON[errorBody]()
	if err == nil && len(body.Errors) > 0 {
		if body.Errors[0].Detail != "" {
			return body.Errors[0].Detail
		}
		return body.Errors[0].Title
	}

	return res.Text()
}

// Token signs the JWT the API authenticates with.
func Token(key Key, now time.Time) (string, error) {
	if !key.IsConfigured() {
		return "", errors.New("App Store Connect is not configured: set APP_STORE_CONNECT_KEY_ID, _ISSUER_ID and _PRIVATE_KEY")
	}

	signer, err := parseKey(key.PrivateKey)
	if err != nil {
		return "", err
	}

	encode := base64.RawURLEncoding.EncodeToString
	header, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": key.KeyID, "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{
		"iss": key.IssuerID,
		"iat": now.Unix(),
		// Apple rejects tokens that live longer than 20 minutes...
		"exp": now.Add(15 * time.Minute).Unix(),
		"aud": "appstoreconnect-v1",
	})

	unsigned := encode(header) + "." + encode(claims)
	signature, err := webpush.SignES256(signer, []byte(unsigned))
	if err != nil {
		return "", err
	}

	return unsigned + "." + encode(signature), nil
}

// parseKey reads a .p8 key: its PEM text, with newlines possibly written as
// \n in .env, or a path to the file.
func parseKey(value string) (*ecdsa.PrivateKey, error) {
	value = strings.TrimSpace(value)
	if !strings.Contains(value, "-----BEGIN") {
		contents, err := os.ReadFile(value)
		if err != nil {
			return nil, errors.New("APP_STORE_CONNECT_PRIVATE_KEY is neither a .p8 key nor a readable path")
		}
		value = string(contents)
	}

	block, _ := pem.Decode([]byte(strings.ReplaceAll(value, `\n`, "\n")))
	if block == nil {
		return nil, errors.New("APP_STORE_CONNECT_PRIVATE_KEY is not a PEM key")
	}

	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("APP_STORE_CONNECT_PRIVATE_KEY: %w", err)
	}

	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("APP_STORE_CONNECT_PRIVATE_KEY is not an EC key")
	}

	return key, nil
}
