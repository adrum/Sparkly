package models

import (
	"context"
	"go.laravel.com/model"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

type User struct {
	model.Model

	ID                     int64                      `json:"id"`
	Name                   string                     `json:"name"`
	Email                  string                     `json:"email"`
	Avatar                 *string                    `json:"avatar,omitempty"`
	EmailVerifiedAt        *time.Time                 `json:"email_verified_at"`
	Password               string                     `json:"-"`
	RememberToken          *string                    `json:"-"`
	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-"`
	TwoFactorConfirmedAt   *time.Time                 `json:"-"`
	UserType               UserType                   `json:"user_type" db:",default"`
	OIDCProvider           *string                    `json:"-" db:"oidc_provider"`
	OIDCSubject            *string                    `json:"-" db:"oidc_subject"`
	CreatedAt              time.Time                  `json:"created_at"`
	UpdatedAt              time.Time                  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

type UserType string

const (
	RegularUser UserType = "user"
	AdminUser   UserType = "admin"
)

func (u User) IsAdmin() bool {
	return u.UserType == AdminUser
}

func (u User) HasEnabledTwoFactor() bool {
	return u.TwoFactorSecret != nil && u.TwoFactorConfirmedAt != nil
}

// PasswordRules is the passwordrules attribute hint that password managers
// read when they generate a new password...
const PasswordRules = "minlength: 8;"
