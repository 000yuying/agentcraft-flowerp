package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"app/support/inventory"
	"app/support/permissions"
	rules "app/support/returnorders"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var ErrReturnInput = errors.New("請檢查退貨單與品項資料")
var ErrReturnNotFound = errors.New("找不到退貨單或指定資料")
var ErrReturnExceedsStock = errors.New("退貨數量不能超過現有庫存")
var ErrReturnExceedsOriginal = errors.New("退貨數量不能超過原進貨單已點收數量")
var ErrReturnLateReason = errors.New("超過鑑賞期的退回必須填寫原因")

type ReturnInput struct {
	Kind              string            `json:"kind"`
	SupplierID        int64             `json:"supplier_id"`
	ReceiptOrderID    *int64            `json:"receipt_order_id"`
	CustomerName      string            `json:"customer_name"`
	OriginalReference string            `json:"original_reference"`
	OriginalShippedOn string            `json:"original_shipped_on"`
	LateRefundReason  string            `json:"late_refund_reason"`
	PickupMethod      string            `json:"pickup_method"`
	Note              string            `json:"note"`
	Lines             []ReturnLineInput `json:"lines"`
}
type ReturnLineInput struct {
	ProductID  int64  `json:"product_id"`
	Quantity   int64  `json:"quantity"`
	Reason     string `json:"reason"`
	LocationID *int64 `json:"location_id"`
	Amount     int64  `json:"amount"`
}
type ReturnOrder struct {
	ID                 int64             `json:"id"`
	Number             string            `json:"number"`
	Kind               string            `json:"kind"`
	SupplierID         *int64            `json:"supplier_id"`
	SupplierName       string            `json:"supplier_name"`
	ReceiptOrderID     *int64            `json:"receipt_order_id"`
	ReceiptOrderNumber string            `json:"receipt_order_number"`
	CustomerName       string            `json:"customer_name"`
	OriginalReference  string            `json:"original_reference"`
	OriginalShippedOn  *string           `json:"original_shipped_on"`
	OverTrialPeriod    bool              `json:"over_trial_period"`
	LateRefundReason   string            `json:"late_refund_reason"`
	PickupMethod       string            `json:"pickup_method"`
	Note               string            `json:"note"`
	CreatedAt          time.Time         `json:"created_at"`
	LineCount          int64             `json:"line_count"`
	TotalQuantity      string            `json:"total_quantity"`
	TotalAmount        string            `json:"total_amount"`
	Lines              []ReturnOrderLine `json:"lines,omitempty"`
}
type ReturnOrderLine struct {
	ID           int64  `json:"id"`
	ProductID    int64  `json:"product_id"`
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Quantity     int64  `json:"quantity,string"`
	Reason       string `json:"reason"`
	Disposition  string `json:"disposition"`
	LocationID   *int64 `json:"location_id"`
	LocationCode string `json:"location_code"`
	Amount       int64  `json:"amount,string"`
	StockDelta   int64  `json:"stock_delta,string"`
	StockAfter   int64  `json:"stock_after,string"`
}

const ReturnOrderSelect = `select r.id,r.number,r.kind,r.supplier_id,coalesce(s.name,'') as supplier_name,r.receipt_order_id,coalesce(o.number,'') as receipt_order_number,r.customer_name,r.original_reference,to_char(r.original_shipped_on,'YYYY-MM-DD') as original_shipped_on,r.over_trial_period,r.late_refund_reason,r.pickup_method,r.note,r.created_at,(select count(*) from return_order_lines where order_id=r.id) as line_count,(select coalesce(sum(quantity),0)::text from return_order_lines where order_id=r.id) as total_quantity,(select coalesce(sum(amount),0)::text from return_order_lines where order_id=r.id) as total_amount from return_orders r left join suppliers s on s.id=r.supplier_id left join receipt_orders o on o.id=r.receipt_order_id`

func FindReturnOrder(ctx context.Context, id int64) (ReturnOrder, error) {
	rows, err := db.Select[ReturnOrder](ctx, ReturnOrderSelect+" where r.id=?", id)
	if err != nil {
		return ReturnOrder{}, err
	}
	if len(rows) == 0 {
		return ReturnOrder{}, ErrReturnNotFound
	}
	order := rows[0]
	order.Lines, err = db.Select[ReturnOrderLine](ctx, `select l.id,l.product_id,p.sku,p.name,l.quantity,l.reason,l.disposition,l.location_id,coalesce(s.code,'') as location_code,l.amount,l.stock_delta,l.stock_after from return_order_lines l join products p on p.id=l.product_id left join storage_locations s on s.id=l.location_id where l.order_id=? order by l.product_id`, id)
	return order, err
}

