package feature_test

import (
	"app/actions"
	"app/database/factories"
	"app/tests"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func scrapFixture(t *testing.T, role string, stock int64) (*laraveltest.Client, int64, int64) {
	t.Helper()
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update users set inventory_role=? where id=?", role, user.ID); err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values ('scrap-sku','合成報廢商品',?) returning id", stock)
	if err != nil {
		t.Fatal(err)
	}
	return client, user.ID, product.ID
}

func scrapBrowser(t *testing.T, client *laraveltest.Client, userID int64, key string) *laraveltest.Client {
	t.Helper()
	token := strings.Repeat("scrap-fixture-only-", 3)
	sum := sha256.Sum256([]byte(token))
	if _, err := db.Exec(client.Context(), "insert into api_tokens(token_hash,expires_at,user_id) values (?,?,?) on conflict do nothing", hex.EncodeToString(sum[:]), date.Now(client.Context()).Add(time.Hour), userID); err != nil {
		t.Fatal(err)
	}
	return client.WithToken(token).WithHeader("Idempotency-Key", key)
}

func TestScrapDeductsStockAndReplaysIdempotently(t *testing.T) {
	client, actor, product := scrapFixture(t, "operator", 10)
	ctx := client.Context()
	in := actions.ScrapInput{ProductID: product, Quantity: 4, Reason: "dropped", Note: " 上架時摔破 "}
	first, err := actions.RegisterScrap(ctx, actor, "scrap-key-001", in)
	if err != nil || first.StockAfter != 6 || first.Note != "上架時摔破" || len(first.Number) != 9 || !strings.HasPrefix(first.Number, "SC-") {
		t.Fatalf("登記結果不正確：%+v %v", first, err)
	}
	second, err := actions.RegisterScrap(ctx, actor, "scrap-key-001", in)
	if err != nil || first != second {
		t.Fatalf("重送應回傳原單：%+v %+v %v", first, second, err)
	}
	in.Quantity = 5
	if _, err = actions.RegisterScrap(ctx, actor, "scrap-key-001", in); !errors.Is(err, actions.ErrScrapConflict) {
		t.Fatalf("同鍵不同內容應衝突：%v", err)
	}
	client.AssertDatabaseHas("products", db.Values{"id": product, "stock": 6})
	client.AssertDatabaseCount("stock_scraps", 1)
}

func TestScrapRejectsInvalidInputViewerAndInsufficientStock(t *testing.T) {
	client, actor, product := scrapFixture(t, "operator", 3)
	ctx := client.Context()
	bad := []actions.ScrapInput{
		{ProductID: product, Quantity: 0, Reason: "dropped"},
		{ProductID: product, Quantity: 1, Reason: "unknown"},
		{ProductID: product, Quantity: 1, Reason: "dropped", Note: strings.Repeat("字", 501)},
		{ProductID: 0, Quantity: 1, Reason: "dropped"},
	}
	for _, in := range bad {
		if _, err := actions.RegisterScrap(ctx, actor, "scrap-key-002", in); !errors.Is(err, actions.ErrScrapInput) {
			t.Fatalf("%+v 應為輸入錯誤：%v", in, err)
		}
	}
	if _, err := actions.RegisterScrap(ctx, actor, "short", actions.ScrapInput{ProductID: product, Quantity: 1, Reason: "dropped"}); !errors.Is(err, actions.ErrScrapKey) {
		t.Fatal(err)
	}
	if _, err := actions.RegisterScrap(ctx, actor, "scrap-key-003", actions.ScrapInput{ProductID: product, Quantity: 4, Reason: "expired"}); !errors.Is(err, actions.ErrScrapInsufficient) {
		t.Fatalf("超過庫存應被擋下：%v", err)
	}
	if _, err := actions.RegisterScrap(ctx, actor, "scrap-key-004", actions.ScrapInput{ProductID: product + 999, Quantity: 1, Reason: "expired"}); !errors.Is(err, actions.ErrScrapNotFound) {
		t.Fatalf("商品不存在：%v", err)
	}
	if _, err := db.Exec(ctx, "update users set inventory_role='viewer' where id=?", actor); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RegisterScrap(ctx, actor, "scrap-key-005", actions.ScrapInput{ProductID: product, Quantity: 1, Reason: "expired"}); !errors.Is(err, actions.ErrScrapForbidden) {
		t.Fatalf("檢視者應被拒絕：%v", err)
	}
	client.AssertDatabaseHas("products", db.Values{"id": product, "stock": 3})
	client.AssertDatabaseCount("stock_scraps", 0)
}

