package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"app/actions"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

// 與 TestReceiptConcurrentConnections 同一個閘門：需獨立真實 PostgreSQL（庫名以 _concurrency 結尾且已 migrate）。
func TestScrapConcurrentConnectionsNeverGoNegative(t *testing.T) {
	target := os.Getenv("ERP_CONCURRENCY_DATABASE_URL")
	if target == "" {
		t.Skip("需獨立真實 PostgreSQL：ERP_CONCURRENCY_DATABASE_URL")
	}
	address, err := url.Parse(target)
	if err != nil || (address.Hostname() != "127.0.0.1" && address.Hostname() != "localhost") || !strings.HasSuffix(address.Path, "_concurrency") {
		t.Fatal("只允許本機 _concurrency 驗收資料庫")
	}
	pool, err := db.Open(db.Config{URL: target, MaxConnections: 8}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(pool.Context(context.Background()), 20*time.Second)
	defer cancel()
	stamp := time.Now().UnixNano()
	actor, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into users(name,email,password,inventory_role) values ('報廢併發驗收',?,'fixture-only','operator') returning id", fmt.Sprintf("scrap-concurrency-%d@example.invalid", stamp))
	if err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values (?,'報廢併發合成商品',5) returning id", fmt.Sprintf("scrap-concurrency-%d", stamp))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		db.Exec(ctx, "delete from stock_scraps where user_id=?", actor.ID)
		db.Exec(ctx, "delete from products where id=?", product.ID)
		db.Exec(ctx, "delete from users where id=?", actor.ID)
	}()
	var wg sync.WaitGroup
	results := make([]error, 8)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, results[i] = actions.RegisterScrap(ctx, actor.ID, fmt.Sprintf("scrap-concurrent-%d", i), actions.ScrapInput{ProductID: product.ID, Quantity: 2, Reason: "expired"})
		}()
	}
	wg.Wait()
	ok := 0
	for _, err := range results {
		if err == nil {
			ok++
		} else if !errors.Is(err, actions.ErrScrapInsufficient) {
			t.Fatal(err)
		}
	}
	after, err := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=?", product.ID)
	if err != nil || ok != 2 || after.Stock != 1 {
		t.Fatalf("庫存 5、每筆 2：應成功 2 筆、剩 1；實際成功 %d、庫存 %d、錯誤 %v", ok, after.Stock, err)
	}
}
