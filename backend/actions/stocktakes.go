package actions

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"app/support/inventory"
	"app/support/permissions"
	orders "app/support/receiptorders"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

var (
	ErrStocktakeForbidden    = errors.New("使用者沒有盤點或覆核權限")
	ErrStocktakeSelfReview   = errors.New("參與盤點或送出的人不能覆核這張盤點單")
	ErrStocktakeInput        = errors.New("請檢查盤點單與品項資料")
	ErrStocktakeIncomplete   = errors.New("還有品項沒有盤點，不能送出覆核")
	ErrStocktakeNotFound     = errors.New("找不到盤點單或指定資料")
	ErrStocktakeState        = errors.New("盤點單目前的狀態不能執行這個動作")
	ErrStocktakeConflict     = errors.New("冪等鍵已用於不同盤點內容")
	ErrStocktakeStockChanged = errors.New("點數後帳上庫存已變動，請重新盤點有變動的品項")
)

const MaxStocktakeLines = 100

type StocktakeInput struct {
	LocationID int64   `json:"location_id"`
	Note       string  `json:"note"`
	ProductIDs []int64 `json:"product_ids"`
}
type CountInput struct {
	CountedQuantity *int64 `json:"counted_quantity"`
	Missing         bool   `json:"missing"`
}
type ReviewInput struct {
	Comment string `json:"comment"`
}
type Stocktake struct {
	ID              int64           `json:"id"`
	Number          string          `json:"number"`
	LocationID      int64           `json:"location_id"`
	LocationCode    string          `json:"location_code"`
	Status          string          `json:"status"`
	Note            string          `json:"note"`
	CreatedBy       int64           `json:"created_by"`
	CreatedAt       time.Time       `json:"created_at"`
	SubmittedBy     *int64          `json:"submitted_by"`
	SubmittedAt     *time.Time      `json:"submitted_at"`
	ReviewedBy      *int64          `json:"reviewed_by"`
	ReviewedAt      *time.Time      `json:"reviewed_at"`
	ReviewComment   string          `json:"review_comment"`
	LineCount       int64           `json:"line_count"`
	CountedCount    int64           `json:"counted_count"`
	DifferenceCount *int64          `json:"difference_count"`
	Lines           []StocktakeLine `json:"lines,omitempty"`
}
type StocktakeLine struct {
	ID              int64  `json:"id"`
	ProductID       int64  `json:"product_id"`
	SKU             string `json:"sku"`
	Name            string `json:"name"`
	CountedQuantity *int64 `json:"counted_quantity,string"`
	Missing         bool   `json:"missing"`
	NeedsRecount    bool   `json:"needs_recount"`
	SystemQuantity  *int64 `json:"system_quantity,string"`
	Difference      *int64 `json:"difference,string"`
	StockAfter      *int64 `json:"stock_after,string"`
}

// difference_count 在送出前一律為 null：系統數量在點數當下快照，但送出前不對外提供任何比對線索（盲盤）。
const StocktakeSelect = `select s.id,s.number,s.location_id,l.code as location_code,s.status,s.note,s.created_by,s.created_at,s.submitted_by,s.submitted_at,s.reviewed_by,s.reviewed_at,s.review_comment,(select count(*) from stocktake_lines where stocktake_id=s.id) as line_count,(select count(*) from stocktake_lines where stocktake_id=s.id and (missing or counted_quantity is not null)) as counted_count,case when s.status='counting' then null else (select count(*) from stocktake_lines where stocktake_id=s.id and (missing or counted_quantity is distinct from system_quantity)) end as difference_count from stocktakes s join storage_locations l on l.id=s.location_id`

func StocktakeNumber(now time.Time, id int64) string {
	return fmt.Sprintf("CNT-%s-%04d", now.In(orders.Taipei).Format("20060102"), id)
}

