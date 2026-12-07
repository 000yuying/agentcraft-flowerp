package feature_test

import (
	"context"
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

func TestReceiptConcurrentConnections(t *testing.T) {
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
	actor, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into users(name,email,password,inventory_role) values ('併發驗收',?,'fixture-only','operator') returning id", fmt.Sprintf("concurrency-%d@example.invalid", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	product, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values (?,'併發合成商品',10) returning id", fmt.Sprintf("concurrency-%d", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		db.Exec(ctx, "delete from stock_receipts where user_id=?", actor.ID)
		db.Exec(ctx, "delete from products where id=?", product.ID)
		db.Exec(ctx, "delete from users where id=?", actor.ID)
	}()
	for _, sameKey := range []bool{true, false} {
		name := "不同鍵並行累加"
		if sameKey {
			name = "相同鍵只入庫一次"
		}
		t.Run(name, func(t *testing.T) {
			before, e := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=?", product.ID)
			if e != nil {
				t.Fatal(e)
			}
			var ready sync.WaitGroup
			ready.Add(4)
			start := make(chan struct{})
			errs := make(chan error, 4)
			pids := make(chan int64, 4)
			for i := range 4 {
				go func(i int) {
					err := db.Transaction(ctx, func(tx context.Context) error {
						pid, e := db.SelectOne[struct{ PID int64 }](tx, "select pg_backend_pid() as pid")
						if e != nil {
							ready.Done()
							return e
						}
						pids <- pid.PID
						ready.Done()
						<-start
						key := fmt.Sprintf("concurrent-%t-shared", sameKey)
						if !sameKey {
							key = fmt.Sprintf("concurrent-distinct-%d", i)
						}
						_, e = actions.ReceiveStock(tx, actor.ID, product.ID, 5, key)
						return e
					})
					errs <- err
				}(i)
			}
			waiting := make(chan struct{})
			go func() { ready.Wait(); close(waiting) }()
			select {
			case <-waiting:
			case <-ctx.Done():
				close(start)
				t.Fatal("併發連線未就緒")
			}
			close(start)
			unique := map[int64]bool{}
			for range 4 {
				if e := <-errs; e != nil {
					t.Fatal(e)
				}
				unique[<-pids] = true
			}
			if len(unique) != 4 {
				t.Fatalf("必須使用四個不同 PostgreSQL 連線，實際 %d", len(unique))
			}
			after, e := db.SelectOne[struct {
				Stock int64
				Count int64
			}](ctx, "select stock,(select count(*) from stock_receipts where user_id=?) as count from products where id=?", actor.ID, product.ID)
			expected, count := before.Stock+20, int64(5)
			if sameKey {
				expected = before.Stock + 5
				count = 1
			}
			if e != nil || after.Stock != expected || after.Count != count {
				t.Fatalf("庫存或流水錯誤：%+v %v", after, e)
			}
		})
	}
}
