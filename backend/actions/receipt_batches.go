package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"app/support/inventory"
	"app/support/permissions"
	orders "app/support/receiptorders"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var ErrOrderClosed = errors.New("單據已收完，不能再新增批次")
var ErrOverReceipt = errors.New("本批數量超過剩餘應到量")
var ErrOrderHasBatches = errors.New("單據已分批收貨，請改用分批收貨")

// ReceiptBatch 是一批收貨的不可修改紀錄；狀態、累計與剩餘都是「這批收完當下」的數字，不隨後續批次改變。
type ReceiptBatch struct {
	ID                int64              `json:"id"`
	Number            string             `json:"number" db:"-"`
	OrderID           int64              `json:"order_id"`
	OrderNumber       string             `json:"order_number"`
	Sequence          int64              `json:"sequence"`
	ReceiptStatus     string             `json:"receipt_status"`
	ReceivedBy        int64              `json:"received_by"`
	ReceivedByName    string             `json:"received_by_name"`
	ReceivedAt        time.Time          `json:"received_at"`
	BatchQuantity     string             `json:"batch_quantity"`
	ExpectedQuantity  string             `json:"expected_quantity"`
	ReceivedQuantity  string             `json:"received_quantity"`
	RemainingQuantity string             `json:"remaining_quantity"`
	Lines             []ReceiptBatchLine `json:"lines" db:"-"`
}
type ReceiptBatchLine struct {
	LineID            int64   `json:"line_id"`
	ProductID         int64   `json:"product_id"`
	SKU               string  `json:"sku"`
	Name              string  `json:"name"`
	ExpectedQuantity  int64   `json:"expected_quantity,string"`
	BatchQuantity     int64   `json:"batch_quantity,string"`
	ReceivedQuantity  int64   `json:"received_quantity,string"`
	RemainingQuantity int64   `json:"remaining_quantity,string"`
	LocationID        *int64  `json:"location_id"`
	LocationCode      string  `json:"location_code"`
	Condition         *string `json:"condition"`
	StockAfter        *int64  `json:"stock_after,string"`
}

// batchLineSelect 列出每批的全部品項；累計只加到該批為止，所以重送與歷史查詢都會得到原結果。
const batchLineSelect = `select b.id as batch_id,l.id as line_id,l.product_id,p.sku,p.name,l.expected_quantity,coalesce(bl.quantity,0) as batch_quantity,t.received as received_quantity,case when b.completed then 0 else greatest(l.expected_quantity-t.received,0) end as remaining_quantity,bl.location_id,coalesce(s.code,'') as location_code,bl.condition,bl.stock_after
 from receipt_order_batches b join receipt_order_lines l on l.order_id=b.order_id join products p on p.id=l.product_id
 left join receipt_order_batch_lines bl on bl.line_id=l.id and bl.batch_id=b.id left join storage_locations s on s.id=bl.location_id
 cross join lateral (select coalesce(sum(x.quantity),0)::bigint as received from receipt_order_batch_lines x join receipt_order_batches y on y.id=x.batch_id where x.line_id=l.id and y.sequence<=b.sequence) t`

func findBatches(ctx context.Context, where string, id int64) ([]ReceiptBatch, error) {
	batches, err := db.Select[ReceiptBatch](ctx, `select b.id,b.order_id,o.number as order_number,b.sequence,case when b.completed then 'received' else 'partial' end as receipt_status,b.user_id as received_by,u.name as received_by_name,b.created_at as received_at,sum(v.batch_quantity)::text as batch_quantity,sum(v.expected_quantity)::text as expected_quantity,sum(v.received_quantity)::text as received_quantity,sum(v.remaining_quantity)::text as remaining_quantity
 from receipt_order_batches b join receipt_orders o on o.id=b.order_id join users u on u.id=b.user_id join (`+batchLineSelect+` where `+where+`) v on v.batch_id=b.id
 group by b.id,o.number,u.name order by b.sequence`, id)
	if err != nil {
		return nil, err
	}
	rows, err := db.Select[struct {
		BatchID int64
		ReceiptBatchLine
	}](ctx, batchLineSelect+" where "+where+" order by b.sequence,l.product_id", id)
	if err != nil {
		return nil, err
	}
	byBatch := map[int64][]ReceiptBatchLine{}
	for _, row := range rows {
		byBatch[row.BatchID] = append(byBatch[row.BatchID], row.ReceiptBatchLine)
	}
	for i := range batches {
		batches[i].Number = orders.BatchNumber(batches[i].ReceivedAt, batches[i].ID)
		batches[i].Lines = byBatch[batches[i].ID]
	}
	return batches, nil
}

