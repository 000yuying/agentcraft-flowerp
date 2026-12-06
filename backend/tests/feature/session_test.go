package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/hash"
	"testing"
	"time"
)

func TestSessionLoginRotationLogoutAndExpiry(t *testing.T) {
	client := tests.New(t)
	password := "fixture-only-password"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) { u.Password = hashed })
	input := map[string]any{"email": user.Email, "password": password}
	var first string
	client.PostJSON("/api/session", input).AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONMissingPath("user.password").AssertJSONPathWhere("token", func(token string) bool { first = token; return len(token) == 64 })
	client.WithToken(first).GetJSON("/api/products").AssertOK()
	var second string
	client.PostJSON("/api/session", input).AssertOK().AssertJSONPathWhere("token", func(token string) bool { second = token; return len(token) == 64 && token != first })
	client.WithToken(first).GetJSON("/api/products").AssertStatus(401)
	client.WithToken(second).DeleteJSON("/api/session").AssertOK()
	client.WithToken(second).GetJSON("/api/products").AssertStatus(401)
	var third string
	client.PostJSON("/api/session", input).AssertOK().AssertJSONPathWhere("token", func(token string) bool { third = token; return len(token) == 64 })
	client.Travel(61 * time.Minute)
	client.WithToken(third).GetJSON("/api/products").AssertStatus(401)
}
func TestSessionRejectsBadCredentialsAndLimitsAttempts(t *testing.T) {
	client := tests.New(t)
	input := map[string]any{"email": "absent@example.invalid", "password": "fixture-only-password"}
	for range 5 {
		client.PostJSON("/api/session", input).AssertStatus(401)
	}
	client.PostJSON("/api/session", input).AssertStatus(429)
}
