// Package webpush sends Web Push messages: payloads encrypted with aes128gcm
// (RFC 8291) and requests signed with a VAPID token (RFC 8292).
package webpush

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"go.laravel.com/httpclient"
)

// recordSize is one record, plenty for the small JSON payloads we send.
const recordSize = 4096

var encoding = base64.RawURLEncoding

// Keys is the VAPID key pair, base64url encoded: the public key as an
// uncompressed P-256 point, the private key as its 32-byte scalar.
type Keys struct {
	PublicKey  string
	PrivateKey string
	// Subject is a mailto: address or the site's URL, for push services to
	// reach whoever runs the server.
	Subject string
}

type Subscription struct {
	Endpoint string
	// P256DH and Auth are the browser's ECDH public key and auth secret.
	P256DH string
	Auth   string
}

// GenerateKeys makes a VAPID key pair for the .env file.
func GenerateKeys() (Keys, error) {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return Keys{}, err
	}

	return Keys{
		PublicKey:  encoding.EncodeToString(key.PublicKey().Bytes()),
		PrivateKey: encoding.EncodeToString(key.Bytes()),
	}, nil
}

// Send encrypts the payload for the subscription and posts it to the push
// service, returning the service's status: 404 and 410 mean the subscription
// is gone for good.
func Send(ctx context.Context, keys Keys, sub Subscription, payload any, ttl time.Duration) (int, error) {
	plaintext, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}

	body, err := Encrypt(plaintext, sub.P256DH, sub.Auth)
	if err != nil {
		return 0, err
	}

	audience, err := Audience(sub.Endpoint)
	if err != nil {
		return 0, err
	}

	token, err := Token(keys, audience, time.Now())
	if err != nil {
		return 0, err
	}

	res, err := httpclient.Headers(map[string]string{
		"Authorization":    fmt.Sprintf("vapid t=%s, k=%s", token, keys.PublicKey),
		"Content-Encoding": "aes128gcm",
		"TTL":              strconv.Itoa(int(ttl.Seconds())),
		"Urgency":          "normal",
	}).
		Timeout(10*time.Second).
		Body(body, "application/octet-stream").
		Post(ctx, sub.Endpoint)
	if err != nil {
		return 0, err
	}

	return res.Status, nil
}

// Encrypt produces an aes128gcm body only the subscribed browser can read.
func Encrypt(payload []byte, p256dh, authSecret string) ([]byte, error) {
	browserPoint, err := encoding.DecodeString(p256dh)
	if err != nil {
		return nil, fmt.Errorf("webpush: p256dh: %w", err)
	}
	auth, err := encoding.DecodeString(authSecret)
	if err != nil {
		return nil, fmt.Errorf("webpush: auth: %w", err)
	}

	browserKey, err := ecdh.P256().NewPublicKey(browserPoint)
	if err != nil {
		return nil, fmt.Errorf("webpush: p256dh is not a P-256 point: %w", err)
	}

	serverKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	serverPoint := serverKey.PublicKey().Bytes()

	shared, err := serverKey.ECDH(browserKey)
	if err != nil {
		return nil, err
	}

	// The auth secret salts the first extraction, binding the key to this
	// one subscription...
	info := append(append([]byte("WebPush: info\x00"), browserPoint...), serverPoint...)
	ikm, err := hkdf.Key(sha256.New, shared, auth, string(info), 32)
	if err != nil {
		return nil, err
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// 0x02 marks the last record, so no padding follows it...
	ciphertext := gcm.Seal(nil, nonce, append(payload, 0x02), nil)

	header := make([]byte, 0, 16+4+1+len(serverPoint))
	header = append(header, salt...)
	header = binary.BigEndian.AppendUint32(header, recordSize)
	header = append(header, byte(len(serverPoint)))
	header = append(header, serverPoint...)

	return append(header, ciphertext...), nil
}

// Token signs the ES256 JWT that identifies this server to a push service.
func Token(keys Keys, audience string, now time.Time) (string, error) {
	if keys.PublicKey == "" || keys.PrivateKey == "" {
		return "", errors.New("webpush: VAPID keys are not configured; run `laravel sparkly:vapid`")
	}

	signer, err := signingKey(keys)
	if err != nil {
		return "", err
	}

	header := encoding.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`))
	claims, err := json.Marshal(map[string]any{
		"aud": audience,
		// Push services refuse anything more than 24 hours out...
		"exp": now.Add(12 * time.Hour).Unix(),
		"sub": keys.Subject,
	})
	if err != nil {
		return "", err
	}

	unsigned := header + "." + encoding.EncodeToString(claims)
	signature, err := SignES256(signer, []byte(unsigned))
	if err != nil {
		return "", err
	}

	return unsigned + "." + encoding.EncodeToString(signature), nil
}

// SignES256 signs data the way JWS wants: r and s as fixed 32-byte halves,
// not the DER sequence ECDSA produces by default.
func SignES256(key *ecdsa.PrivateKey, data []byte) ([]byte, error) {
	digest := sha256.Sum256(data)

	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return nil, err
	}

	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])

	return signature, nil
}

// Audience is the push endpoint's origin, which the token's aud claim names.
func Audience(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("webpush: %q is not a push endpoint", endpoint)
	}

	return u.Scheme + "://" + u.Host, nil
}

func signingKey(keys Keys) (*ecdsa.PrivateKey, error) {
	scalar, err := encoding.DecodeString(keys.PrivateKey)
	if err != nil {
		return nil, errors.New("webpush: VAPID_PRIVATE_KEY is not base64url")
	}

	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), scalar)
	if err != nil {
		return nil, fmt.Errorf("webpush: VAPID_PRIVATE_KEY: %w", err)
	}

	return key, nil
}