func TestScrapRollsBackStockWhenLedgerInsertFails(t *testing.T) {
	client, actor, product := scrapFixture(t, "operator", 10)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "alter table stock_scraps add constraint injected_scrap_failure check(quantity<>7)"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.RegisterScrap(ctx, actor, "scrap-key-006", actions.ScrapInput{ProductID: product, Quantity: 7, Reason: "expired"}); err == nil {
		t.Fatal("故障注入應使交易失敗")
	}
	client.AssertDatabaseHas("products", db.Values{"id": product, "stock": 10})
	client.AssertDatabaseCount("stock_scraps", 0)
}

func TestScrapAPIRequiresAuthentication(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/scraps").AssertStatus(401)
	client.GetJSON("/api/scraps/1").AssertStatus(401)
	client.PostJSON("/api/scraps", map[string]any{"product_id": 1, "quantity": 1, "reason": "expired"}).AssertStatus(401)
}

func TestScrapAPIWorkflow(t *testing.T) {
	client, actor, product := scrapFixture(t, "operator", 20)
	browser := scrapBrowser(t, client, actor, "api-scrap-key-001")
	body := map[string]any{"product_id": product, "quantity": 3, "reason": "package_leak", "note": "紙盒破裂"}
	browser.PostJSON("/api/scraps", body).AssertOK().AssertJSONPath("data.stock_after", "17").AssertJSONPath("data.reason", "package_leak").AssertJSONPath("data.product_name", "合成報廢商品")
	browser.PostJSON("/api/scraps", body).AssertOK()
	client.AssertDatabaseCount("stock_scraps", 1)
	browser.PostJSON("/api/scraps", map[string]any{"product_id": product, "quantity": 4, "reason": "package_leak"}).AssertStatus(409)
	browser.PostJSON("/api/scraps", map[string]any{"product_id": product, "quantity": 1.5, "reason": "expired"}).AssertStatus(422)
	browser.WithHeader("Idempotency-Key", "api-scrap-key-002").PostJSON("/api/scraps", map[string]any{"product_id": product, "quantity": 1, "reason": "nope"}).AssertStatus(422)
	browser.WithHeader("Idempotency-Key", "api-scrap-key-003").PostJSON("/api/scraps", map[string]any{"product_id": product, "quantity": 99, "reason": "expired"}).AssertStatus(409)
	browser.WithHeader("Idempotency-Key", "api-scrap-key-004").PostJSON("/api/scraps", map[string]any{"product_id": product + 999, "quantity": 1, "reason": "expired"}).AssertStatus(404)
	browser.WithHeader("Idempotency-Key", "api-scrap-key-005").PostJSON("/api/scraps", map[string]any{"product_id": product, "quantity": 2, "reason": "expired"}).AssertOK()

	browser.GetJSON("/api/scraps").AssertOK().AssertJSONPath("summary.count", float64(2)).AssertJSONPath("summary.quantity", "5").AssertJSONPath("pagination.total", float64(2))
	browser.GetJSON("/api/scraps?reason=expired").AssertOK().AssertJSONPath("summary.count", float64(1)).AssertJSONPath("summary.quantity", "2")
	browser.GetJSON("/api/scraps?reason=nope").AssertStatus(422)
	browser.GetJSON("/api/scraps?limit=0").AssertStatus(422)
	browser.GetJSON("/api/scraps?date_from=2999-01-01").AssertOK().AssertJSONPath("summary.count", float64(0))
	browser.GetJSON("/api/scraps?date_from=2026-02-01&date_to=2026-01-01").AssertStatus(422)
	browser.GetJSON("/api/scraps?product_id="+strconv.FormatInt(product, 10)).AssertOK().AssertJSONPath("summary.count", float64(2))
	browser.GetJSON("/api/scraps?product_id="+strconv.FormatInt(product+999, 10)).AssertOK().AssertJSONPath("summary.count", float64(0))
	browser.GetJSON("/api/scraps/999999").AssertStatus(404)
}

