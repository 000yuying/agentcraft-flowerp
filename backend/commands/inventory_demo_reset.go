package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"app/services"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

type ResetInventoryDemo struct{}

func (*ResetInventoryDemo) Name() string { return "inventory:demo-reset" }
func (*ResetInventoryDemo) Description() string {
	return "公開示範站專用：清空業務資料與帳號後重建示範資料（非互動，供排程呼叫）"
}

// demoResetTables 依外鍵相依順序排列；新增參照這些表的資料表時，未列入會讓刪除失敗並整筆回滾。
var demoResetTables = []string{"member_changes", "api_tokens", "purchase_order_events", "purchase_order_lines", "purchase_orders", "return_order_lines", "return_orders", "stock_scraps", "stock_adjustments", "stocktake_lines", "stocktakes", "stock_receipts", "receipt_order_batch_lines", "receipt_order_batches", "receipt_order_lines", "receipt_orders", "products", "storage_locations", "suppliers", "users"}

func (*ResetInventoryDemo) Run(ctx context.Context, c *console.Console) error {
	started := time.Now()
	cfg := config.From(ctx)
	demo := services.From(ctx).Demo
	demo.Password = os.Getenv("FLOWERP_DEMO_PASSWORD")
	if err := validateDemoReset(cfg, demo); err != nil {
		return err
	}
	hashed, err := hash.Make(ctx, demo.Password)
	if err != nil {
		return errors.New("示範帳號密碼雜湊失敗；未變更資料")
	}
	sessions := cfg.Session.Table
	if sessions == "" {
		sessions = "sessions"
	}
	var products, orders int64
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended('flowerp-demo-reset',0))"); err != nil {
			return err
		}
		// EXCLUSIVE 只擋寫入、不擋一般查詢：重置期間訪客仍看到舊資料，提交後一次切換。
		if _, err := db.Exec(ctx, "lock table "+joinTables(demoResetTables)+" in exclusive mode"); err != nil {
			return err
		}
		for _, table := range append(demoResetTables[:len(demoResetTables):len(demoResetTables)], sessions) {
			if _, err := db.Exec(ctx, "delete from "+quoteIdent(table)); err != nil {
				return fmt.Errorf("清除 %s 失敗：%w", table, err)
			}
		}
		if err := SeedDemo(ctx); err != nil {
			return err
		}
		if err := upsertDemoAccounts(ctx, hashed); err != nil {
			return err
		}
		counts, err := db.SelectOne[struct{ Products, Orders int64 }](ctx, "select (select count(*) from products) as products,(select count(*) from receipt_orders) as orders")
		products, orders = counts.Products, counts.Orders
		return err
	})
	if err != nil {
		return fmt.Errorf("示範資料重置失敗，交易已回滾、資料維持原狀：%w", err)
	}
	c.Line(fmt.Sprintf("示範資料已重置：商品 %d 筆、入庫單 %d 筆、示範帳號 %d 個，耗時 %.1f 秒。", products, orders, len(services.DemoAccounts), time.Since(started).Seconds()))
	return nil
}

// validateDemoReset 要求三項條件同時成立；任何一項不符即拒絕，不碰資料庫。
func validateDemoReset(cfg *config.Config, demo services.Demo) error {
	if !demo.Enabled {
		return errors.New("拒絕重置：未設定 FLOWERP_DEMO_MODE=true")
	}
	name, _, err := demoDatabaseTarget(cfg)
	if err != nil {
		return fmt.Errorf("拒絕重置：%w", err)
	}
	if !hasNameSegment(name, "demo") {
		return errors.New("拒絕重置：資料庫名稱須含獨立 demo 段落（例如 flowerp_demo）")
	}
	if err := demo.PasswordError(); err != nil {
		return fmt.Errorf("拒絕重置：%w", err)
	}
	return nil
}

func joinTables(tables []string) string {
	quoted := make([]string, len(tables))
	for i, table := range tables {
		quoted[i] = quoteIdent(table)
	}
	return strings.Join(quoted, ",")
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
