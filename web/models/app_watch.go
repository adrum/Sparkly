package models

import (
	"time"

	"go.laravel.com/model"
)

// AppWatch is a tester's opt-in to push notifications for an app. A nil
// FeedKind watches every feed of the app...
type AppWatch struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	AppID     int64     `json:"app_id"`
	FeedKind  *FeedKind `json:"feed_kind"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
