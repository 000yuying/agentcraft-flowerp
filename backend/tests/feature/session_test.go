package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/tests"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"testing"
	"time"
)

func TestSessionMultipleTokensLogoutAndExpiry(t *testing.T) {
	client := tests.New(t)
	password := rand.Text()
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) { u.Password = hashed })
	input := map[string]any{"email": user.Email, "password": password}
	var first string
	client.PostJSON("/api/session", input).AssertOK().AssertHeader("Cache-Control", "no-store").AssertJSONMissingPath("user.password").AssertJSONPathWhere("token", func(token string) bool { first = token; return len(token) == 64 })
	client.WithToken(first).GetJSON("/api/products").AssertOK()
	client.Travel(30 * time.Minute)
	var second string
	client.PostJSON("/api/session", input).AssertOK().AssertJSONPathWhere("token", func(token string) bool { second = token; return len(token) == 64 && token != first })
	client.WithToken(first).GetJSON("/api/products").AssertOK()
	client.WithToken(second).DeleteJSON("/api/session").AssertOK()
	client.WithToken(second).GetJSON("/api/products").AssertStatus(401)
	client.WithToken(first).GetJSON("/api/products").AssertOK()
	client.Travel(30 * time.Minute)
	client.WithToken(first).GetJSON("/api/products").AssertStatus(401)
	var third string
	client.PostJSON("/api/session", input).AssertOK().AssertJSONPathWhere("token", func(token string) bool { third = token; return len(token) == 64 })
	sum := sha256.Sum256([]byte(third))
	client.AssertDatabaseHas("api_tokens", db.Values{"token_hash": hex.EncodeToString(sum[:]), "user_id": user.ID})
	client.AssertDatabaseMissing("api_tokens", db.Values{"token_hash": third})
	client.Travel(59 * time.Minute)
	client.WithToken(third).GetJSON("/api/products").AssertOK()
	client.Travel(time.Minute)
	client.WithToken(third).GetJSON("/api/products").AssertStatus(401)
}
func TestSessionRejectsBadCredentialsAndLimitsAttempts(t *testing.T) {
	client := tests.New(t)
	input := map[string]any{"email": "absent@example.invalid", "password": rand.Text()}
	for range 5 {
		client.PostJSON("/api/session", input).AssertStatus(401)
	}
	client.PostJSON("/api/session", input).AssertStatus(429)
}