func FindStocktake(ctx context.Context, id int64) (Stocktake, error) {
	rows, err := db.Select[Stocktake](ctx, StocktakeSelect+" where s.id=?", id)
	if err != nil {
		return Stocktake{}, err
	}
	if len(rows) == 0 {
		return Stocktake{}, ErrStocktakeNotFound
	}
	s := rows[0]
	s.Lines, err = db.Select[StocktakeLine](ctx, `select sl.id,sl.product_id,p.sku,p.name,sl.counted_quantity,sl.missing,s.status='counting' and coalesce(sl.system_quantity<>p.stock,false) as needs_recount,case when s.status<>'counting' then sl.system_quantity end as system_quantity,sl.stock_after from stocktake_lines sl join products p on p.id=sl.product_id join stocktakes s on s.id=sl.stocktake_id where sl.stocktake_id=? order by sl.id`, id)
	for i, line := range s.Lines {
		if line.CountedQuantity != nil && line.SystemQuantity != nil {
			diff := *line.CountedQuantity - *line.SystemQuantity
			s.Lines[i].Difference = &diff
		}
	}
	return s, err
}

func lockStocktake(ctx context.Context, id int64) (Stocktake, error) {
	locked, err := db.Select[struct{ ID int64 }](ctx, "select id from stocktakes where id=? for update", id)
	if err != nil {
		return Stocktake{}, err
	}
	if len(locked) == 0 {
		return Stocktake{}, ErrStocktakeNotFound
	}
	return FindStocktake(ctx, id)
}

func CreateStocktake(ctx context.Context, actor int64, key string, input StocktakeInput) (Stocktake, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Stocktake, error) {
		if err := requirePermission(ctx, actor, permissions.Stocktakes, permissions.Edit, ErrStocktakeForbidden); err != nil {
			return Stocktake{}, err
		}
		if len(key) < 8 || len(key) > 128 || strings.TrimSpace(key) != key {
			return Stocktake{}, ErrReceiptKey
		}
		if input.LocationID < 1 || utf8.RuneCountInString(input.Note) > 500 || len(input.ProductIDs) < 1 || len(input.ProductIDs) > MaxStocktakeLines {
			return Stocktake{}, ErrStocktakeInput
		}
		seen := map[int64]bool{}
		for _, id := range input.ProductIDs {
			if id < 1 || seen[id] {
				return Stocktake{}, ErrStocktakeInput
			}
			seen[id] = true
		}
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?,0))", fmt.Sprintf("stocktake:%d:%s", actor, key)); err != nil {
			return Stocktake{}, err
		}
		prior, err := db.Select[struct{ ID int64 }](ctx, "select id from stocktakes where created_by=? and idempotency_key=?", actor, key)
		if err != nil {
			return Stocktake{}, err
		}
		if len(prior) > 0 {
			s, err := FindStocktake(ctx, prior[0].ID)
			if err != nil {
				return s, err
			}
			products := make([]int64, len(s.Lines))
			for i, l := range s.Lines {
				products[i] = l.ProductID
			}
			if s.LocationID != input.LocationID || s.Note != input.Note || !reflect.DeepEqual(products, input.ProductIDs) {
				return Stocktake{}, ErrStocktakeConflict
			}
			return s, nil
		}
		location, err := db.Select[struct{ ID int64 }](ctx, "select id from storage_locations where id=?", input.LocationID)
		if err != nil {
			return Stocktake{}, err
		}
		if len(location) == 0 {
			return Stocktake{}, ErrStocktakeNotFound
		}
		// 明細依使用者選的順序寫入，外鍵會逐筆鎖商品；先依商品 ID 順序鎖好，避免和點收等同時鎖商品的動作死結。
		found, err := db.Select[struct{ ID int64 }](ctx, "select id from products where id = any(?::bigint[]) order by id for key share", input.ProductIDs)
		if err != nil {
			return Stocktake{}, err
		}
		if len(found) != len(input.ProductIDs) {
			return Stocktake{}, ErrStocktakeNotFound
		}
		now := date.Now(ctx)
		row, err := db.SelectOne[struct{ ID int64 }](ctx, `insert into stocktakes(number,location_id,note,created_by,idempotency_key,created_at) values (?,?,?,?,?,?) returning id`, fmt.Sprintf("draft:%x", sha256.Sum224([]byte(fmt.Sprint(actor)+":"+key))), input.LocationID, input.Note, actor, key, now)
		if err != nil {
			return Stocktake{}, err
		}
		if _, err = db.Exec(ctx, "update stocktakes set number=? where id=?", StocktakeNumber(now, row.ID), row.ID); err != nil {
			return Stocktake{}, err
		}
		for _, product := range input.ProductIDs {
			if _, err = db.Exec(ctx, "insert into stocktake_lines(stocktake_id,product_id) values (?,?)", row.ID, product); err != nil {
				return Stocktake{}, err
			}
		}
		return FindStocktake(ctx, row.ID)
	})
}

