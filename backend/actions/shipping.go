package actions

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"app/support/inventory"
	orders "app/support/receiptorders"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

// 出貨單與揀貨單只記錄作業狀態與列印資料，不扣庫存；扣帳時點尚待決定（見 docs/ai/ERP-S033.md）。

var ErrShippingForbidden = errors.New("此帳號只能檢視")
var ErrShippingInput = errors.New("請檢查出貨單與品項資料")
var ErrShippingNotFound = errors.New("找不到單據或指定資料")
var ErrShippingState = errors.New("出貨單狀態不符，請重新整理後再試")

// MaxShippingBatch 是單一出貨單的品項上限，也是一次合併揀貨或列印的出貨單上限。
const MaxShippingBatch = 50

type ShippingInput struct {
	Lines []ShippingInputLine `json:"lines"`
}
type ShippingInputLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}
type ShippingBatch struct {
	OrderIDs []int64 `json:"order_ids"`
}
type ShippingOrder struct {
	ID             int64          `json:"id"`
	Number         string         `json:"number"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	PrintedAt      *time.Time     `json:"printed_at"`
	PickListID     *int64         `json:"pick_list_id"`
	PickListNumber *string        `json:"pick_list_number"`
	LineCount      int64          `json:"line_count"`
	Quantity       int64          `json:"quantity,string"`
	Lines          []ShippingLine `json:"lines"`
}
type ShippingLine struct {
	ID           int64   `json:"id"`
	OrderID      int64   `json:"order_id"`
	OrderNumber  string  `json:"order_number"`
	ProductID    int64   `json:"product_id"`
	SKU          string  `json:"sku"`
	Name         string  `json:"name"`
	Quantity     int64   `json:"quantity,string"`
	LocationCode *string `json:"location_code"`
	Zone         *string `json:"zone"`
}
type PickList struct {
	ID              int64          `json:"id"`
	Number          string         `json:"number"`
	Status          string         `json:"status"`
	CreatedAt       time.Time      `json:"created_at"`
	CreatedByName   string         `json:"created_by_name"`
	CompletedAt     *time.Time     `json:"completed_at"`
	CompletedByName *string        `json:"completed_by_name"`
	OrderCount      int64          `json:"order_count"`
	LineCount       int64          `json:"line_count"`
	Quantity        int64          `json:"quantity,string"`
	Lines           []ShippingLine `json:"lines"`
}

const ShippingSelect = `select o.id,o.number,o.status,o.created_at,o.printed_at,o.pick_list_id,p.number as pick_list_number,(select count(*) from shipping_order_lines where order_id=o.id) as line_count,(select coalesce(sum(quantity),0)::bigint from shipping_order_lines where order_id=o.id) as quantity from shipping_orders o left join pick_lists p on p.id=o.pick_list_id`

// 尚未排入揀貨單的品項顯示最近一次點收入庫的儲位；排入後固定為建立揀貨單當下的儲位。
const latestLocation = `(select r.location_id from receipt_order_lines r join receipt_orders ro on ro.id=r.order_id where r.product_id=l.product_id and ro.status='received' and r.received_quantity>0 and r.condition<>'item_damaged' order by ro.received_at desc,r.id desc limit 1)`

const shippingLineSelect = `select l.id,l.order_id,o.number as order_number,l.product_id,p.sku,p.name,l.quantity,s.code as location_code,s.zone from shipping_order_lines l join shipping_orders o on o.id=l.order_id join products p on p.id=l.product_id left join storage_locations s on s.id=case when o.pick_list_id is null then ` + latestLocation + ` else l.location_id end`

// 揀貨順序：儲位代碼由小到大，沒有儲位資料的排最後。
const pickOrder = ` order by s.code nulls last,p.sku,o.id`

// ShippingLines 依傳入的出貨單補上品項，品項依揀貨順序排列。
func ShippingLines(ctx context.Context, list []ShippingOrder) error {
	if len(list) == 0 {
		return nil
	}
	index := map[int64]int{}
	args := make([]any, len(list))
	for i := range list {
		list[i].Lines = []ShippingLine{}
		index[list[i].ID] = i
		args[i] = list[i].ID
	}
	lines, err := db.Select[ShippingLine](ctx, shippingLineSelect+" where o.id in ("+placeholders(len(args))+")"+pickOrder, args...)
	if err != nil {
		return err
	}
	for _, line := range lines {
		i := index[line.OrderID]
		list[i].Lines = append(list[i].Lines, line)
	}
	return nil
}

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

func FindShippingOrder(ctx context.Context, id int64) (ShippingOrder, error) {
	rows, err := db.Select[ShippingOrder](ctx, ShippingSelect+" where o.id=?", id)
	if err != nil {
		return ShippingOrder{}, err
	}
	if len(rows) == 0 {
		return ShippingOrder{}, ErrShippingNotFound
	}
	err = ShippingLines(ctx, rows)
	return rows[0], err
}

func FindPickList(ctx context.Context, id int64) (PickList, error) {
	rows, err := db.Select[PickList](ctx, `select k.id,k.number,k.status,k.created_at,c.name as created_by_name,k.completed_at,d.name as completed_by_name,(select count(*) from shipping_orders where pick_list_id=k.id) as order_count,(select count(*) from shipping_order_lines l join shipping_orders o on o.id=l.order_id where o.pick_list_id=k.id) as line_count,(select coalesce(sum(l.quantity),0)::bigint from shipping_order_lines l join shipping_orders o on o.id=l.order_id where o.pick_list_id=k.id) as quantity from pick_lists k join users c on c.id=k.user_id left join users d on d.id=k.completed_by where k.id=?`, id)
	if err != nil {
		return PickList{}, err
	}
	if len(rows) == 0 {
		return PickList{}, ErrShippingNotFound
	}
	list := rows[0]
	list.Lines, err = db.Select[ShippingLine](ctx, shippingLineSelect+" where o.pick_list_id=?"+pickOrder, id)
	return list, err
}

// shippingWrite 在五秒期限的單一交易內確認操作者可寫入。
func shippingWrite[T any](ctx context.Context, actor int64, work func(context.Context) (T, error)) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (T, error) {
		var zero T
		user, err := db.SelectOne[struct{ Role string }](ctx, "select inventory_role as role from users where id=?", actor)
		if err != nil {
			return zero, err
		}
		if user.Role != "operator" {
			return zero, ErrShippingForbidden
		}
		return work(ctx)
	})
}

// lockIdempotency 讓同一操作者同一鍵的並行請求依序執行。
func lockIdempotency(ctx context.Context, scope string, actor int64, key string) error {
	if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
		return ErrReceiptKey
	}
	_, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?,0))", fmt.Sprintf("%s:%d:%s", scope, actor, key))
	return err
}

// orderIDs 驗證批次並回傳由小到大的副本；固定鎖列順序以避免死結。
func orderIDs(input []int64) ([]int64, error) {
	ids := slices.Clone(input)
	slices.Sort(ids)
	if len(ids) < 1 || len(ids) > MaxShippingBatch || ids[0] < 1 || len(slices.Compact(slices.Clone(ids))) != len(ids) {
		return nil, ErrShippingInput
	}
	return ids, nil
}

type lockedOrder struct {
	ID     int64
	Status string
}

func lockOrders(ctx context.Context, ids []int64) ([]lockedOrder, error) {
	rows := make([]lockedOrder, 0, len(ids))
	for _, id := range ids {
		found, err := db.Select[lockedOrder](ctx, "select id,status from shipping_orders where id=? for update", id)
		if err != nil {
			return nil, err
		}
		if len(found) == 0 {
			return nil, ErrShippingNotFound
		}
		rows = append(rows, found[0])
	}
	return rows, nil
}

func CreateShippingOrder(ctx context.Context, actor int64, key string, input ShippingInput) (ShippingOrder, error) {
	return shippingWrite(ctx, actor, func(ctx context.Context) (ShippingOrder, error) {
		var zero ShippingOrder
		if len(input.Lines) < 1 || len(input.Lines) > MaxShippingBatch {
			return zero, ErrShippingInput
		}
		lines := slices.Clone(input.Lines)
		sort.Slice(lines, func(i, j int) bool { return lines[i].ProductID < lines[j].ProductID })
		for i, line := range lines {
			if line.ProductID < 1 || line.Quantity < 1 || line.Quantity > inventory.MaxReceiptQuantity || (i > 0 && lines[i-1].ProductID == line.ProductID) {
				return zero, ErrShippingInput
			}
		}
		if err := lockIdempotency(ctx, "shipping", actor, key); err != nil {
			return zero, err
		}
		prior, err := db.Select[struct{ ID int64 }](ctx, "select id from shipping_orders where user_id=? and idempotency_key=?", actor, key)
		if err != nil {
			return zero, err
		}
		if len(prior) > 0 {
			stored, err := db.Select[ShippingInputLine](ctx, "select product_id,quantity from shipping_order_lines where order_id=? order by product_id", prior[0].ID)
			if err != nil {
				return zero, err
			}
			if !slices.Equal(stored, lines) {
				return zero, ErrReceiptConflict
			}
			return FindShippingOrder(ctx, prior[0].ID)
		}
		for _, line := range lines {
			found, err := db.Select[struct{ ID int64 }](ctx, "select id from products where id=?", line.ProductID)
			if err != nil {
				return zero, err
			}
			if len(found) == 0 {
				return zero, ErrShippingNotFound
			}
		}
		now := date.Now(ctx)
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into shipping_orders(number,user_id,idempotency_key,created_at) values (?,?,?,?) returning id", draftNumber(actor, key), actor, key, now)
		if err != nil {
			return zero, err
		}
		if _, err := db.Exec(ctx, "update shipping_orders set number=? where id=?", documentNumber("SO", now, row.ID), row.ID); err != nil {
			return zero, err
		}
		for _, line := range lines {
			if _, err := db.Exec(ctx, "insert into shipping_order_lines(order_id,product_id,quantity) values (?,?,?)", row.ID, line.ProductID, line.Quantity); err != nil {
				return zero, err
			}
		}
		return FindShippingOrder(ctx, row.ID)
	})
}

// draftNumber 是取得識別值前的暫用單號，同交易內即改為正式單號。
func draftNumber(actor int64, key string) string {
	return fmt.Sprintf("draft:%x", sha256.Sum224([]byte(fmt.Sprint(actor)+":"+key)))
}

func documentNumber(prefix string, now time.Time, id int64) string {
	return fmt.Sprintf("%s-%s-%04d", prefix, now.In(orders.Taipei).Format("20060102"), id)
}

// CreatePickList 把待揀貨的出貨單合併成一張揀貨單；任一張狀態不符即整批拒絕。
func CreatePickList(ctx context.Context, actor int64, key string, input ShippingBatch) (PickList, error) {
	return shippingWrite(ctx, actor, func(ctx context.Context) (PickList, error) {
		var zero PickList
		ids, err := orderIDs(input.OrderIDs)
		if err != nil {
			return zero, err
		}
		if err := lockIdempotency(ctx, "pick-list", actor, key); err != nil {
			return zero, err
		}
		prior, err := db.Select[struct{ ID int64 }](ctx, "select id from pick_lists where user_id=? and idempotency_key=?", actor, key)
		if err != nil {
			return zero, err
		}
		if len(prior) > 0 {
			stored, err := db.Select[struct{ ID int64 }](ctx, "select id from shipping_orders where pick_list_id=? order by id", prior[0].ID)
			if err != nil {
				return zero, err
			}
			if !slices.EqualFunc(stored, ids, func(row struct{ ID int64 }, id int64) bool { return row.ID == id }) {
				return zero, ErrReceiptConflict
			}
			return FindPickList(ctx, prior[0].ID)
		}
		locked, err := lockOrders(ctx, ids)
		if err != nil {
			return zero, err
		}
		for _, order := range locked {
			if order.Status != "pending" {
				return zero, ErrShippingState
			}
		}
		now := date.Now(ctx)
		row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into pick_lists(number,user_id,idempotency_key,created_at) values (?,?,?,?) returning id", draftNumber(actor, key), actor, key, now)
		if err != nil {
			return zero, err
		}
		if _, err := db.Exec(ctx, "update pick_lists set number=? where id=?", documentNumber("PK", now, row.ID), row.ID); err != nil {
			return zero, err
		}
		for _, id := range ids {
			if _, err := db.Exec(ctx, "update shipping_order_lines l set location_id="+latestLocation+" where l.order_id=?", id); err != nil {
				return zero, err
			}
			if _, err := db.Exec(ctx, "update shipping_orders set status='picking',pick_list_id=? where id=?", row.ID, id); err != nil {
				return zero, err
			}
		}
		return FindPickList(ctx, row.ID)
	})
}

// CompletePickList 整張回報揀貨完成；重複提交回傳原結果。已先列印出貨單者直接進入待包裝。
func CompletePickList(ctx context.Context, actor, id int64) (PickList, error) {
	return shippingWrite(ctx, actor, func(ctx context.Context) (PickList, error) {
		var zero PickList
		found, err := db.Select[struct{ Status string }](ctx, "select status from pick_lists where id=? for update", id)
		if err != nil {
			return zero, err
		}
		if len(found) == 0 {
			return zero, ErrShippingNotFound
		}
		if found[0].Status == "open" {
			rows, err := db.Select[struct{ ID int64 }](ctx, "select id from shipping_orders where pick_list_id=? order by id", id)
			if err != nil {
				return zero, err
			}
			ids := make([]int64, len(rows))
			for i, row := range rows {
				ids[i] = row.ID
			}
			if _, err := lockOrders(ctx, ids); err != nil {
				return zero, err
			}
			if _, err := db.Exec(ctx, "update shipping_orders set status=case when printed_at is null then 'picked' else 'packing' end where pick_list_id=? and status='picking'", id); err != nil {
				return zero, err
			}
			if _, err := db.Exec(ctx, "update pick_lists set status='completed',completed_by=?,completed_at=? where id=?", actor, date.Now(ctx), id); err != nil {
				return zero, err
			}
		}
		return FindPickList(ctx, id)
	})
}

// PrintShippingOrders 記錄出貨單已列印並回傳列印資料。重印保留第一次列印時間；
// 只有已揀貨的出貨單改為待包裝，尚未揀貨者狀態不變。
func PrintShippingOrders(ctx context.Context, actor int64, input ShippingBatch) ([]ShippingOrder, error) {
	return shippingWrite(ctx, actor, func(ctx context.Context) ([]ShippingOrder, error) {
		ids, err := orderIDs(input.OrderIDs)
		if err != nil {
			return nil, err
		}
		if _, err := lockOrders(ctx, ids); err != nil {
			return nil, err
		}
		now := date.Now(ctx)
		result := make([]ShippingOrder, 0, len(ids))
		for _, id := range ids {
			if _, err := db.Exec(ctx, "update shipping_orders set printed_by=coalesce(printed_by,?),printed_at=coalesce(printed_at,?),status=case when status='picked' then 'packing' else status end where id=?", actor, now, id); err != nil {
				return nil, err
			}
			order, err := FindShippingOrder(ctx, id)
			if err != nil {
				return nil, err
			}
			result = append(result, order)
		}
		return result, nil
	})
}
