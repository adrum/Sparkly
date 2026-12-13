package webpush_test

import (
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
	"math/big"
	"strings"
	"testing"
	"time"

	"app/webpush"
)

var b64 = base64.RawURLEncoding

type browser struct {
	key  *ecdh.PrivateKey
	auth []byte
}

func newBrowser(t *testing.T) browser {
	t.Helper()

	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)

	return browser{key: key, auth: auth}
}

func (b browser) subscription() (string, string) {
	return b64.EncodeToString(b.key.PublicKey().Bytes()), b64.EncodeToString(b.auth)
}

// decrypt reads an aes128gcm body the way a browser does (RFC 8291).
func (b browser) decrypt(t *testing.T, body []byte) []byte {
	t.Helper()

	salt := body[:16]
	idLength := int(body[20])
	serverPoint := body[21 : 21+idLength]
	ciphertext := body[21+idLength:]

	serverKey, err := ecdh.P256().NewPublicKey(serverPoint)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := b.key.ECDH(serverKey)
	if err != nil {
		t.Fatal(err)
	}

	info := append(append([]byte("WebPush: info\x00"), b.key.PublicKey().Bytes()...), serverPoint...)
	ikm, _ := hkdf.Key(sha256.New, shared, b.auth, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)

	block, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(block)
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		t.Fatalf("the browser could not decrypt the payload: %v", err)
	}

	return plaintext
}

func TestEncryptsAPayloadABrowserCanDecrypt(t *testing.T) {
	browser := newBrowser(t)
	p256dh, auth := browser.subscription()

	body, err := webpush.Encrypt([]byte(`{"title":"MyApp"}`), p256dh, auth)
	if err != nil {
		t.Fatal(err)
	}

	plaintext := browser.decrypt(t, body)
	if got := string(plaintext); got != "{\"title\":\"MyApp\"}\x02" {
		t.Errorf("got %q", got)
	}
}

func TestProducesTheAes128gcmWireFormat(t *testing.T) {
	p256dh, auth := newBrowser(t).subscription()

	body, err := webpush.Encrypt([]byte("hello"), p256dh, auth)
	if err != nil {
		t.Fatal(err)
	}

	if size := binary.BigEndian.Uint32(body[16:20]); size != 4096 {
		t.Errorf("record size: got %d", size)
	}
	if body[20] != 65 || body[21] != 0x04 {
		t.Errorf("key id: got length %d, first byte %x; want an uncompressed P-256 point", body[20], body[21])
	}
	// salt + record size + key id + point, then plaintext, delimiter and tag.
	if want := 16 + 4 + 1 + 65 + len("hello") + 1 + 16; len(body) != want {
		t.Errorf("length: got %d, want %d", len(body), want)
	}
}

func TestSignsAVerifiableES256Token(t *testing.T) {
	keys, err := webpush.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	keys.Subject = "mailto:builds@example.com"
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	token, err := webpush.Token(keys, "https://fcm.googleapis.com", now)
	if err != nil {
		t.Fatal(err)
	}

	parts := strings.Split(token, ".")
	var claims map[string]any
	claimJSON, _ := b64.DecodeString(parts[1])
	json.Unmarshal(claimJSON, &claims)

	if claims["aud"] != "https://fcm.googleapis.com" || claims["sub"] != "mailto:builds@example.com" {
		t.Errorf("claims: %v", claims)
	}
	if exp := int64(claims["exp"].(float64)); exp != now.Add(12*time.Hour).Unix() {
		t.Errorf("exp: got %d", exp)
	}

	point, _ := b64.DecodeString(keys.PublicKey)
	public := &ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(point[1:33]), Y: new(big.Int).SetBytes(point[33:])}
	signature, _ := b64.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))

	if len(signature) != 64 || !ecdsa.Verify(public, digest[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		t.Error("the signature does not verify against the public key")
	}
}

func TestRefusesToSignWithoutKeys(t *testing.T) {
	if _, err := webpush.Token(webpush.Keys{}, "https://example.com", time.Now()); err == nil {
		t.Error("expected an error without VAPID keys")
	}
}

func TestDerivesTheAudienceFromAnEndpoint(t *testing.T) {
	audience, err := webpush.Audience("https://updates.push.services.mozilla.com/wpush/v2/abc?x=1")
	if err != nil || audience != "https://updates.push.services.mozilla.com" {
		t.Errorf("got %q, %v", audience, err)
	}

	if _, err := webpush.Audience("not a url"); err == nil {
		t.Error("expected an error for a malformed endpoint")
	}
}
