package factories

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// TwoFactorSecret is the secret of users made with the WithTwoFactor state.
const TwoFactorSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

func WithTwoFactor(user *models.User) {
	secret := crypt.NewEncrypted(TwoFactorSecret)
	codes := crypt.NewEncrypted([]string{"recovery-code-1", "recovery-code-2"})
	now := time.Now()

	user.TwoFactorSecret = &secret
	user.TwoFactorRecoveryCodes = &codes
	user.TwoFactorConfirmedAt = &now
}
