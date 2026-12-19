package models

import (
	"context"
	"go.laravel.com/model"
	"time"

	"go.laravel.com/auth"
)

// Device is a tester's physical device.
type Device struct {
	model.Model

	ID                     int64      `json:"id"`
	UserID                 int64      `json:"user_id"`
	Name                   string     `json:"name"`
	Platform               Platform   `json:"platform"`
	UDID                   *string    `json:"udid" db:"udid"`
	DeviceModel            *string    `json:"model" db:"model"`
	OSVersion              *string    `json:"os_version" db:"os_version"`
	EnrolledAt             *time.Time `json:"enrolled_at"`
	AppleDeviceID          *string    `json:"apple_device_id"`
	AppleRegisteredAt      *time.Time `json:"apple_registered_at"`
	AppleRegistrationError *string    `json:"apple_registration_error"`
	Token                  string     `json:"-"`
	LastSeenAt             *time.Time `json:"last_seen_at"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	User              *User              `json:"user,omitzero" model:"belongs_to"`
	PushSubscriptions []PushSubscription `json:"push_subscriptions,omitzero" model:"has_many"`
}

func ManageDevice(device *Device) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == device.UserID)
	}
}
