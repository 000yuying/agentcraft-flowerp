package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"app/actions"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

func TestReceiptBatchConcurrentConnections(t *testing.T) {
	target := os.Getenv("ERP_CONCURRENCY_DATABASE_URL")
	if target == "" {
		t.Skip("需獨立真實 PostgreSQL：ERP_CONCURRENCY_DATABASE_URL")
	}
	address, err := url.Parse(target)
	if err != nil || (address.Hostname() != "127.0.0.1" && address.Hostname() != "localhost") || !strings.HasSuffix(address.Path, "_concurrency") {
		t.Fatal("只允許本機 _concurrency 驗收資料庫")
	}
	pool, err := db.Open(db.Config{URL: target, MaxConnections: 10}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	// 收貨動作需要應用程式時鐘，資料庫則改用獨立連線池。
	base := offlineClient(t, nil).Context()
	ctx, cancel := context.WithTimeout(pool.Context(base), 60*time.Second)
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
	actor := insert("insert into users(name,email,password,inventory_role) values ('分批併發',?,'fixture-only','operator')", "batch-"+tag+"@example.invalid")
	supplier := insert("insert into suppliers(code,name) values (?,'併發供應商')", "B-"+tag)
	location := insert("insert into storage_locations(code,zone) values (?,'併發區')", "B"+tag[len(tag)-12:])
	products := []int64{insert("insert into products(sku,name,stock) values (?,'併發甲',10)", "BA-"+tag), insert("insert into products(sku,name,stock) values (?,'併發乙',10)", "BB-"+tag)}
	defer func() {
		cleanup, cancel := context.WithTimeout(pool.Context(base), 10*time.Second)
		defer cancel()
		for _, query := range []string{
			"delete from stock_receipts where user_id=?",
			"delete from receipt_order_batch_lines where batch_id in (select id from receipt_order_batches where user_id=?)",
			"delete from receipt_order_batches where user_id=?",
			"delete from receipt_order_lines where order_id in (select id from receipt_orders where user_id=?)",
			"delete from receipt_orders where user_id=?",
		} {
			if _, err := db.Exec(cleanup, query, actor); err != nil {
				t.Error(err)
			}
		}
		db.Exec(cleanup, "delete from products where id in (?,?)", products[0], products[1])
		db.Exec(cleanup, "delete from storage_locations where id=?", location)
		db.Exec(cleanup, "delete from suppliers where id=?", supplier)
		db.Exec(cleanup, "delete from users where id=?", actor)
	}()
	newOrder := func(name string) actions.Order {
		t.Helper()
		order, err := actions.CreateReceiptOrder(ctx, actor, name+"-"+tag, expectedInput(supplier, products))
		if err != nil {
			t.Fatal(err)
		}
		return order
	}
	// together 讓每個動作先取得自己的連線再同時開始，確保真的並行。
	together := func(count int, run func(context.Context, int) error) []error {
		t.Helper()
		var ready, done sync.WaitGroup
		ready.Add(count)
		start, errs, pids := make(chan struct{}), make([]error, count), make([]int64, count)
		for i := range count {
			done.Go(func() {
				var once sync.Once
				defer once.Do(ready.Done)
				errs[i] = db.Transaction(ctx, func(tx context.Context) error {
					pid, err := db.SelectOne[struct{ PID int64 }](tx, "select pg_backend_pid() as pid")
					if err != nil {
						return err
					}
					pids[i] = pid.PID
					once.Do(ready.Done)
					<-start
					return run(tx, i)
				})
			})
		}
		ready.Wait()
		close(start)
		done.Wait()
		unique := map[int64]bool{}
		for _, pid := range pids {
			unique[pid] = true
		}
		if len(unique) != count {
			t.Fatalf("必須使用 %d 個不同連線，實際 %d", count, len(unique))
		}
		return errs
	}

	t.Run("同鍵並行重送只入帳一次", func(t *testing.T) {
		order := newOrder("same-key")
		before := stateOf(t, ctx, order.ID)
		results := make([]actions.ReceiptBatch, 6)
		for _, err := range together(6, func(tx context.Context, i int) (err error) {
			results[i], err = actions.ReceiveBatch(tx, actor, order.ID, "same-batch-"+tag, batchInput(received(order.Lines[0].ID, 2, location, "good")))
			return err
		}) {
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, result := range results {
			if !reflect.DeepEqual(result, results[0]) {
				t.Fatalf("重送結果不同：%+v", results)
			}
		}
		if after := stateOf(t, ctx, order.ID); after != (batchState{Stock: before.Stock + 2, Batches: 1, Lines: 1, Ledger: 1, Posted: 2}) {
			t.Fatalf("重複入帳：%+v", after)
		}
	})

	t.Run("不同批次並行不可合計超收", func(t *testing.T) {
		order := newOrder("race-over")
		before := stateOf(t, ctx, order.ID)
		accepted := 0
		for _, err := range together(6, func(tx context.Context, i int) error {
			_, err := actions.ReceiveBatch(tx, actor, order.ID, fmt.Sprintf("race-%d-%s", i, tag), batchInput(received(order.Lines[0].ID, 2, location, "good")))
			return err
		}) {
			if err == nil {
				accepted++
			} else if !errors.Is(err, actions.ErrOverReceipt) {
				t.Fatal(err)
			}
		}
		if after := stateOf(t, ctx, order.ID); accepted != 2 || after != (batchState{Stock: before.Stock + 4, Batches: 2, Lines: 2, Ledger: 2, Posted: 4}) {
			t.Fatalf("預期只收下兩批：%d %+v", accepted, after)
		}
	})

	t.Run("整張點收與分批並行只有一方成功", func(t *testing.T) {
		order := newOrder("race-whole")
		before := stateOf(t, ctx, order.ID)
		full := batchInput(received(order.Lines[0].ID, 5, location, "good"), received(order.Lines[1].ID, 5, location, "good"))
		errs := together(2, func(tx context.Context, i int) error {
			if i == 0 {
				_, err := actions.ReceiveReceiptOrder(tx, actor, order.ID, full)
				return err
			}
			_, err := actions.ReceiveBatch(tx, actor, order.ID, "whole-"+tag, full)
			return err
		})
		wholeWon := errs[0] == nil && errors.Is(errs[1], actions.ErrOrderClosed)
		batchWon := errs[1] == nil && errors.Is(errs[0], actions.ErrOrderHasBatches)
		if after := stateOf(t, ctx, order.ID); (!wholeWon && !batchWon) || after.Stock != before.Stock+10 || after.Batches != 1 {
			t.Fatalf("重複入帳：%v %+v", errs, after)
		}
	})

	t.Run("不同單據反向送出相同商品不會死結", func(t *testing.T) {
		for round := range 5 {
			orders := make([]actions.Order, 6)
			for i := range orders {
				orders[i] = newOrder(fmt.Sprintf("lock-%d-%d", round, i))
			}
			for _, err := range together(len(orders), func(tx context.Context, i int) error {
				lines := []actions.ReceivedLine{received(orders[i].Lines[0].ID, 1, location, "good"), received(orders[i].Lines[1].ID, 1, location, "good")}
				if i%2 == 1 {
					lines[0], lines[1] = lines[1], lines[0]
				}
				_, err := actions.ReceiveBatch(tx, actor, orders[i].ID, fmt.Sprintf("lock-%d-%d-%s", round, i, tag), batchInput(lines...))
				return err
			}) {
				if err != nil {
					t.Fatal(err)
				}
			}
		}
	})
}
