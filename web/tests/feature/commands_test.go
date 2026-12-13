package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAdminCommandPromotesAndRevokes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "ana@example.com" })

	client.Command("sparkly:admin ANA@example.com").AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "user_type": models.AdminUser})

	client.Command("sparkly:admin --revoke ana@example.com").AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "user_type": models.RegularUser})

	client.Command("sparkly:admin nobody@example.com").AssertFailed()
}
