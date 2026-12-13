package actions

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/models"
	"app/services"
	"app/webpush"
)

// PushMessage is what the service worker shows as a notification.
type PushMessage struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	URL   string `json:"url"`
	Icon  string `json:"icon"`
	Badge string `json:"badge"`
}

// NotifyWatchers tells everyone watching an app about its newest new build,
// once per app however many builds landed together.
func NotifyWatchers(ctx context.Context, builds []models.Build) error {
	if !services.From(ctx).Push.IsConfigured() || len(builds) == 0 {
		return nil
	}

	for appID, appBuilds := range groupByApp(builds) {
		if err := notifyApp(ctx, appID, appBuilds); err != nil {
			return err
		}
	}

	return nil
}

func notifyApp(ctx context.Context, appID int64, builds []models.Build) error {
	newest := builds[0]
	for _, build := range builds[1:] {
		if publishedAfter(build, newest) {
			newest = build
		}
	}

	if err := model.Load(ctx, &newest, "app", "feed"); err != nil {
		return err
	}

	kinds, err := model.Query[models.AppFeed]().
		WhereIn("id", feedIDs(builds)).
		Pluck[string](ctx, "kind")
	if err != nil {
		return err
	}

	watchers := model.Query[models.AppWatch]().
		WhereEq("app_id", appID).
		WhereGroup(func(q *model.Builder[models.AppWatch]) *model.Builder[models.AppWatch] {
			return q.WhereNull("feed_kind").
				OrWhereGroup(func(q *model.Builder[models.AppWatch]) *model.Builder[models.AppWatch] {
					return q.WhereIn("feed_kind", kinds)
				})
		}).
		Select("user_id")

	subscriptions, err := model.Query[models.PushSubscription]().WhereIn("user_id", watchers).Get(ctx)
	if err != nil || len(subscriptions) == 0 {
		return err
	}

	link, err := urls.Route(ctx, "catalog.show", "app", newest.App.Slug)
	if err != nil {
		return err
	}

	message := PushMessage{
		Title: newest.App.Name,
		Body:  fmt.Sprintf("%s is available for %s.", newest.DisplayVersion(), newest.Feed.Kind.Label()),
		Tag:   "build-" + newest.App.Slug,
		URL:   link,
		Icon:  "/icons/icon-192.png",
		Badge: "/icons/badge-72.png",
	}

	for _, subscription := range subscriptions {
		if _, err := queue.Dispatch(ctx, SendPush{SubscriptionID: subscription.ID, Message: message}); err != nil {
			return err
		}
	}

	return nil
}

// SendPush delivers one notification to one browser.
type SendPush struct {
	SubscriptionID int64
	Message        PushMessage
}

func (j SendPush) Handle(ctx context.Context) error {
	subscription, err := model.Find[models.PushSubscription](ctx, j.SubscriptionID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return DeliverPush(ctx, subscription, j.Message)
}

// DeliverPush sends a message and keeps the subscription list honest: a push
// service answering 404 or 410 means the browser unsubscribed for good, while
// anything else may be passing, so the subscription stays.
func DeliverPush(ctx context.Context, subscription models.PushSubscription, message PushMessage) error {
	push := services.From(ctx).Push
	if !push.IsConfigured() {
		return nil
	}

	keys := webpush.Keys{PublicKey: push.PublicKey, PrivateKey: push.PrivateKey, Subject: push.Subject}
	sub := webpush.Subscription{Endpoint: subscription.Endpoint, P256DH: subscription.PublicKey, Auth: subscription.AuthToken}

	status, err := webpush.Send(ctx, keys, sub, message, push.TTL)
	if err != nil {
		return fmt.Errorf("sending a push notification: %w", err)
	}

	switch {
	case status == http.StatusNotFound || status == http.StatusGone:
		return model.Delete(ctx, &subscription)
	case status >= 300:
		slog.WarnContext(ctx, "Web push delivery failed.", "subscription", subscription.ID, "status", status)
		return nil
	}

	return model.Update(ctx, &subscription, db.Values{"last_used_at": date.Now(ctx)})
}

func groupByApp(builds []models.Build) map[int64][]models.Build {
	grouped := map[int64][]models.Build{}
	for _, build := range builds {
		grouped[build.AppID] = append(grouped[build.AppID], build)
	}

	return grouped
}

func feedIDs(builds []models.Build) []int64 {
	ids := make([]int64, 0, len(builds))
	for _, build := range builds {
		ids = append(ids, build.AppFeedID)
	}

	return ids
}

func publishedAfter(a, b models.Build) bool {
	if a.PublishedAt == nil {
		return false
	}

	return b.PublishedAt == nil || a.PublishedAt.After(*b.PublishedAt)
}