func validateReturnInput(input *ReturnInput) (shipped *time.Time, err error) {
	if input.Kind != rules.KindSupplier && input.Kind != rules.KindCustomer {
		return nil, ErrReturnInput
	}
	for _, text := range []struct {
		value string
		limit int
	}{{input.CustomerName, 100}, {input.OriginalReference, 64}, {input.LateRefundReason, 500}, {input.PickupMethod, 100}, {input.Note, 500}} {
		if utf8.RuneCountInString(text.value) > text.limit {
			return nil, ErrReturnInput
		}
	}
	if len(input.Lines) < 1 || len(input.Lines) > 50 {
		return nil, ErrReturnInput
	}
	if input.Kind == rules.KindSupplier {
		if input.SupplierID < 1 || (input.ReceiptOrderID != nil && *input.ReceiptOrderID < 1) || input.CustomerName != "" || input.OriginalShippedOn != "" || input.LateRefundReason != "" {
			return nil, ErrReturnInput
		}
	} else {
		if input.SupplierID != 0 || input.ReceiptOrderID != nil || strings.TrimSpace(input.CustomerName) == "" {
			return nil, ErrReturnInput
		}
		if input.OriginalShippedOn != "" {
			parsed, parseErr := time.Parse("2006-01-02", input.OriginalShippedOn)
			if parseErr != nil || parsed.Year() < 1 {
				return nil, ErrReturnInput
			}
			shipped = &parsed
		}
	}
	sort.Slice(input.Lines, func(i, j int) bool { return input.Lines[i].ProductID < input.Lines[j].ProductID })
	for i, line := range input.Lines {
		disposition, ok := rules.Disposition(input.Kind, line.Reason)
		if line.ProductID < 1 || line.Quantity < 1 || line.Quantity > inventory.MaxReceiptQuantity || !ok || line.Amount < 0 || line.Amount > rules.MaxAmount || (i > 0 && input.Lines[i-1].ProductID == line.ProductID) {
			return nil, ErrReturnInput
		}
		if line.LocationID != nil && *line.LocationID < 1 {
			return nil, ErrReturnInput
		}
		if disposition == rules.DispositionRestock && line.LocationID == nil {
			return nil, ErrReturnInput
		}
	}
	return shipped, nil
}

func CreateReturnOrder(ctx context.Context, actor int64, key string, input ReturnInput) (ReturnOrder, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (ReturnOrder, error) {
		if err := requirePermission(ctx, actor, permissions.Returns, permissions.Edit, ErrReceiptForbidden); err != nil {
			return ReturnOrder{}, err
		}
		if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
			return ReturnOrder{}, ErrReceiptKey
		}
		shipped, err := validateReturnInput(&input)
		if err != nil {
			return ReturnOrder{}, err
		}
		body, err := json.Marshal(input)
		if err != nil {
			return ReturnOrder{}, err
		}
		sum := sha256.Sum256(body)
		hash := hex.EncodeToString(sum[:])
		if _, err = db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?,0))", fmt.Sprintf("return:%d:%s", actor, key)); err != nil {
			return ReturnOrder{}, err
		}
		prior, err := db.Select[struct {
			ID   int64
			Hash string
		}](ctx, "select id,request_hash as hash from return_orders where user_id=? and idempotency_key=?", actor, key)
		if err != nil {
			return ReturnOrder{}, err
		}
		if len(prior) > 0 {
			if prior[0].Hash != hash {
				return ReturnOrder{}, ErrReceiptConflict
			}
			return FindReturnOrder(ctx, prior[0].ID)
		}
		now := date.Now(ctx)
		overTrial := shipped != nil && rules.OverTrialPeriod(*shipped, now)
		if overTrial && strings.TrimSpace(input.LateRefundReason) == "" {
			return ReturnOrder{}, ErrReturnLateReason
		}
		var unstocked map[int64]int64
		if input.Kind == rules.KindSupplier {
			if unstocked, err = checkSupplierReturn(ctx, input); err != nil {
				return ReturnOrder{}, err
			}
		}
		row, err := db.SelectOne[struct{ ID int64 }](ctx, `insert into return_orders(number,kind,user_id,supplier_id,receipt_order_id,customer_name,original_reference,original_shipped_on,over_trial_period,late_refund_reason,pickup_method,note,idempotency_key,request_hash,created_at) values (?,?,?,nullif(?,0),?,?,?,?,?,?,?,?,?,?,?) returning id`,
			fmt.Sprintf("draft:%x", sha256.Sum224([]byte(fmt.Sprint(actor)+":"+key))), input.Kind, actor, input.SupplierID, input.ReceiptOrderID, input.CustomerName, input.OriginalReference, shipped, overTrial, input.LateRefundReason, input.PickupMethod, input.Note, key, hash, now)
		if err != nil {
			return ReturnOrder{}, err
		}
		if _, err = db.Exec(ctx, "update return_orders set number=? where id=?", rules.Number(input.Kind, now, row.ID), row.ID); err != nil {
			return ReturnOrder{}, err
		}
		for _, line := range input.Lines {
			disposition, _ := rules.Disposition(input.Kind, line.Reason)
			direct := min(unstocked[line.ProductID], line.Quantity)
			if direct == line.Quantity {
				disposition = rules.DispositionDirect
			}
			if err = applyReturnLine(ctx, row.ID, disposition, line, direct, now); err != nil {
				return ReturnOrder{}, err
			}
		}
		return FindReturnOrder(ctx, row.ID)
	})
}

