package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"sync"
	"time"

	"app/actions"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "量測／驗證失敗（不輸出連線資訊）")
		os.Exit(1)
	}
}
func run() error {
	started := time.Now().UTC()
	target, parseErr := url.Parse(os.Getenv("DATABASE_URL"))
	if parseErr != nil || target == nil || (target.Hostname() != "127.0.0.1" && target.Hostname() != "localhost") || !regexp.MustCompile(`^/flowerp_erp_s003_(fixture|restore)_[0-9]+_[0-9]+$`).MatchString(target.Path) {
		return fmt.Errorf("只允許隔離驗證資料庫")
	}
	pool, err := db.Open(db.Config{URL: os.Getenv("DATABASE_URL"), MaxConnections: 20}, postgres.Driver)
	if err != nil {
		return err
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(pool.Context(context.Background()), 10*time.Minute)
	defer cancel()
	mode := "measure"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	if mode == "continue" {
		_, err = actions.ReceiveStock(ctx, 1, 1, 7, "restore-continue")
		if err != nil {
			return err
		}
		return verify(ctx, 1007, 1001)
	}
	if mode != "measure" && mode != "seed" {
		return fmt.Errorf("模式錯誤")
	}
	if _, err = db.Exec(ctx, "insert into users(name,email,password,inventory_role) values ('合成量測','baseline@example.invalid','fixture-only','operator')"); err != nil {
		return err
	}
	if _, err = db.Exec(ctx, "insert into products(sku,name,stock) select 'baseline-'||i,'合成商品',0 from generate_series(1,100) i"); err != nil {
		return err
	}
	for i := range 1000 {
		if _, err = actions.ReceiveStock(ctx, 1, 1, 1, fmt.Sprintf("seed-%08d", i)); err != nil {
			return err
		}
	}
	if err = verify(ctx, 1000, 1000); err != nil {
		return err
	}
	if mode == "seed" {
		return nil
	}
	version, err := db.SelectOne[struct{ Version string }](ctx, "select version() as version")
	if err != nil {
		return err
	}
	results := map[string]summary{}
	expected := int64(1000)
	measure := func(name string, parallel int, replay bool) error {
		const n = 200
		samples := make([]int64, n)
		failures := 0
		var mu sync.Mutex
		var wg sync.WaitGroup
		start := make(chan struct{})
		begin := time.Now()
		for worker := range parallel {
			wg.Add(1)
			go func(worker int) {
				defer wg.Done()
				<-start
				for i := worker; i < n; i += parallel {
					key := fmt.Sprintf("%s-%08d", name, i)
					if replay {
						key = "seed-00000000"
					}
					t := time.Now()
					receipt, e := actions.ReceiveStock(ctx, 1, 1, 1, key)
					samples[i] = time.Since(t).Nanoseconds()
					if e != nil || (replay && receipt.ID != 1) {
						mu.Lock()
						failures++
						mu.Unlock()
					}
				}
			}(worker)
		}
		close(start)
		wg.Wait()
		results[name] = summarize(samples, failures, time.Since(begin))
		if !replay {
			expected += int64(n - failures)
		}
		return verify(ctx, expected, expected)
	}
	for _, p := range []int{1, 4, 16} {
		if err = measure(fmt.Sprintf("distinct_%d", p), p, false); err != nil {
			return err
		}
	}
	if err = measure("idempotent_replay", 1, true); err != nil {
		return err
	}
	report := map[string]any{"go": runtime.Version(), "postgresql": version.Version, "cpu_cores": runtime.NumCPU(), "started_at_utc": started.Format(time.RFC3339), "initial_products": 100, "initial_receipts": 1000, "operations_per_scenario": 200, "repetitions": 1, "pool_max_connections": 20, "results": results, "inventory_verified": true}
	if err = json.NewEncoder(os.Stdout).Encode(report); err != nil {
		return err
	}
	for _, s := range results {
		if s.Errors > 0 {
			return fmt.Errorf("操作失敗")
		}
	}
	return nil
}
func verify(ctx context.Context, stock, count int64) error {
	actual, err := db.SelectOne[struct {
		Stock int64
		Count int64
		Keys  int64
	}](ctx, "select stock,(select count(*) from stock_receipts) as count,(select count(distinct (user_id,idempotency_key)) from stock_receipts) as keys from products where id=1")
	if err != nil {
		return err
	}
	if actual.Stock != stock || actual.Count != count || actual.Keys != count {
		return fmt.Errorf("庫存／流水／冪等鍵不一致")
	}
	return nil
}
