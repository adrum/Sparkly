package factories

import (
	"fmt"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var App = factory.New(func(fake *factory.Faker) models.App {
	slug := fake.Unique().Slug()

	return models.App{
		Slug:     slug,
		Name:     fake.Words(2),
		BundleID: new("com.example." + slug),
	}
})

func Hidden(_ *factory.Faker, app *models.App) {
	app.IsHidden = true
}

var Feed = factory.New(func(fake *factory.Faker) models.AppFeed {
	return feedOf(models.IOSDevice)
}).For(App, "app")

// FeedOf makes the feed for one appcast file.
func FeedOf(kind models.FeedKind) func(*factory.Faker, *models.AppFeed) {
	return func(_ *factory.Faker, feed *models.AppFeed) {
		*feed = feedOf(kind)
	}
}

func feedOf(kind models.FeedKind) models.AppFeed {
	return models.AppFeed{Kind: kind, Platform: kind.Platform(), Variant: kind.Variant()}
}

var Build = factory.New(func(fake *factory.Faker) models.Build {
	number := fake.Number(1, 9000)
	version := fmt.Sprint(number)

	return models.Build{
		Fingerprint:     fake.Unique().Alphanumeric(64),
		Version:         version,
		VersionSort:     new(int64(number)),
		ShortVersion:    new("1.0.0"),
		PublishedAt:     new(fake.Past(72 * time.Hour)),
		EnclosureURL:    "app/MyApp-1.0.0-" + version + ".ipa",
		EnclosureLength: new(int64(45_000_000)),
		ArtifactType:    models.IPA,
	}
}).For(Feed, "feed")

var Device = factory.New(func(fake *factory.Faker) models.Device {
	return models.Device{
		Name:        fake.FirstName() + "'s iPhone",
		Platform:    models.IOS,
		UDID:        new(fake.Alphanumeric(40)),
		DeviceModel: new("iPhone 15 Pro"),
		OSVersion:   new("18.2"),
		Token:       fake.Unique().Alphanumeric(64),
		LastSeenAt:  new(fake.Now()),
	}
}).For(User, "user")

func Admin(_ *factory.Faker, user *models.User) {
	user.UserType = models.AdminUser
}
