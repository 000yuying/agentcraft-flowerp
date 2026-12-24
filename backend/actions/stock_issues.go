package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"app/support/inventory"
	"go.laravel.com/db"
)

const MaxIssueLines = 100

var (
	ErrIssueInput    = errors.New("請檢查出庫品項與數量")
	ErrIssueNotFound = errors.New("找不到出庫品項")
)

const (
	IssueOK           = "ok"
	IssueLowStock     = "low_stock"
	IssueInsufficient = "insufficient"
)

type IssueInput struct {
	Lines []IssueLine `json:"lines"`
}

type IssueLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

// IssueCheck 是單一品項出庫前後的庫存；After 在預覽時可能為負數，用來說明差多少。
type IssueCheck struct {
	ProductID    int64  `json:"product_id"`
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Available    int64  `json:"available,string"`
	Requested    int64  `json:"requested,string"`
	After        int64  `json:"after,string"`
	ReorderLevel int64  `json:"reorder_level,string"`
	Status       string `json:"status"`
}

// InsufficientStockError 列出所有會變成負數的品項；任一品項不足就整張擋下。
type InsufficientStockError struct {
	Lines []IssueCheck
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("%s（%d 個品項）", inventory.ErrInsufficientStock, len(e.Lines))
}

func (e *InsufficientStockError) Is(target error) bool {
	return target == inventory.ErrInsufficientStock
}

func validateIssue(input IssueInput) error {
	if len(input.Lines) < 1 || len(input.Lines) > MaxIssueLines {
		return ErrIssueInput
	}
	seen := map[int64]bool{}
	for _, line := range input.Lines {
		if line.ProductID < 1 || seen[line.ProductID] {
			return ErrIssueInput
		}
		if line.Quantity < 1 || line.Quantity > inventory.MaxIssueQuantity {
			return ErrIssueInput
		}
		seen[line.ProductID] = true
	}
	return nil
}

func evaluateIssue(ctx context.Context, input IssueInput, lock bool) ([]IssueCheck, error) {
	if err := validateIssue(input); err != nil {
		return nil, err
	}
	ids := make([]int64, len(input.Lines))
	for i, line := range input.Lines {
		ids[i] = line.ProductID
	}
	query := "select id,sku,name,stock,reorder_level from products where id = any(?::bigint[]) order by id"
	if lock {
		// 依商品 ID 固定順序上鎖，多張單據同時扣同一批商品時不會互相死結。
		query += " for update"
	}
	rows, err := db.Select[struct {
		ID           int64
		SKU          string
		Name         string
		Stock        int64
		ReorderLevel int64
	}](ctx, query, ids)
	if err != nil {
		return nil, err
	}
	if len(rows) != len(ids) {
		return nil, ErrIssueNotFound
	}
	checks := make([]IssueCheck, len(input.Lines))
	for i, line := range input.Lines {
		for _, p := range rows {
			if p.ID != line.ProductID {
				continue
			}
			check := IssueCheck{ProductID: p.ID, SKU: p.SKU, Name: p.Name, Available: p.Stock, Requested: line.Quantity, After: p.Stock - line.Quantity, ReorderLevel: p.ReorderLevel, Status: IssueOK}
			if _, err := inventory.StockAfterIssue(p.Stock, line.Quantity); errors.Is(err, inventory.ErrInsufficientStock) {
				check.Status = IssueInsufficient
			} else if err != nil {
				return nil, err
			} else if check.After <= p.ReorderLevel {
				check.Status = IssueLowStock
			}
			checks[i] = check
		}
	}
	return checks, nil
}

func shortages(checks []IssueCheck) []IssueCheck {
	var short []IssueCheck
	for _, c := range checks {
		if c.Status == IssueInsufficient {
			short = append(short, c)
		}
	}
	return short
}

// CheckIssue 只預覽，不上鎖也不扣庫存；送出時仍以 IssueStock 的鎖定結果為準。
func CheckIssue(ctx context.Context, input IssueInput) ([]IssueCheck, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return evaluateIssue(ctx, input, false)
}

// IssueStock 是所有扣庫存動作（出貨、調撥、報廢、退供應商等）共用的負庫存防線：
// 在交易內鎖定商品列，任一品項不足就回傳 InsufficientStockError 並且完全不扣；
// 呼叫端在自己的交易內呼叫時，與單據寫入一起提交或回滾。
func IssueStock(ctx context.Context, input IssueInput) ([]IssueCheck, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]IssueCheck, error) {
		checks, err := evaluateIssue(ctx, input, true)
		if err != nil {
			return nil, err
		}
		if short := shortages(checks); len(short) > 0 {
			return nil, &InsufficientStockError{Lines: short}
		}
		for _, c := range checks {
			if _, err := db.Exec(ctx, "update products set stock=?,updated_at=current_timestamp where id=?", c.After, c.ProductID); err != nil {
				return nil, err
			}
		}
		return checks, nil
	})
}
