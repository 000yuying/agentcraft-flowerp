package feature_test

import (
	"app/database/factories"
	"app/tests"
	"crypto/sha256"
	"encoding/hex"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"strings"
	"testing"
	"time"
)

func TestInventoryAPIRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/products").AssertStatus(401)
	client.PostJSON("/api/receipts", map[string]any{"product_id": 1, "quantity": 5}).AssertStatus(401)
}
func TestInventoryAPIBearerTokenAndReplay(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := strings.Repeat("test-fixture-only-", 4)
	sum := sha256.Sum256([]byte(token))
	if _, err := db.Exec(client.Context(), "insert into api_tokens(token_hash,expires_at,user_id) values (?,?,?)", hex.EncodeToString(sum[:]), date.Now(client.Context()).Add(time.Hour), user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "update users set inventory_role='operator' where id=?", user.ID); err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](client.Context(), "insert into products(sku,name,stock) values ('api-sku','合成 API 商品',10) returning id")
	if err != nil {
		t.Fatal(err)
	}
	browser := client.WithToken(token).WithHeader("Idempotency-Key", "api-receipt-key-001")
	browser.GetJSON("/api/products").AssertOK()
	body := map[string]any{"product_id": product.ID, "quantity": 5}
	browser.PostJSON("/api/receipts", body).AssertOK().AssertJSONPath("data.stock_after", "15")
	browser.PostJSON("/api/receipts", body).AssertOK()
	browser.PostJSON("/api/receipts", map[string]any{"product_id": product.ID, "quantity": 6}).AssertStatus(409)
	browser.PostJSON("/api/receipts", map[string]any{"product_id": product.ID, "quantity": 1.5}).AssertStatus(422)
	browser.PostJSON("/api/receipts", map[string]any{"product_id": 0, "quantity": 5}).AssertStatus(422)
	client.AssertDatabaseHas("products", db.Values{"id": product.ID, "stock": 15})
	client.AssertDatabaseCount("stock_receipts", 1)
}
func TestInventoryAPIViewersCannotReceive(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	client.ActingAs(&viewer).WithHeader("Idempotency-Key", "api-viewer-key-001").PostJSON("/api/receipts", map[string]any{"product_id": 1, "quantity": 5}).AssertStatus(403)
	client.AssertDatabaseCount("stock_receipts", 0)
}
