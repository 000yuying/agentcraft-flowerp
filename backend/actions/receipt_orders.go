package actions

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"app/support/inventory"
	orders "app/support/receiptorders"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var ErrOrderInput = errors.New("請檢查單據與品項資料")
var ErrOrderNotFound = errors.New("找不到單據或指定資料")
var ErrOrderAmbiguous = errors.New("供應商單號對應多張單據，請改用入庫單號")

type OrderInput struct {
	SupplierID        int64          `json:"supplier_id"`
	SupplierReference string         `json:"supplier_reference"`
	Note              string         `json:"note"`
	Lines             []ExpectedLine `json:"lines"`
}
type ExpectedLine struct {
	ProductID        int64 `json:"product_id"`
	ExpectedQuantity int64 `json:"expected_quantity"`
}
type ReceiveInput struct {
	Lines []ReceivedLine `json:"lines"`
}
type ReceivedLine struct {
	LineID           int64  `json:"line_id"`
	ReceivedQuantity *int64 `json:"received_quantity"`
	LocationID       int64  `json:"location_id"`
	Condition        string `json:"condition"`
}
type Order struct {
	ID                int64       `json:"id"`
	Number            string      `json:"number"`
	SupplierID        int64       `json:"supplier_id"`
	SupplierName      string      `json:"supplier_name"`
	SupplierReference string      `json:"supplier_reference"`
	Note              string      `json:"note"`
	Status            string      `json:"status"`
	CreatedAt         time.Time   `json:"created_at"`
	ReceivedAt        *time.Time  `json:"received_at"`
	LineCount         int64       `json:"line_count"`
	ExpectedQuantity  string      `json:"expected_quantity"`
	ReceivedQuantity  string      `json:"received_quantity"`
	Lines             []OrderLine `json:"lines,omitempty"`
}
type OrderLine struct {
	ID               int64   `json:"id"`
	ProductID        int64   `json:"product_id"`
	SKU              string  `json:"sku"`
	Name             string  `json:"name"`
	Stock            int64   `json:"stock,string"`
	ExpectedQuantity int64   `json:"expected_quantity,string"`
	ReceivedQuantity *int64  `json:"received_quantity,string"`
	LocationID       *int64  `json:"location_id"`
	LocationCode     string  `json:"location_code"`
	Condition        *string `json:"condition"`
	StockAfter       *int64  `json:"stock_after,string"`
}

const OrderSelect = `select o.id,o.number,o.supplier_id,s.name as supplier_name,coalesce(o.supplier_reference,'') as supplier_reference,o.note,o.status,o.created_at,o.received_at,(select count(*) from receipt_order_lines where order_id=o.id) as line_count,(select coalesce(sum(expected_quantity),0)::text from receipt_order_lines where order_id=o.id) as expected_quantity,(select coalesce(sum(received_quantity),0)::text from receipt_order_lines where order_id=o.id) as received_quantity from receipt_orders o join suppliers s on s.id=o.supplier_id`

