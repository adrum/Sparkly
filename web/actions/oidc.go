package actions

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// ErrNoAccountEmail means the provider vouched for no email address, so
// there's nothing to create an account for.
var ErrNoAccountEmail = errors.New("the identity provider did not share a verified email address")

// UserForLogin finds the account an OpenID Connect login belongs to: first by
// the provider's subject, then, once only, by a verified email address, which
// links the existing account. Otherwise it creates one. Accounts are keyed by
// (provider, sub) from then on, never by email, which a provider may change.
// Each sign-in brings the profile picture up to date.
func UserForLogin(ctx context.Context, provider string, profile *social.Profile) (models.User, error) {
	user, err := model.Query[models.User]().
		WhereEq("oidc_provider", provider).
		WhereEq("oidc_subject", profile.ID).
		First(ctx)
	if err == nil {
		return user, refreshAvatar(ctx, &user, profile)
	}
	if !db.IsNotFound(err) {
		return user, err
	}

	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return models.User{}, ErrNoAccountEmail
	}

	user, err = model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		if err := model.Update(ctx, &user, db.Values{"oidc_provider": provider, "oidc_subject": profile.ID}); err != nil {
			return user, err
		}

		return user, refreshAvatar(ctx, &user, profile)
	}
	if !db.IsNotFound(err) {
		return user, err
	}

	// The account signs in through its provider; this password is never told
	// to anyone, so the password form can't be used until it's reset...
	password, err := hash.Make(ctx, rand.Text())
	if err != nil {
		return user, err
	}

	now := date.Now(ctx)
	user = models.User{
		Name:            nameFor(profile, email),
		Email:           email,
		EmailVerifiedAt: &now,
		Password:        password,
		Avatar:          avatarFor(profile),
		OIDCProvider:    &provider,
		OIDCSubject:     &profile.ID,
	}

	return user, model.Create(ctx, &user)
}

func refreshAvatar(ctx context.Context, user *models.User, profile *social.Profile) error {
	avatar := avatarFor(profile)
	if avatar == nil || (user.Avatar != nil && *user.Avatar == *avatar) {
		return nil
	}

	return model.Update(ctx, user, db.Values{"avatar": *avatar})
}

// avatarFor is the provider's picture, if it gave one over https: anything
// else would be mixed content, or not an image URL at all.
func avatarFor(profile *social.Profile) *string {
	avatar := strings.TrimSpace(profile.Avatar)
	if !strings.HasPrefix(avatar, "https://") {
		return nil
	}

	return &avatar
}

func nameFor(profile *social.Profile, email string) string {
	for _, candidate := range []string{profile.Name, profile.Nickname} {
		if candidate = strings.TrimSpace(candidate); candidate != "" {
			return candidate
		}
	}

	return strings.SplitN(email, "@", 2)[0]
}