func findBatch(ctx context.Context, id int64) (ReceiptBatch, error) {
	batches, err := findBatches(ctx, "b.id=?", id)
	if err != nil {
		return ReceiptBatch{}, err
	}
	if len(batches) == 0 {
		return ReceiptBatch{}, ErrOrderNotFound
	}
	return batches[0], nil
}

func ReceiptBatches(ctx context.Context, order int64) ([]ReceiptBatch, error) {
	found, err := db.Select[struct{ ID int64 }](ctx, "select id from receipt_orders where id=?", order)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, ErrOrderNotFound
	}
	batches, err := findBatches(ctx, "b.order_id=?", order)
	if batches == nil {
		batches = []ReceiptBatch{}
	}
	return batches, err
}

// ReceiveBatch 點收一批到貨。上鎖順序與整張點收相同：冪等鍵 → 單據 → 依商品識別碼排序的商品。
func ReceiveBatch(ctx context.Context, actor, id int64, key string, input ReceiveInput) (ReceiptBatch, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (ReceiptBatch, error) {
		if err := requirePermission(ctx, actor, permissions.Receipts, permissions.Edit, ErrReceiptForbidden); err != nil {
			return ReceiptBatch{}, err
		}
		if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
			return ReceiptBatch{}, ErrReceiptKey
		}
		byID, err := receivedByLine(input, 1)
		if err != nil {
			return ReceiptBatch{}, err
		}
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?,0))", fmt.Sprintf("batch:%d:%s", actor, key)); err != nil {
			return ReceiptBatch{}, err
		}
		prior, err := db.Select[struct{ ID int64 }](ctx, "select id from receipt_order_batches where user_id=? and idempotency_key=?", actor, key)
		if err != nil {
			return ReceiptBatch{}, err
		}
		if len(prior) > 0 {
			batch, err := findBatch(ctx, prior[0].ID)
			if err != nil {
				return ReceiptBatch{}, err
			}
			if batch.OrderID != id || !sameBatch(batch, byID) {
				return ReceiptBatch{}, ErrReceiptConflict
			}
			return batch, nil
		}
		order, err := lockOrder(ctx, id)
		if err != nil {
			return ReceiptBatch{}, err
		}
		matched, completed, over := 0, true, false
		for _, line := range order.Lines {
			remaining := line.RemainingQuantity
			if received, ok := byID[line.ID]; ok {
				matched++
				remaining -= *received.ReceivedQuantity
			}
			over = over || remaining < 0
			completed = completed && remaining == 0
		}
		if matched != len(byID) {
			return ReceiptBatch{}, ErrOrderInput
		}
		if order.Status == "received" {
			return ReceiptBatch{}, ErrOrderClosed
		}
		if over {
			return ReceiptBatch{}, ErrOverReceipt
		}
		batch, err := recordBatch(ctx, actor, order, &key, completed, byID)
		if err != nil {
			return ReceiptBatch{}, err
		}
		return findBatch(ctx, batch)
	})
}

func sameBatch(batch ReceiptBatch, byID map[int64]ReceivedLine) bool {
	matched := 0
	for _, line := range batch.Lines {
		if line.LocationID == nil {
			continue
		}
		received, ok := byID[line.LineID]
		if !ok || line.BatchQuantity != *received.ReceivedQuantity || *line.LocationID != received.LocationID || *line.Condition != received.Condition {
			return false
		}
		matched++
	}
	return matched == len(byID)
}

