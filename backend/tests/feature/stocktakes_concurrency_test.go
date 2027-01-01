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

// 點收依商品 ID 由小到大鎖商品；建立盤點即使品項順序相反，也必須依同樣順序上鎖。
func TestStocktakeCreateConcurrentConnectionsWithReceiving(t *testing.T) {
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
	// 建立單據需要應用程式時鐘，資料庫則改用獨立連線池。
	ctx, cancel := context.WithTimeout(pool.Context(offlineClient(t, nil).Context()), 60*time.Second)
	defer cancel()
	tag := fmt.Sprint(time.Now().UnixNano())
	insert := func(query string, args ...any) int64 {
		t.Helper()
		row, err := db.SelectOne[struct{ ID int64 }](ctx, query+" returning id", args...)
		if err != nil {
			t.Fatal(err)
		}
		return row.ID
	}
	actor := insert("insert into users(name,email,password,inventory_role) values ('盤點併發',?,'fixture-only','operator')", "stocktake-"+tag+"@example.invalid")
	supplier := insert("insert into suppliers(code,name) values (?,'盤點併發供應商')", "C-"+tag)
	location := insert("insert into storage_locations(code,zone) values (?,'盤點併發區')", "C"+tag[len(tag)-12:])
	first := insert("insert into products(sku,name,stock) values (?,'盤點併發甲',10)", "CA-"+tag)
	second := insert("insert into products(sku,name,stock) values (?,'盤點併發乙',10)", "CB-"+tag)
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		for _, step := range []struct {
			query string
			id    int64
		}{
			{"delete from stocktake_lines where stocktake_id in (select id from stocktakes where created_by=?)", actor},
			{"delete from stocktakes where created_by=?", actor},
			{"delete from stock_receipts where user_id=?", actor},
			{"delete from receipt_order_batch_lines where batch_id in (select id from receipt_order_batches where user_id=?)", actor},
			{"delete from receipt_order_batches where user_id=?", actor},
			{"delete from receipt_order_lines where order_id in (select id from receipt_orders where user_id=?)", actor},
			{"delete from receipt_orders where user_id=?", actor},
			{"delete from products where id=?", first},
			{"delete from products where id=?", second},
			{"delete from storage_locations where id=?", location},
			{"delete from suppliers where id=?", supplier},
			{"delete from users where id=?", actor},
		} {
			if _, err := db.Exec(cleanup, step.query, step.id); err != nil {
				t.Error(err)
			}
		}
	}()
	create := func(ctx context.Context, key string) error {
		_, err := actions.CreateStocktake(ctx, actor, key+"-"+tag, actions.StocktakeInput{LocationID: location, ProductIDs: []int64{second, first}})
		return err
	}

	t.Run("等第一個商品時不可先占住後面的商品", func(t *testing.T) {
		created := make(chan error, 1)
		err := db.Transaction(ctx, func(tx context.Context) error {
			if _, err := db.Exec(tx, "select id from products where id=? for update", first); err != nil {
				return err
			}
			pids := make(chan int64, 1)
			go func() {
				created <- db.Transaction(ctx, func(other context.Context) error {
					row, err := db.SelectOne[struct{ PID int64 }](other, "select pg_backend_pid() as pid")
					pids <- row.PID
					if err != nil {
						return err
					}
					return create(other, "lock-order")
				})
			}()
			for pid := <-pids; ; time.Sleep(10 * time.Millisecond) {
				row, err := db.SelectOne[struct{ Waiting bool }](ctx, "select exists(select 1 from pg_locks where pid=? and not granted) as waiting", pid)
				if err != nil {
					return err
				}
				if row.Waiting {
					break
				}
			}
			_, err := db.Exec(tx, "select id from products where id=? for update", second)
			return err
		})
		if other := <-created; err != nil || other != nil {
			t.Fatalf("建立盤點與點收互相等待：%v / %v", err, other)
		}
	})

	t.Run("與點收同時執行都成功", func(t *testing.T) {
		const rounds, workers = 20, 2
		five := int64(5)
		for round := range rounds {
			var work []func() error
			for i := range workers {
				key := fmt.Sprintf("round-%d-%d", round, i)
				order, err := actions.CreateReceiptOrder(ctx, actor, key+"-"+tag, expectedInput(supplier, []int64{first, second}))
				if err != nil {
					t.Fatal(err)
				}
				var input actions.ReceiveInput
				for _, line := range order.Lines {
					input.Lines = append(input.Lines, actions.ReceivedLine{LineID: line.ID, ReceivedQuantity: &five, LocationID: location, Condition: "good"})
				}
				work = append(work,
					func() error { _, err := actions.ReceiveReceiptOrder(ctx, actor, order.ID, input); return err },
					func() error { return create(ctx, key) })
			}
			start := make(chan struct{})
			var done sync.WaitGroup
			for _, run := range work {
				done.Go(func() {
					<-start
					if err := run(); err != nil {
						t.Errorf("第 %d 輪：%v", round, err)
					}
				})
			}
			close(start)
			done.Wait()
		}
		row, err := db.SelectOne[struct{ First, Second, Stocktakes int64 }](ctx, "select (select stock from products where id=?) as first,(select stock from products where id=?) as second,(select count(*) from stocktakes where created_by=? and idempotency_key like 'round-%') as stocktakes", first, second, actor)
		want := int64(10 + rounds*workers*5)
		if err != nil || row.First != want || row.Second != want || row.Stocktakes != rounds*workers {
			t.Fatalf("庫存或盤點單數錯誤：%+v，庫存應為 %d：%v", row, want, err)
		}
	})
}