// RecordCount 寫入單一品項的實盤數量，並快照當下帳上庫存作為比對基準；盤點中可重複修改，最後一次為準。
func RecordCount(ctx context.Context, actor, id, lineID int64, input CountInput) (Stocktake, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Stocktake, error) {
		if err := requirePermission(ctx, actor, permissions.Stocktakes, permissions.Edit, ErrStocktakeForbidden); err != nil {
			return Stocktake{}, err
		}
		if input.Missing == (input.CountedQuantity != nil) || (input.CountedQuantity != nil && (*input.CountedQuantity < 0 || *input.CountedQuantity > inventory.MaxReceiptQuantity)) {
			return Stocktake{}, ErrStocktakeInput
		}
		s, err := lockStocktake(ctx, id)
		if err != nil {
			return s, err
		}
		found := false
		for _, line := range s.Lines {
			found = found || line.ID == lineID
		}
		if !found {
			return Stocktake{}, ErrStocktakeNotFound
		}
		if s.Status != "counting" {
			return Stocktake{}, ErrStocktakeState
		}
		if _, err = db.Exec(ctx, "update stocktake_lines sl set counted_quantity=?,missing=?,counted_by=?,counted_at=?,system_quantity=p.stock from products p where p.id=sl.product_id and sl.id=?", input.CountedQuantity, input.Missing, actor, date.Now(ctx), lineID); err != nil {
			return Stocktake{}, err
		}
		return FindStocktake(ctx, id)
	})
}

// SubmitStocktake 送出覆核；點數後帳上庫存有變動的品項要先重新盤點，已送出的單重送回傳原結果。
func SubmitStocktake(ctx context.Context, actor, id int64) (Stocktake, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Stocktake, error) {
		if err := requirePermission(ctx, actor, permissions.Stocktakes, permissions.Edit, ErrStocktakeForbidden); err != nil {
			return Stocktake{}, err
		}
		s, err := lockStocktake(ctx, id)
		if err != nil {
			return s, err
		}
		switch s.Status {
		case "submitted":
			return s, nil
		case "approved", "rejected":
			return Stocktake{}, ErrStocktakeState
		}
		if s.CountedCount != s.LineCount {
			return Stocktake{}, ErrStocktakeIncomplete
		}
		for _, line := range s.Lines {
			if line.NeedsRecount {
				return Stocktake{}, ErrStocktakeStockChanged
			}
		}
		if _, err = db.Exec(ctx, "update stocktakes set status='submitted',submitted_by=?,submitted_at=? where id=?", actor, date.Now(ctx), id); err != nil {
			return Stocktake{}, err
		}
		return FindStocktake(ctx, id)
	})
}