func receivedByLine(input ReceiveInput, minimum int64) (map[int64]ReceivedLine, error) {
	if len(input.Lines) < 1 || len(input.Lines) > 50 {
		return nil, ErrOrderInput
	}
	byID := map[int64]ReceivedLine{}
	for _, line := range input.Lines {
		if line.ReceivedQuantity == nil || *line.ReceivedQuantity < minimum || *line.ReceivedQuantity > inventory.MaxReceiptQuantity || line.LocationID < 1 || (line.Condition != "good" && line.Condition != "box_damaged" && line.Condition != "item_damaged") {
			return nil, ErrOrderInput
		}
		if _, ok := byID[line.LineID]; ok {
			return nil, ErrOrderInput
		}
		byID[line.LineID] = line
	}
	return byID, nil
}

func lockOrder(ctx context.Context, id int64) (Order, error) {
	locked, err := db.Select[struct{ ID int64 }](ctx, "select id from receipt_orders where id=? for update", id)
	if err != nil {
		return Order{}, err
	}
	if len(locked) == 0 {
		return Order{}, ErrOrderNotFound
	}
	return FindOrder(ctx, id)
}

// recordBatch 在呼叫端交易內寫入批次、庫存、流水與累計；呼叫前必須已鎖定單據並完成檢查。
// key 為 nil 代表整張一次點收，沒有自己的冪等鍵。
func recordBatch(ctx context.Context, actor int64, order Order, key *string, completed bool, byID map[int64]ReceivedLine) (int64, error) {
	now := date.Now(ctx)
	batch, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into receipt_order_batches(order_id,sequence,completed,user_id,idempotency_key,created_at) values (?,(select coalesce(max(sequence),0)+1 from receipt_order_batches where order_id=?),?,?,?,?) returning id", order.ID, order.ID, completed, actor, key, now)
	if err != nil {
		return 0, err
	}
	// FindOrder 已依商品識別碼排序；依此順序鎖商品，不受送出順序影響，避免死結。
	for _, line := range order.Lines {
		received, ok := byID[line.ID]
		if !ok {
			continue
		}
		locations, err := db.Select[struct{ ID int64 }](ctx, "select id from storage_locations where id=?", received.LocationID)
		if err != nil {
			return 0, err
		}
		if len(locations) == 0 {
			return 0, ErrOrderNotFound
		}
		product, err := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=? for update", line.ProductID)
		if err != nil {
			return 0, err
		}
		after, quantity := product.Stock, *received.ReceivedQuantity
		if received.Condition != "item_damaged" && quantity > 0 {
			after, err = inventory.StockAfterReceipt(product.Stock, quantity)
			if err != nil {
				return 0, err
			}
			if _, err = db.Exec(ctx, "update products set stock=?,updated_at=? where id=?", after, now, line.ProductID); err != nil {
				return 0, err
			}
			ledger := fmt.Sprintf("order:%d:%d", order.ID, line.ID)
			if key != nil {
				ledger = fmt.Sprintf("batch:%d:%d", batch.ID, line.ID)
			}
			if _, err = db.Exec(ctx, "insert into stock_receipts(user_id,product_id,quantity,stock_after,idempotency_key,receipt_order_id,created_at) values (?,?,?,?,?,?,?)", actor, line.ProductID, quantity, after, ledger, order.ID, now); err != nil {
				return 0, err
			}
		}
		if _, err = db.Exec(ctx, "insert into receipt_order_batch_lines(batch_id,line_id,quantity,location_id,condition,stock_after) values (?,?,?,?,?,?)", batch.ID, line.ID, quantity, received.LocationID, received.Condition, after); err != nil {
			return 0, err
		}
		if _, err = db.Exec(ctx, "update receipt_order_lines set received_quantity=coalesce(received_quantity,0)+?,location_id=?,condition=?,stock_after=? where id=?", quantity, received.LocationID, received.Condition, after, line.ID); err != nil {
			return 0, err
		}
	}
	if completed {
		if _, err = db.Exec(ctx, "update receipt_orders set status='received',received_by=?,received_at=? where id=?", actor, now, order.ID); err != nil {
			return 0, err
		}
	}
	return batch.ID, nil
}
