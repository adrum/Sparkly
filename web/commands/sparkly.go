package commands

import (
	"context"
	"flag"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/webpush"
)

// Sync scans the build disk and refreshes the catalog.
type Sync struct {
	app       string
	noPublish bool
	noNotify  bool
}

func (*Sync) Name() string        { return "sparkly:sync" }
func (*Sync) Description() string { return "Scan the build disk and refresh the build catalog" }

func (s *Sync) Flags(flags *flag.FlagSet) {
	flags.StringVar(&s.app, "app", "", "Sync a single app slug")
	flags.BoolVar(&s.noPublish, "no-publish", false, "Skip regenerating the index")
	flags.BoolVar(&s.noNotify, "no-notify", false, "Skip push notifications")
}

func (s *Sync) Run(ctx context.Context, c *console.Console) error {
	result, err := actions.SyncCatalog(ctx, actions.SyncOptions{Slug: s.app, Publish: !s.noPublish, Notify: !s.noNotify})
	if err != nil {
		return err
	}

	c.Successf("Synced %d app(s), %d new build(s).", result.Apps, result.NewBuilds)
	for slug, problem := range result.Errors {
		c.Errorf("%s: %s", slug, problem)
	}
	if len(result.Errors) > 0 {
		return console.Exit(1)
	}

	return nil
}

// PublishIndex regenerates sparkley-index.json without a full sync.
type PublishIndex struct{}

func (*PublishIndex) Name() string        { return "sparkly:publish-index" }
func (*PublishIndex) Description() string { return "Regenerate and upload the Sparkly app index" }

func (*PublishIndex) Run(ctx context.Context, c *console.Console) error {
	index, err := actions.PublishIndex(ctx)
	if err != nil {
		return err
	}

	c.Successf("Published %d index entries.", len(index.Apps))

	return nil
}

// Vapid mints the key pair web push notifications are signed with.
type Vapid struct{}

func (*Vapid) Name() string        { return "sparkly:vapid" }
func (*Vapid) Description() string { return "Generate a VAPID key pair for web push" }

func (*Vapid) Run(ctx context.Context, c *console.Console) error {
	keys, err := webpush.GenerateKeys()
	if err != nil {
		return err
	}

	c.Line("Add these to your .env file:")
	c.Line("")
	c.Line("VAPID_PUBLIC_KEY=" + keys.PublicKey)
	c.Line("VAPID_PRIVATE_KEY=" + keys.PrivateKey)
	c.Line("")
	c.Line("VAPID_SUBJECT should be a mailto: address or your site's URL.")

	return nil
}

// Admin makes an existing account an administrator: how a new install gets
// its first admin.
type Admin struct {
	revoke bool
}

func (*Admin) Name() string        { return "sparkly:admin" }
func (*Admin) Description() string { return "Make a user an administrator" }

func (a *Admin) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&a.revoke, "revoke", false, "Make the user a regular tester again")
}

func (*Admin) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The account's email address", Required: true}}
}

func (a *Admin) Run(ctx context.Context, c *console.Console) error {
	user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(c.Args[0])).First(ctx)
	if db.IsNotFound(err) {
		c.Errorf("No account uses %s. Register it first.", c.Args[0])
		return console.Exit(1)
	}
	if err != nil {
		return err
	}

	role := models.AdminUser
	if a.revoke {
		role = models.RegularUser
	}
	if err := model.Update(ctx, &user, db.Values{"user_type": role}); err != nil {
		return err
	}

	c.Successf("%s is now %s.", user.Email, map[models.UserType]string{models.AdminUser: "an administrator", models.RegularUser: "a tester"}[role])

	return nil
}
