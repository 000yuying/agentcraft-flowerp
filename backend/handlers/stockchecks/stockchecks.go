package stockchecks

import (
	"errors"

	"app/actions"
	"app/support/inventory"
	"go.laravel.com/web"
)

type Result struct {
	Allowed bool                 `json:"allowed"`
	Lines   []actions.IssueCheck `json:"lines"`
}

// Store 在送出出庫單據前預覽每個品項扣完後的庫存，不扣庫存也不寫入任何資料。
func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.IssueInput]()
	if err != nil {
		return web.Fail(err)
	}
	checks, err := actions.CheckIssue(r, input)
	switch {
	case err == nil:
	case errors.Is(err, actions.ErrIssueInput), errors.Is(err, inventory.ErrInvalidIssueQuantity):
		return web.Abortf(422, "invalid_stock_check")
	case errors.Is(err, actions.ErrIssueNotFound):
		return web.Abortf(404, "product_not_found")
	case errors.Is(err, inventory.ErrInvalidStock):
		return web.Abortf(409, "stock_limit")
	default:
		return web.Fail(err)
	}
	allowed := true
	for _, c := range checks {
		if c.Status == actions.IssueInsufficient {
			allowed = false
		}
	}
	return web.JSON(map[string]any{"data": Result{Allowed: allowed, Lines: checks}}).WithHeader("Cache-Control", "no-store")
}