func FindOrder(ctx context.Context, id int64) (Order, error) {
	rows, err := db.Select[Order](ctx, OrderSelect+" where o.id=?", id)
	if err != nil {
		return Order{}, err
	}
	if len(rows) == 0 {
		return Order{}, ErrOrderNotFound
	}
	order := rows[0]
	order.Lines, err = db.Select[OrderLine](ctx, `select l.id,l.product_id,p.sku,p.name,p.stock,l.expected_quantity,l.received_quantity,l.location_id,coalesce(s.code,'') as location_code,l.condition,l.stock_after from receipt_order_lines l join products p on p.id=l.product_id left join storage_locations s on s.id=l.location_id where l.order_id=? order by l.product_id`, id)
	return order, err
}
func LookupOrder(ctx context.Context, code string) (Order, error) {
	rows, err := db.Select[struct{ ID int64 }](ctx, "select id from receipt_orders where number=? or supplier_reference=? order by id limit 2", code, code)
	if err != nil {
		return Order{}, err
	}
	if len(rows) == 0 {
		return Order{}, ErrOrderNotFound
	}
	if len(rows) > 1 {
		return Order{}, ErrOrderAmbiguous
	}
	return FindOrder(ctx, rows[0].ID)
}
func orderOperator(ctx context.Context, actor int64) error {
	user, err := db.SelectOne[struct{ Role string }](ctx, "select inventory_role as role from users where id=?", actor)
	if err != nil {
		return err
	}
	if user.Role != "operator" {
		return ErrReceiptForbidden
	}
	return nil
}
func CreateReceiptOrder(ctx context.Context, actor int64, key string, input OrderInput) (Order, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Order, error) {
		if err := orderOperator(ctx, actor); err != nil {
			return Order{}, err
		}
		if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
			return Order{}, ErrReceiptKey
		}
		if input.SupplierID < 1 || utf8.RuneCountInString(input.SupplierReference) > 64 || utf8.RuneCountInString(input.Note) > 500 || len(input.Lines) < 1 || len(input.Lines) > 50 {
			return Order{}, ErrOrderInput
		}
		sort.Slice(input.Lines, func(i, j int) bool { return input.Lines[i].ProductID < input.Lines[j].ProductID })
		for i, line := range input.Lines {
			if line.ProductID < 1 || line.ExpectedQuantity < 1 || line.ExpectedQuantity > inventory.MaxReceiptQuantity || (i > 0 && input.Lines[i-1].ProductID == line.ProductID) {
				return Order{}, ErrOrderInput
			}
		}
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?,0))", fmt.Sprintf("order:%d:%s", actor, key)); err != nil {
			return Order{}, err
		}
		prior, err := db.Select[struct{ ID int64 }](ctx, "select id from receipt_orders where user_id=? and idempotency_key=?", actor, key)
		if err != nil {
			return Order{}, err
		}
		if len(prior) > 0 {
			o, err := FindOrder(ctx, prior[0].ID)
			if err != nil {
				return o, err
			}
			expected := make([]ExpectedLine, len(o.Lines))
			for i, l := range o.Lines {
				expected[i] = ExpectedLine{l.ProductID, l.ExpectedQuantity}
			}
			if o.SupplierID != input.SupplierID || o.SupplierReference != input.SupplierReference || o.Note != input.Note || !reflect.DeepEqual(expected, input.Lines) {
				return Order{}, ErrReceiptConflict
			}
			return o, nil
		}
		supplier, err := db.Select[struct{ ID int64 }](ctx, "select id from suppliers where id=?", input.SupplierID)
		if err != nil {
			return Order{}, err
		}
		if len(supplier) == 0 {
			return Order{}, ErrOrderNotFound
		}
		for _, line := range input.Lines {
			p, err := db.Select[struct{ ID int64 }](ctx, "select id from products where id=?", line.ProductID)
			if err != nil {
				return Order{}, err
			}
			if len(p) == 0 {
				return Order{}, ErrOrderNotFound
			}
		}
		now := date.Now(ctx)
		row, err := db.SelectOne[struct{ ID int64 }](ctx, `insert into receipt_orders(number,supplier_id,supplier_reference,note,user_id,idempotency_key,created_at) values (?,?,nullif(?,''),?,?,?,?) returning id`, fmt.Sprintf("draft:%x", sha256.Sum224([]byte(fmt.Sprint(actor)+":"+key))), input.SupplierID, input.SupplierReference, input.Note, actor, key, now)
		if err != nil {
			return Order{}, err
		}
		if _, err = db.Exec(ctx, "update receipt_orders set number=? where id=?", orders.Number(now, row.ID), row.ID); err != nil {
			return Order{}, err
		}
		for _, line := range input.Lines {
			if _, err = db.Exec(ctx, "insert into receipt_order_lines(order_id,product_id,expected_quantity) values (?,?,?)", row.ID, line.ProductID, line.ExpectedQuantity); err != nil {
				return Order{}, err
			}
		}
		return FindOrder(ctx, row.ID)
	})
}
func ReceiveReceiptOrder(ctx context.Context, actor, id int64, input ReceiveInput) (Order, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Order, error) {
		if err := orderOperator(ctx, actor); err != nil {
			return Order{}, err
		}
		locked, err := db.Select[struct{ ID int64 }](ctx, "select id from receipt_orders where id=? for update", id)
		if err != nil {
			return Order{}, err
		}
		if len(locked) == 0 {
			return Order{}, ErrOrderNotFound
		}
		order, err := FindOrder(ctx, id)
		if err != nil {
			return Order{}, err
		}
		if len(input.Lines) != len(order.Lines) {
			return Order{}, ErrOrderInput
		}
		byID := map[int64]ReceivedLine{}
		for _, line := range input.Lines {
			if line.ReceivedQuantity == nil || *line.ReceivedQuantity < 0 || *line.ReceivedQuantity > inventory.MaxReceiptQuantity || line.LocationID < 1 || (line.Condition != "good" && line.Condition != "box_damaged" && line.Condition != "item_damaged") {
				return Order{}, ErrOrderInput
			}
			if _, ok := byID[line.LineID]; ok {
				return Order{}, ErrOrderInput
			}
			byID[line.LineID] = line
		}
		for _, line := range order.Lines {
			received, ok := byID[line.ID]
			if !ok {
				return Order{}, ErrOrderInput
			}
			if order.Status == "received" {
				if line.ReceivedQuantity == nil || *line.ReceivedQuantity != *received.ReceivedQuantity || line.LocationID == nil || *line.LocationID != received.LocationID || line.Condition == nil || *line.Condition != received.Condition {
					return Order{}, ErrReceiptConflict
				}
			}
		}
		if order.Status == "received" {
			return order, nil
		}
		for _, line := range order.Lines {
			received := byID[line.ID]
			locations, err := db.Select[struct{ ID int64 }](ctx, "select id from storage_locations where id=?", received.LocationID)
			if err != nil {
				return Order{}, err
			}
			if len(locations) == 0 {
				return Order{}, ErrOrderNotFound
			}
			product, err := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=? for update", line.ProductID)
			if err != nil {
				return Order{}, err
			}
			after := product.Stock
			if received.Condition != "item_damaged" && *received.ReceivedQuantity > 0 {
				after, err = inventory.StockAfterReceipt(product.Stock, *received.ReceivedQuantity)
				if err != nil {
					return Order{}, err
				}
				if _, err = db.Exec(ctx, "update products set stock=?,updated_at=? where id=?", after, date.Now(ctx), line.ProductID); err != nil {
					return Order{}, err
				}
				if _, err = db.Exec(ctx, "insert into stock_receipts(user_id,product_id,quantity,stock_after,idempotency_key,receipt_order_id,created_at) values (?,?,?,?,?,?,?)", actor, line.ProductID, *received.ReceivedQuantity, after, fmt.Sprintf("order:%d:%d", id, line.ID), id, date.Now(ctx)); err != nil {
					return Order{}, err
				}
			}
			if _, err = db.Exec(ctx, "update receipt_order_lines set received_quantity=?,location_id=?,condition=?,stock_after=? where id=?", *received.ReceivedQuantity, received.LocationID, received.Condition, after, line.ID); err != nil {
				return Order{}, err
			}
		}
		if _, err = db.Exec(ctx, "update receipt_orders set status='received',received_by=?,received_at=? where id=?", actor, date.Now(ctx), id); err != nil {
			return Order{}, err
		}
		return FindOrder(ctx, id)
	})
}
