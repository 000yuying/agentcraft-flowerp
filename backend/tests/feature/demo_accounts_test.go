package feature_test

import (
	"crypto/rand"
	"testing"

	"app/bootstrap"
	"app/models"
	"app/support/permissions"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

func TestDemoAccountsMissingPassword(t *testing.T) {
	t.Setenv("FLOWERP_DEMO_PASSWORD", "")
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{"APP_ENV": "testing", "DATABASE_URL": "postgres://user@127.0.0.1/flowerp_test"}))
	client.Command("inventory:seed-accounts").AssertFailed().AssertErrorOutputContains("請先設定環境變數 FLOWERP_DEMO_PASSWORD")
}

func TestDemoAccountsProductionRejected(t *testing.T) {
	t.Setenv("FLOWERP_DEMO_PASSWORD", rand.Text())
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://user@127.0.0.1/flowerp_test"}))
	client.Command("inventory:seed-accounts").AssertFailed().AssertErrorOutputContains("正式環境禁止")
}

func TestDemoAccountsRepeatedUpdates(t *testing.T) {
	password := rand.Text()
	t.Setenv("FLOWERP_DEMO_PASSWORD", password)
	client := tests.New(t)
	client.Command("inventory:seed-accounts").AssertSuccessful().AssertOutputMissing(password).AssertErrorOutputMissing(password)
	_, err := db.Exec(client.Context(), "update users set inventory_role='viewer',disabled_at=current_timestamp where email=?", "operator@test.com")
	if err != nil {
		t.Fatal(err)
	}
	password = rand.Text()
	t.Setenv("FLOWERP_DEMO_PASSWORD", password)
	for range 2 {
		client.Command("inventory:seed-accounts").AssertSuccessful().AssertOutputMissing(password).AssertErrorOutputMissing(password)
	}
	for _, role := range permissions.Keys() {
		email := role + "@test.com"
		client.AssertDatabaseHas("users", db.Values{"email": email, "inventory_role": role, "disabled_at": nil})
		rows, err := model.Query[models.User]().WhereEq("email", email).Get(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || !hash.Check(password, rows[0].Password) {
			t.Fatal("帳號應唯一並更新密碼")
		}
	}
}
