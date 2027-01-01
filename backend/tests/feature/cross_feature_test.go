package feature_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"
)

// 部分到貨後，採購單明細與庫存總覽的在途量必須一致，只計尚未到貨的數量。
func TestPurchaseOrderInTransitMatchesOverviewAfterPartialReceipt(t *testing.T) {
	f := newPurchaseFixture(t)
	ctx := f.client.Context()
	location, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into storage_locations(code,zone) values ('PT-1','在途區') returning id")
	if err != nil {
		t.Fatal(err)
	}
	purchase := f.create("in-transit-purchase", f.input(1, 1))
	order, err := actions.CreateReceiptOrder(ctx, purchase.CreatedBy, "in-transit-receipt", actions.OrderInput{SupplierID: f.supplier, Lines: []actions.ExpectedLine{{ProductID: f.products[0], ExpectedQuantity: 10}}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		f.viewer.GetJSON(purchasePath(purchase, "")).AssertOK().AssertJSONPath("data.lines.0.in_transit", want)
		f.viewer.GetJSON("/api/inventory-overview").AssertOK().AssertJSONPath("data.0.in_transit", want)
	}
	check("10")
	for i, want := range []string{"6", "0"} {
		if _, err := actions.ReceiveBatch(ctx, purchase.CreatedBy, order.ID, fmt.Sprintf("in-transit-batch-%d", i), batchInput(received(order.Lines[0].ID, []int64{4, 6}[i], location.ID, "good"))); err != nil {
			t.Fatal(err)
		}
		check(want)
	}
}

// 示範重置必須清掉每一張直接或間接參照帳號、商品等示範資料的表。新增這類資料表時，
// 要在這裡補一筆訪客資料並納入 demoResetTables，否則示範站重置會因外鍵失敗。
func TestDemoResetClearsEveryDependentTable(t *testing.T) {
	t.Setenv("FLOWERP_DEMO_PASSWORD", rand.Text())
	client := tests.New(t, laraveltest.Env(map[string]string{"DATABASE_URL": demoDatabaseURL(t), "FLOWERP_DEMO_MODE": "true"}))
	ctx := client.Context()
	client.Command("inventory:demo-reset").AssertSuccessful()
	operator := client.Create(factories.User, func(u *models.User) { u.InventoryRole = "operator" })
	reviewer := roleUser(t, client, "manager")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	id := func(query string) int64 {
		t.Helper()
		row, err := db.SelectOne[struct{ ID int64 }](ctx, query)
		must(err)
		return row.ID
	}
	product, location := id("select max(id) as id from products"), id("select min(id) as id from storage_locations")
	lead := int64(1)
	supplier, err := actions.CreateSupplier(ctx, operator.ID, "visitor-supplier", actions.SupplierInput{Name: "訪客供應商", TaxID: "12345678", Phone: "02-0000-0000", PaymentTerms: "cod", Products: []actions.SupplierProductInput{{ProductID: product, UnitPrice: 1, LeadDays: &lead}}})
	must(err)
	_, err = actions.CreatePurchaseOrder(ctx, operator.ID, "visitor-purchase", actions.PurchaseOrderInput{SupplierID: supplier.ID, Lines: []actions.PurchaseLineInput{{ProductID: product, Quantity: 1}}})
	must(err)
	order, err := actions.CreateReceiptOrder(ctx, operator.ID, "visitor-receipt", actions.OrderInput{SupplierID: supplier.ID, Lines: []actions.ExpectedLine{{ProductID: product, ExpectedQuantity: 5}}})
	must(err)
	_, err = actions.ReceiveBatch(ctx, operator.ID, order.ID, "visitor-batch", batchInput(received(order.Lines[0].ID, 5, location, "good")))
	must(err)
	_, err = actions.CreateReturnOrder(ctx, operator.ID, "visitor-return", actions.ReturnInput{Kind: "supplier", SupplierID: supplier.ID, ReceiptOrderID: &order.ID, Lines: []actions.ReturnLineInput{{ProductID: product, Quantity: 1, Reason: "box_damaged"}}})
	must(err)
	_, err = actions.RegisterScrap(ctx, operator.ID, "visitor-scrap", actions.ScrapInput{ProductID: product, Quantity: 1, Reason: "dropped"})
	must(err)
	_, err = actions.ChangeMemberRole(ctx, reviewer.ID, client.Create(factories.User).ID, "picker", nil)
	must(err)
	stocktake, err := actions.CreateStocktake(ctx, operator.ID, "visitor-stocktake", actions.StocktakeInput{LocationID: location, ProductIDs: []int64{product}})
	must(err)
	_, err = actions.RecordCount(ctx, operator.ID, stocktake.ID, stocktake.Lines[0].ID, actions.CountInput{CountedQuantity: quantity(1)})
	must(err)
	_, err = actions.SubmitStocktake(ctx, operator.ID, stocktake.ID)
	must(err)
	_, err = actions.ApproveStocktake(ctx, reviewer.ID, stocktake.ID, actions.ReviewInput{})
	must(err)
	_, err = db.Exec(ctx, "insert into api_tokens(token_hash,user_id,expires_at) values ('visitor-token',?,current_timestamp)", operator.ID)
	must(err)

	tables, err := db.Select[struct{ Name string }](ctx, `with recursive dependent(id) as (
 select unnest(array['users','products','suppliers','storage_locations','receipt_orders'])::regclass::oid
 union select c.conrelid from pg_constraint c join dependent d on c.confrelid=d.id where c.contype='f'
) select r.relname as name from dependent d join pg_class r on r.oid=d.id order by r.relname`)
	must(err)
	count := func(table string) int64 {
		t.Helper()
		row, err := db.SelectOne[struct{ Total int64 }](ctx, `select count(*) as total from "`+table+`"`)
		must(err)
		return row.Total
	}
	for _, table := range tables {
		if count(table.Name) == 0 {
			t.Errorf("%s 參照示範資料但沒有訪客資料，請補上並確認已納入示範重置", table.Name)
		}
	}
	for range 2 {
		client.Command("inventory:demo-reset").AssertSuccessful().AssertOutputContains("商品 42 筆、入庫單 120 筆、示範帳號 9 個")
	}
	seeded := []string{"users", "products", "suppliers", "supplier_products", "storage_locations", "receipt_orders", "receipt_order_lines", "receipt_order_batches", "receipt_order_batch_lines", "stock_receipts"}
	for _, table := range tables {
		if left := count(table.Name); !slices.Contains(seeded, table.Name) && left != 0 {
			t.Errorf("重置後 %s 仍有 %d 筆訪客資料", table.Name, left)
		}
	}
	client.AssertDatabaseCount("users", 10)
	client.AssertDatabaseMissing("suppliers", db.Values{"id": supplier.ID})
	client.AssertDatabaseMissing("supplier_products", db.Values{"supplier_id": supplier.ID})
}

type movementPool struct {
	ctx                       context.Context
	actor, supplier, location int64
	products                  []int64
	tag                       string
}

func newMovementPool(t *testing.T) movementPool {
	t.Helper()
	target := os.Getenv("ERP_CONCURRENCY_DATABASE_URL")
	if target == "" {
		t.Skip("需獨立真實 PostgreSQL：ERP_CONCURRENCY_DATABASE_URL")
	}
	address, err := url.Parse(target)
	if err != nil || (address.Hostname() != "127.0.0.1" && address.Hostname() != "localhost") || !strings.HasSuffix(address.Path, "_concurrency") {
		t.Fatal("只允許本機 _concurrency 驗收資料庫")
	}
	pool, err := db.Open(db.Config{URL: target, MaxConnections: 12}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	ctx, cancel := context.WithTimeout(pool.Context(offlineClient(t, nil).Context()), 60*time.Second)
	t.Cleanup(cancel)
	m := movementPool{ctx: ctx, tag: fmt.Sprint(time.Now().UnixNano())}
	insert := func(query string, args ...any) int64 {
		t.Helper()
		row, err := db.SelectOne[struct{ ID int64 }](ctx, query+" returning id", args...)
		if err != nil {
			t.Fatal(err)
		}
		return row.ID
	}
	m.actor = insert("insert into users(name,email,password,inventory_role) values ('跨功能併發',?,'fixture-only','operator')", "cross-"+m.tag+"@example.invalid")
	m.supplier = insert("insert into suppliers(code,name) values (?,'跨功能供應商')", "X-"+m.tag)
	m.location = insert("insert into storage_locations(code,zone) values (?,'跨功能區')", "X"+m.tag[len(m.tag)-12:])
	for i := range 2 {
		m.products = append(m.products, insert("insert into products(sku,name,stock) values (?,'跨功能商品',500)", fmt.Sprintf("X%d-%s", i, m.tag)))
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		for _, query := range []string{
			"delete from purchase_order_events where user_id=?",
			"delete from purchase_order_lines where order_id in (select id from purchase_orders where created_by=?)",
			"delete from purchase_orders where created_by=?",
			"delete from return_order_lines where order_id in (select id from return_orders where user_id=?)",
			"delete from return_orders where user_id=?",
			"delete from stock_scraps where user_id=?",
			"delete from stocktake_lines where stocktake_id in (select id from stocktakes where created_by=?)",
			"delete from stocktakes where created_by=?",
			"delete from stock_receipts where user_id=?",
			"delete from receipt_order_batch_lines where batch_id in (select id from receipt_order_batches where user_id=?)",
			"delete from receipt_order_batches where user_id=?",
			"delete from receipt_order_lines where order_id in (select id from receipt_orders where user_id=?)",
			"delete from receipt_orders where user_id=?",
		} {
			if _, err := db.Exec(cleanup, query, m.actor); err != nil {
				t.Error(err)
			}
		}
		db.Exec(cleanup, "delete from products where id = any(?::bigint[])", m.products)
		db.Exec(cleanup, "delete from storage_locations where id=?", m.location)
		db.Exec(cleanup, "delete from suppliers where id=?", m.supplier)
		db.Exec(cleanup, "delete from users where id=?", m.actor)
	})
	return m
}

// 所有會鎖商品的功能同時以相反品項順序執行：不可死結，庫存必須等於各單據異動的總和。
func TestCrossFeatureConcurrentConnectionsKeepStockConsistent(t *testing.T) {
	m := newMovementPool(t)
	first, second := m.products[0], m.products[1]
	reversed := []int64{second, first}
	revision, price, lead := int64(1), int64(1), int64(1)
	const rounds = 12
	for round := range rounds {
		key := func(name string) string { return fmt.Sprintf("%s-%d-%s", name, round, m.tag) }
		order, err := actions.CreateReceiptOrder(m.ctx, m.actor, key("order"), actions.OrderInput{SupplierID: m.supplier, Lines: []actions.ExpectedLine{{ProductID: first, ExpectedQuantity: 3}, {ProductID: second, ExpectedQuantity: 3}}})
		if err != nil {
			t.Fatal(err)
		}
		work := map[string]func(context.Context) error{
			"分批收貨": func(ctx context.Context) error {
				_, err := actions.ReceiveBatch(ctx, m.actor, order.ID, key("batch"), batchInput(received(order.Lines[1].ID, 3, m.location, "good"), received(order.Lines[0].ID, 3, m.location, "good")))
				return err
			},
			"退供應商": func(ctx context.Context) error {
				_, err := actions.CreateReturnOrder(ctx, m.actor, key("return"), actions.ReturnInput{Kind: "supplier", SupplierID: m.supplier, Lines: []actions.ReturnLineInput{{ProductID: second, Quantity: 2, Reason: "other"}, {ProductID: first, Quantity: 2, Reason: "other"}}})
				return err
			},
			"報廢": func(ctx context.Context) error {
				_, err := actions.RegisterScrap(ctx, m.actor, key("scrap"), actions.ScrapInput{ProductID: second, Quantity: 1, Reason: "dropped"})
				return err
			},
			"出庫": func(ctx context.Context) error {
				_, err := actions.IssueStock(ctx, actions.IssueInput{Lines: []actions.IssueLine{{ProductID: second, Quantity: 1}, {ProductID: first, Quantity: 1}}})
				return err
			},
			"建立盤點": func(ctx context.Context) error {
				_, err := actions.CreateStocktake(ctx, m.actor, key("count"), actions.StocktakeInput{LocationID: m.location, ProductIDs: slices.Clone(reversed)})
				return err
			},
			"建立採購單": func(ctx context.Context) error {
				_, err := actions.CreatePurchaseOrder(ctx, m.actor, key("purchase"), actions.PurchaseOrderInput{SupplierID: m.supplier, Lines: []actions.PurchaseLineInput{{ProductID: second, Quantity: 1, UnitPrice: &price}, {ProductID: first, Quantity: 1, UnitPrice: &price}}})
				return err
			},
			"修改供應商": func(ctx context.Context) error {
				_, err := actions.UpdateSupplier(ctx, m.actor, m.supplier, actions.SupplierUpdate{Revision: revision, SupplierInput: actions.SupplierInput{Name: "跨功能供應商", TaxID: "12345678", Phone: "02-0000-0000", PaymentTerms: "cod", Status: "active", Products: []actions.SupplierProductInput{{ProductID: second, UnitPrice: 1, LeadDays: &lead}, {ProductID: first, UnitPrice: 1, LeadDays: &lead}}}})
				return err
			},
		}
		var ready, done sync.WaitGroup
		ready.Add(len(work))
		start := make(chan struct{})
		for name, run := range work {
			done.Go(func() {
				var once sync.Once
				defer once.Do(ready.Done)
				if err := db.Transaction(m.ctx, func(tx context.Context) error {
					// 先取得自己的連線再一起開始。
					if _, err := db.Exec(tx, "select 1"); err != nil {
						return err
					}
					once.Do(ready.Done)
					<-start
					return run(tx)
				}); err != nil {
					t.Errorf("第 %d 輪 %s：%v", round, name, err)
				}
			})
		}
		ready.Wait()
		close(start)
		done.Wait()
		revision++
	}
	rows, err := db.Select[struct{ Stock int64 }](m.ctx, "select stock from products where id = any(?::bigint[]) order by id", m.products)
	if err != nil {
		t.Fatal(err)
	}
	// 每輪甲：+3 收貨 −2 退貨 −1 出庫；乙另外 −1 報廢。
	if rows[0].Stock != 500 || rows[1].Stock != 500-rounds {
		t.Fatalf("庫存與單據不符：%+v", rows)
	}
}

// 各種扣庫存單據同時搶最後幾件：成功的合計不可超過庫存，其餘都要明確擋下。
func TestCrossFeatureConcurrentConnectionsNeverGoNegative(t *testing.T) {
	m := newMovementPool(t)
	product := m.products[0]
	if _, err := db.Exec(m.ctx, "update products set stock=5 where id=?", product); err != nil {
		t.Fatal(err)
	}
	errs := make([]error, 9)
	var done sync.WaitGroup
	for i := range errs {
		done.Go(func() {
			key := fmt.Sprintf("last-%d-%s", i, m.tag)
			switch i % 3 {
			case 0:
				_, errs[i] = actions.RegisterScrap(m.ctx, m.actor, key, actions.ScrapInput{ProductID: product, Quantity: 2, Reason: "dropped"})
			case 1:
				_, errs[i] = actions.CreateReturnOrder(m.ctx, m.actor, key, actions.ReturnInput{Kind: "supplier", SupplierID: m.supplier, Lines: []actions.ReturnLineInput{{ProductID: product, Quantity: 2, Reason: "other"}}})
			default:
				_, errs[i] = actions.IssueStock(m.ctx, actions.IssueInput{Lines: []actions.IssueLine{{ProductID: product, Quantity: 2}}})
			}
		})
	}
	done.Wait()
	succeeded := 0
	for i, err := range errs {
		var short *actions.InsufficientStockError
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, actions.ErrScrapInsufficient), errors.Is(err, actions.ErrReturnExceedsStock), errors.As(err, &short):
		default:
			t.Errorf("第 %d 個動作發生非預期錯誤：%v", i, err)
		}
	}
	row, err := db.SelectOne[struct{ Stock int64 }](m.ctx, "select stock from products where id=?", product)
	if err != nil || succeeded != 2 || row.Stock != 1 {
		t.Fatalf("應只成功兩次並剩 1 件：成功 %d、庫存 %d、%v", succeeded, row.Stock, err)
	}
}

