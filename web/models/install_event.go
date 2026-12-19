package models

import (
	"time"

	"go.laravel.com/model"
)

// InstallEvent audits every install a tester starts. Build and app are loose
// references, so the history survives a build leaving its appcast...
type InstallEvent struct {
	model.Model

	ID           int64         `json:"id"`
	BuildID      *int64        `json:"build_id"`
	AppID        *int64        `json:"app_id"`
	UserID       *int64        `json:"user_id"`
	DeviceID     *int64        `json:"device_id"`
	AppSlug      *string       `json:"app_slug"`
	BuildVersion *string       `json:"build_version"`
	Status       InstallStatus `json:"status"`
	Source       string        `json:"source" db:",default"`
	IPAddress    *string       `json:"ip_address" db:"ip_address"`
	UserAgent    *string       `json:"user_agent"`
	Error        *string       `json:"error"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`

	App    *App    `json:"app,omitzero" model:"belongs_to"`
	User   *User   `json:"user,omitzero" model:"belongs_to"`
	Device *Device `json:"device,omitzero" model:"belongs_to"`
}

type InstallStatus string

const (
	InstallRequested  InstallStatus = "requested"
	InstallDownloaded InstallStatus = "downloaded"
	InstallRejected   InstallStatus = "rejected"
	InstallFailed     InstallStatus = "failed"
)
