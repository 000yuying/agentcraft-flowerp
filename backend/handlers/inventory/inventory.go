package inventory

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"app/actions"
	"app/models"
	stock "app/support/inventory"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if len(token) < 32 || len(token) > 256 {
		return nil, nil
	}
	sum := sha256.Sum256([]byte(token))
	users, err := db.Select[models.User](r, "select u.* from users u join api_tokens t on t.user_id=u.id where t.token_hash=? and t.expires_at>? and u.disabled_at is null", hex.EncodeToString(sum[:]), date.Now(r))
	if err != nil {
		return nil, err
	}
	if len(users) != 1 {
		return nil, nil
	}
	return &users[0], nil
}

func Products(r *web.Request) *web.Response {
	type product struct {
		ID           int64   `json:"id"`
		SKU          string  `json:"sku"`
		Name         string  `json:"name"`
		Stock        int64   `json:"stock,string"`
		ReorderLevel int64   `json:"reorder_level,string"`
		Category     string  `json:"category"`
		SupplierID   *int64  `json:"-"`
		SupplierName *string `json:"-"`
		Supplier     any     `json:"supplier"`
	}
	rows, err := db.Select[product](r, "select p.id,p.sku,p.name,p.stock,p.reorder_level,p.category,p.supplier_id,s.name as supplier_name from products p left join suppliers s on s.id=p.supplier_id order by p.id limit 100")
	if err != nil {
		return web.Fail(err)
	}
	for i := range rows {
		if rows[i].SupplierID != nil {
			rows[i].Supplier = map[string]any{"id": *rows[i].SupplierID, "name": *rows[i].SupplierName}
		}
	}
	return web.JSON(map[string]any{"data": rows})
}

type ReceiptInput struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

func (f *ReceiptInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required, rule.Min(1)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(stock.MaxReceiptQuantity)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ReceiptInput]()
	if err != nil {
		return web.Fail(err)
	}
	receipt, err := actions.ReceiveStock(r, models.CurrentUser(r).ID, form.ProductID, form.Quantity, r.Header.Get("Idempotency-Key"))
	if err == nil {
		return web.JSON(map[string]any{"data": receipt})
	}
	status, code := 500, "internal_error"
	switch {
	case errors.Is(err, actions.ErrReceiptForbidden):
		status, code = 403, "receipt_forbidden"
	case errors.Is(err, actions.ErrReceiptConflict):
		status, code = 409, "idempotency_conflict"
	case errors.Is(err, actions.ErrReceiptKey), errors.Is(err, stock.ErrInvalidQuantity):
		status, code = 422, "invalid_receipt"
	case errors.Is(err, stock.ErrStockOverflow), errors.Is(err, stock.ErrInvalidStock):
		status, code = 409, "stock_limit"
	default:
		if web.StatusOf(err) == 404 {
			status, code = 404, "product_not_found"
		}
	}
	if status == 500 {
		return web.Fail(err)
	}
	return web.Abortf(status, "%s", code)
}