func lockForReview(ctx context.Context, actor, id int64, input ReviewInput, done string) (Stocktake, bool, error) {
	if err := requirePermission(ctx, actor, permissions.Stocktakes, permissions.Approve, ErrStocktakeForbidden); err != nil {
		return Stocktake{}, false, err
	}
	if utf8.RuneCountInString(input.Comment) > 500 {
		return Stocktake{}, false, ErrStocktakeInput
	}
	s, err := lockStocktake(ctx, id)
	if err != nil {
		return s, false, err
	}
	if s.Status == done {
		return s, true, nil
	}
	if s.Status != "submitted" {
		return Stocktake{}, false, ErrStocktakeState
	}
	if s.SubmittedBy != nil && *s.SubmittedBy == actor {
		return Stocktake{}, false, ErrStocktakeSelfReview
	}
	counted, err := db.SelectOne[struct{ N int64 }](ctx, "select count(*) as n from stocktake_lines where stocktake_id=? and counted_by=?", id, actor)
	if err != nil {
		return Stocktake{}, false, err
	}
	if counted.N > 0 {
		return Stocktake{}, false, ErrStocktakeSelfReview
	}
	return s, false, nil
}

// ApproveStocktake 把帳上庫存改成實盤數量並寫入調整流水。點數後庫存若有變動就整張擋下，
// 不自行推算這段期間的進出；標記「找不到」的品項不調整庫存（處理方式待本人決定）。
func ApproveStocktake(ctx context.Context, actor, id int64, input ReviewInput) (Stocktake, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Stocktake, error) {
		s, replay, err := lockForReview(ctx, actor, id, input, "approved")
		if err != nil || replay {
			return s, err
		}
		lines := map[int64]StocktakeLine{}
		products := make([]int64, 0, len(s.Lines))
		for _, line := range s.Lines {
			lines[line.ProductID] = line
			products = append(products, line.ProductID)
		}
		stocks, err := db.Select[struct {
			ID    int64
			Stock int64
		}](ctx, "select id,stock from products where id = any(?::bigint[]) order by id for update", products)
		if err != nil {
			return Stocktake{}, err
		}
		now := date.Now(ctx)
		for _, product := range stocks {
			line := lines[product.ID]
			if line.SystemQuantity == nil || product.Stock != *line.SystemQuantity {
				return Stocktake{}, ErrStocktakeStockChanged
			}
			if line.Missing {
				continue
			}
			after := *line.CountedQuantity
			if after != product.Stock {
				if _, err = db.Exec(ctx, "update products set stock=?,updated_at=? where id=?", after, now, product.ID); err != nil {
					return Stocktake{}, err
				}
				if _, err = db.Exec(ctx, "insert into stock_adjustments(stocktake_line_id,product_id,user_id,quantity,stock_before,stock_after,created_at) values (?,?,?,?,?,?,?)", line.ID, product.ID, actor, after-product.Stock, product.Stock, after, now); err != nil {
					return Stocktake{}, err
				}
			}
			if _, err = db.Exec(ctx, "update stocktake_lines set stock_after=? where id=?", after, line.ID); err != nil {
				return Stocktake{}, err
			}
		}
		if _, err = db.Exec(ctx, "update stocktakes set status='approved',reviewed_by=?,reviewed_at=?,review_comment=? where id=?", actor, now, input.Comment, id); err != nil {
			return Stocktake{}, err
		}
		return FindStocktake(ctx, id)
	})
}

// RejectStocktake 退回不動庫存；退回後為終態，要重盤請另建盤點單。
func RejectStocktake(ctx context.Context, actor, id int64, input ReviewInput) (Stocktake, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.TransactionValue(ctx, func(ctx context.Context) (Stocktake, error) {
		s, replay, err := lockForReview(ctx, actor, id, input, "rejected")
		if err != nil || replay {
			return s, err
		}
		if _, err = db.Exec(ctx, "update stocktakes set status='rejected',reviewed_by=?,reviewed_at=?,review_comment=? where id=?", actor, date.Now(ctx), input.Comment, id); err != nil {
			return Stocktake{}, err
		}
		return FindStocktake(ctx, id)
	})
}