func TestScrapAPIViewerCannotRegisterButCanRead(t *testing.T) {
	client, actor, product := scrapFixture(t, "viewer", 5)
	browser := scrapBrowser(t, client, actor, "api-scrap-key-010")
	browser.PostJSON("/api/scraps", map[string]any{"product_id": product, "quantity": 1, "reason": "expired"}).AssertStatus(403)
	browser.GetJSON("/api/scraps").AssertOK().AssertJSONPath("summary.count", float64(0))
	client.AssertDatabaseHas("products", db.Values{"id": product, "stock": 5})
}

func TestDemoResetClearsScraps(t *testing.T) {
	password := rand.Text()
	t.Setenv("FLOWERP_DEMO_PASSWORD", password)
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": demoDatabaseURL(t), "FLOWERP_DEMO_MODE": "true"}))
	user := client.Create(factories.User)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "update users set inventory_role='operator' where id=?", user.ID); err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values ('SCRAP-RESET','重置前報廢商品',9) returning id")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = actions.RegisterScrap(ctx, user.ID, "scrap-reset-001", actions.ScrapInput{ProductID: product.ID, Quantity: 2, Reason: "expired"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("stock_scraps", 1)
	client.Command("inventory:demo-reset").AssertSuccessful()
	client.AssertDatabaseCount("stock_scraps", 0)
}

func TestScrapNumberStaysUniqueBeyondSixDigits(t *testing.T) {
	client, actor, product := scrapFixture(t, "operator", 10)
	ctx := client.Context()
	want := map[int64]string{123: "SC-000123", 100000: "SC-100000", 999999: "SC-999999", 1000000: "SC-1000000", 9223372036854775806: "SC-9223372036854775806"}
	for id := range want {
		if _, err := db.Exec(ctx, "insert into stock_scraps(id,user_id,product_id,quantity,reason,stock_after,idempotency_key) values (?,?,?,1,'expired',10,?)", id, actor, product, "scrap-number-"+strconv.FormatInt(id, 10)); err != nil {
			t.Fatal(err)
		}
	}
	for id, number := range want {
		scrap, err := actions.FindScrap(ctx, id)
		if err != nil || scrap.Number != number {
			t.Errorf("id %d 的單號應為 %s，實際 %s（%v）", id, number, scrap.Number, err)
		}
	}
	list := scrapBrowser(t, client, actor, "scrap-number-list").GetJSON("/api/scraps").AssertOK().JSON[struct {
		Data []actions.Scrap `json:"data"`
	}]()
	if len(list.Data) != len(want) {
		t.Fatalf("列表應有 %d 筆，實際 %d 筆", len(want), len(list.Data))
	}
	for _, scrap := range list.Data {
		if scrap.Number != want[scrap.ID] {
			t.Errorf("列表 id %d 的單號應為 %s，實際 %s", scrap.ID, want[scrap.ID], scrap.Number)
		}
	}
}

func TestScrapRegisteredPastSixDigitsKeepsFullNumber(t *testing.T) {
	client, actor, product := scrapFixture(t, "operator", 10)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "alter table stock_scraps alter column id restart with 1000000"); err != nil {
		t.Fatal(err)
	}
	in := actions.ScrapInput{ProductID: product, Quantity: 1, Reason: "expired"}
	first, err := actions.RegisterScrap(ctx, actor, "scrap-key-million", in)
	if err != nil || first.Number != "SC-1000000" {
		t.Fatalf("登記後的單號應完整保留：%s（%v）", first.Number, err)
	}
	replay, err := actions.RegisterScrap(ctx, actor, "scrap-key-million", in)
	if err != nil || replay.Number != first.Number {
		t.Fatalf("重送應回相同單號：%s（%v）", replay.Number, err)
	}
}