// 點收依商品 ID 由小到大鎖商品；建立盤點即使品項順序相反，也必須先等第一個商品，不可先占住後面的商品。
func TestStocktakeCreateConcurrentConnectionsLockProductsInOrder(t *testing.T) {
	m := newMovementPool(t)
	created := make(chan error, 1)
	err := db.Transaction(m.ctx, func(tx context.Context) error {
		if _, err := db.Exec(tx, "select id from products where id=? for update", m.products[0]); err != nil {
			return err
		}
		pid := make(chan int64, 1)
		go func() {
			created <- db.Transaction(m.ctx, func(other context.Context) error {
				row, err := db.SelectOne[struct{ PID int64 }](other, "select pg_backend_pid() as pid")
				if err != nil {
					close(pid)
					return err
				}
				pid <- row.PID
				_, err = actions.CreateStocktake(other, m.actor, "lock-order-"+m.tag, actions.StocktakeInput{LocationID: m.location, ProductIDs: []int64{m.products[1], m.products[0]}})
				return err
			})
		}()
		waiter := <-pid
		for {
			row, err := db.SelectOne[struct{ Waiting bool }](m.ctx, "select exists(select 1 from pg_locks where pid=? and not granted) as waiting", waiter)
			if err != nil {
				return err
			}
			if row.Waiting {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		_, err := db.Exec(tx, "select id from products where id=? for update", m.products[1])
		return err
	})
	if other := <-created; err != nil || other != nil {
		t.Fatalf("建立盤點與點收互相等待：%v / %v", err, other)
	}
}
