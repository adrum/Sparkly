package models

import (
	"crypto/sha256"
	"encoding/hex"
	"go.laravel.com/model"
	"time"
)

// PushSubscription is a browser push subscription from the PWA's service worker.
type PushSubscription struct {
	model.Model

	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	DeviceID        *int64     `json:"device_id"`
	Endpoint        string     `json:"-"`
	EndpointHash    string     `json:"-"`
	PublicKey       string     `json:"-"`
	AuthToken       string     `json:"-"`
	ContentEncoding string     `json:"content_encoding" db:",default"`
	LastUsedAt      *time.Time `json:"last_used_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// HashEndpoint keys a subscription: endpoints run too long to index directly.
func HashEndpoint(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))

	return hex.EncodeToString(sum[:])
}
