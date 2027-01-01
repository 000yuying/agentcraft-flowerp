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
	"app/support/inventory"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

// 四個獨立連線同時從帳上 5 個各扣 2 個：只能成功兩次，其餘擋下，庫存停在 1，不會超賣成負數。
func TestIssueStockConcurrentConnectionsNeverGoNegative(t *testing.T) {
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
	var ids []int64
	for i := range 2 {
		p, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into products(sku,name,stock) values (?,'出庫併發合成商品',5) returning id", fmt.Sprintf("issue-concurrency-%d-%d", time.Now().UnixNano(), i))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	defer db.Exec(ctx, "delete from products where id = any(?::bigint[])", ids)

	var ready sync.WaitGroup
	ready.Add(4)
	start := make(chan struct{})
	errs := make(chan error, 4)
	pids := make(chan int64, 4)
	for i := range 4 {
		go func(i int) {
			// 兩兩以相反順序送出同一批商品，驗證固定上鎖順序不會死結。
			lines := []actions.IssueLine{{ProductID: ids[0], Quantity: 2}, {ProductID: ids[1], Quantity: 2}}
			if i%2 == 1 {
				lines[0], lines[1] = lines[1], lines[0]
			}
			errs <- db.Transaction(ctx, func(tx context.Context) error {
				pid, e := db.SelectOne[struct{ PID int64 }](tx, "select pg_backend_pid() as pid")
				if e != nil {
					ready.Done()
					return e
				}
				pids <- pid.PID
				ready.Done()
				<-start
				_, e = actions.IssueStock(tx, actions.IssueInput{Lines: lines})
				return e
			})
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
	succeeded, blocked := 0, 0
	unique := map[int64]bool{}
	for range 4 {
		switch e := <-errs; {
		case e == nil:
			succeeded++
		case errors.Is(e, inventory.ErrInsufficientStock):
			blocked++
		default:
			t.Fatalf("非預期錯誤：%v", e)
		}
		unique[<-pids] = true
	}
	if len(unique) != 4 {
		t.Fatalf("必須使用四個不同 PostgreSQL 連線，實際 %d", len(unique))
	}
	if succeeded != 2 || blocked != 2 {
		t.Fatalf("應成功 2 次、擋下 2 次，實際成功 %d、擋下 %d", succeeded, blocked)
	}
	rows, err := db.Select[struct{ Stock int64 }](ctx, "select stock from products where id = any(?::bigint[]) order by id", ids)
	if err != nil || len(rows) != 2 || rows[0].Stock != 1 || rows[1].Stock != 1 {
		t.Fatalf("庫存應停在 1：%+v %v", rows, err)
	}
}
