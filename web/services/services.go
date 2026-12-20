package services

import (
	"context"
	"path"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Login           Login
	Builds          Builds
	Push            Push
	Enrollment      Enrollment
	AppStoreConnect AppStoreConnect
}

// Login lists the OpenID Connect providers people may sign in with: the
// names in OIDC_PROVIDERS, configured by laravel-go-openid-connect from their
// {PROVIDER}_* variables. {PROVIDER}_LABEL names the button.
type Login struct {
	Providers []LoginProvider
	// Passwords says whether people may sign in with an email and password
	// at all, and with it reset or change one. Off, a provider is the only
	// way in. PASSWORD_LOGIN_ENABLED turns it off, but only while at least
	// one provider is configured, so nobody is locked out.
	Passwords bool
	// Registration says whether people may sign up with an email and
	// password; never while Passwords is off. A provider's first sign-in
	// creates the account either way.
	Registration bool
}

// LoginProvider is one sign-in button. {NAME}_LABEL is the button's whole
// text and {NAME}_LOGO an image URL or path for its icon.
type LoginProvider struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Logo  string `json:"logo"`
}

// Builds is where CI publishes builds and appcasts, and what Sparkly makes of
// them. Sparkly only reads builds; the generated index is all it writes...
type Builds struct {
	// Disk names the storage disk the bucket is configured as.
	Disk string
	// Prefix is the folder every app lives under, for a shared bucket.
	Prefix       string
	PublishIndex bool
	IndexKey     string
	IndexTitle   string
	// ManifestTTL is how long a signed install link works.
	ManifestTTL time.Duration
	// ArtifactTTL is how long a pre-signed build download works.
	ArtifactTTL  time.Duration
	SyncInterval int
}

// Push holds the VAPID key pair web push notifications are signed with.
type Push struct {
	Enabled    bool
	PublicKey  string
	PrivateKey string
	Subject    string
	TTL        time.Duration
}

func (p Push) IsConfigured() bool {
	return p.Enabled && p.PublicKey != "" && p.PrivateKey != ""
}

// Enrollment configures the profile that collects an iOS device's UDID.
// Without a certificate the profile is unsigned, which iOS labels "Not Signed".
type Enrollment struct {
	Organization string
	Identifier   string
	TTL          time.Duration
	Certificate  string
	Key          string
	Chain        string
}

// AppStoreConnect is the team API key enrolled devices are registered with.
type AppStoreConnect struct {
	KeyID           string
	IssuerID        string
	PrivateKey      string
	RegisterDevices bool
	BaseURL         string
}

func (a AppStoreConnect) IsConfigured() bool {
	return a.KeyID != "" && a.IssuerID != "" && a.PrivateKey != ""
}

func New(env *config.Env, app *laravel.App) Services {
	appName := env.String("APP_NAME", "Sparkly")

	prefix := trimSlashes(env.String("SPARKLY_PREFIX", ""))

	return Services{
		Login: loginProviders(env),
		Builds: Builds{
			Disk:         env.String("SPARKLY_DISK", "s3"),
			Prefix:       prefix,
			PublishIndex: env.Bool("SPARKLY_PUBLISH_INDEX", true),
			// The index sits beside the apps it lists, as the static site has it.
			IndexKey:     env.String("SPARKLY_INDEX_KEY", path.Join(prefix, "sparkley-index.json")),
			IndexTitle:   env.String("SPARKLY_INDEX_TITLE", "Sparkly Builds"),
			ManifestTTL:  time.Duration(env.Int("SPARKLY_MANIFEST_TTL", 15)) * time.Minute,
			ArtifactTTL:  time.Duration(env.Int("SPARKLY_ARTIFACT_TTL", 15)) * time.Minute,
			SyncInterval: env.Int("SPARKLY_SYNC_INTERVAL", 5),
		},
		Push: Push{
			Enabled:    env.Bool("SPARKLY_PUSH_ENABLED", true),
			PublicKey:  env.String("VAPID_PUBLIC_KEY", ""),
			PrivateKey: env.String("VAPID_PRIVATE_KEY", ""),
			Subject:    env.String("VAPID_SUBJECT", env.String("APP_URL", "")),
			TTL:        time.Duration(env.Int("VAPID_TTL", 2419200)) * time.Second,
		},
		Enrollment: Enrollment{
			Organization: env.String("SPARKLY_ENROLLMENT_ORGANIZATION", appName),
			Identifier:   env.String("SPARKLY_ENROLLMENT_IDENTIFIER", "dev.sparkly.enroll"),
			TTL:          time.Duration(env.Int("SPARKLY_ENROLLMENT_TTL", 60)) * time.Minute,
			Certificate:  env.String("SPARKLY_ENROLLMENT_CERTIFICATE", ""),
			Key:          env.String("SPARKLY_ENROLLMENT_KEY", ""),
			Chain:        env.String("SPARKLY_ENROLLMENT_CHAIN", ""),
		},
		AppStoreConnect: AppStoreConnect{
			KeyID:           env.String("APP_STORE_CONNECT_KEY_ID", ""),
			IssuerID:        env.String("APP_STORE_CONNECT_ISSUER_ID", ""),
			PrivateKey:      env.String("APP_STORE_CONNECT_PRIVATE_KEY", ""),
			RegisterDevices: env.Bool("APP_STORE_CONNECT_REGISTER_DEVICES", true),
			BaseURL:         env.String("APP_STORE_CONNECT_BASE_URL", "https://api.appstoreconnect.apple.com"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func trimSlashes(value string) string {
	return strings.Trim(value, "/")
}

func loginProviders(env *config.Env) Login {
	var login Login
	for _, name := range strings.Split(env.String("OIDC_PROVIDERS", ""), ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		prefix := strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
		label := env.String(prefix+"_LABEL", "Continue with "+strings.ToUpper(name[:1])+name[1:])
		login.Providers = append(login.Providers, LoginProvider{
			Name:  name,
			Label: label,
			Logo:  env.String(prefix+"_LOGO", ""),
		})
	}

	login.Passwords = env.Bool("PASSWORD_LOGIN_ENABLED", true) || len(login.Providers) == 0
	login.Registration = login.Passwords && env.Bool("REGISTRATION_ENABLED", true)

	return login
}