// checkSupplierReturn 確認供應商存在，並在指定原進貨單時核對供應商相符、品項屬於該單，
// 且多送以外的累計退貨量不超過原單已點收數量；多送不在點收數量內，不佔也不受這個額度限制。
// 回傳各商品這次不扣庫存的件數上限：分批點收時每批品況可以不同，損壞的那幾批沒有加入可用庫存，
// 退回這些時不可扣庫存。外箱破損的貨有入帳，所以這個原因先算有入帳的件數，其他原因先算損壞件數。
// 先鎖住進貨單避免並行重複退貨。
func checkSupplierReturn(ctx context.Context, input ReturnInput) (map[int64]int64, error) {
	supplier, err := db.Select[struct{ ID int64 }](ctx, "select id from suppliers where id=?", input.SupplierID)
	if err != nil {
		return nil, err
	}
	if len(supplier) == 0 {
		return nil, ErrReturnNotFound
	}
	if input.ReceiptOrderID == nil {
		return nil, nil
	}
	order, err := db.Select[struct {
		SupplierID int64
		Status     string
	}](ctx, "select supplier_id,status from receipt_orders where id=? for update", *input.ReceiptOrderID)
	if err != nil {
		return nil, err
	}
	if len(order) == 0 {
		return nil, ErrReturnNotFound
	}
	if order[0].SupplierID != input.SupplierID || order[0].Status != "received" {
		return nil, ErrReturnInput
	}
	unstocked := map[int64]int64{}
	for _, line := range input.Lines {
		original, err := db.Select[struct {
			Received int64
			Damaged  int64
		}](ctx, "select coalesce(l.received_quantity,0) as received,(select coalesce(sum(b.quantity),0) from receipt_order_batch_lines b where b.line_id=l.id and b.condition='item_damaged')::bigint as damaged from receipt_order_lines l where l.order_id=? and l.product_id=?", *input.ReceiptOrderID, line.ProductID)
		if err != nil {
			return nil, err
		}
		if len(original) == 0 {
			return nil, ErrReturnInput
		}
		if disposition, _ := rules.Disposition(input.Kind, line.Reason); disposition != rules.DispositionDeducted {
			continue
		}
		returned, err := db.SelectOne[struct {
			Quantity int64
			Direct   int64
		}](ctx, "select coalesce(sum(l.quantity),0)::bigint as quantity,coalesce(sum(l.quantity+l.stock_delta),0)::bigint as direct from return_order_lines l join return_orders r on r.id=l.order_id where r.receipt_order_id=? and l.product_id=? and l.reason<>'oversent'", *input.ReceiptOrderID, line.ProductID)
		if err != nil {
			return nil, err
		}
		if returned.Quantity+line.Quantity > original[0].Received {
			return nil, ErrReturnExceedsOriginal
		}
		direct := max(0, original[0].Damaged-returned.Direct)
		if line.Reason == "box_damaged" {
			stocked := original[0].Received - original[0].Damaged - (returned.Quantity - returned.Direct)
			direct = max(0, line.Quantity-max(0, stocked))
		}
		unstocked[line.ProductID] = direct
	}
	return unstocked, nil
}

func applyReturnLine(ctx context.Context, orderID int64, disposition string, line ReturnLineInput, direct int64, now time.Time) error {
	if line.LocationID != nil {
		location, err := db.Select[struct{ ID int64 }](ctx, "select id from storage_locations where id=?", *line.LocationID)
		if err != nil {
			return err
		}
		if len(location) == 0 {
			return ErrReturnNotFound
		}
	}
	product, err := db.Select[struct{ Stock int64 }](ctx, "select stock from products where id=? for update", line.ProductID)
	if err != nil {
		return err
	}
	if len(product) == 0 {
		return ErrReturnNotFound
	}
	stock, after := product[0].Stock, product[0].Stock
	var delta int64
	switch disposition {
	case rules.DispositionDeducted:
		delta = direct - line.Quantity
		if -delta > stock {
			return ErrReturnExceedsStock
		}
	case rules.DispositionRestock:
		if after, err = inventory.StockAfterReceipt(stock, line.Quantity); err != nil {
			return err
		}
		delta = line.Quantity
	}
	if delta != 0 {
		after = stock + delta
		if _, err = db.Exec(ctx, "update products set stock=?,updated_at=? where id=?", after, now, line.ProductID); err != nil {
			return err
		}
	}
	_, err = db.Exec(ctx, "insert into return_order_lines(order_id,product_id,quantity,reason,disposition,location_id,amount,stock_delta,stock_after) values (?,?,?,?,?,?,?,?,?)", orderID, line.ProductID, line.Quantity, line.Reason, disposition, line.LocationID, line.Amount, delta, after)
	return err
}
