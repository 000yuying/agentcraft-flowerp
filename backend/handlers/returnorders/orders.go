package returnorders

import (
	"app/actions"
	"app/models"
	"app/support/inventory"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"strconv"
	"time"
)

func Index(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Kind     string `json:"kind"`
		Limit    string `json:"limit"`
		Page     string `json:"page"`
		Supplier string `json:"supplier_id"`
		From     string `json:"date_from"`
		To       string `json:"date_to"`
		Sort     string `json:"sort"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	limit := 50
	if q.Limit != "" {
		limit, err = strconv.Atoi(q.Limit)
		if err != nil || limit < 1 || limit > 100 {
			return web.Abort(422)
		}
	}
	if q.Kind != "" && q.Kind != "supplier" && q.Kind != "customer" {
		return web.Abort(422)
	}
	page := 1
	if q.Page != "" {
		page, err = strconv.Atoi(q.Page)
		if err != nil || page < 1 || page > 1000000 {
			return web.Abort(422)
		}
	}
	supplier := int64(0)
	if q.Supplier != "" {
		supplier, err = strconv.ParseInt(q.Supplier, 10, 64)
		if err != nil || supplier < 1 {
			return web.Abort(422)
		}
	}
	for _, value := range []string{q.From, q.To} {
		if value != "" {
			parsed, parseErr := time.Parse("2006-01-02", value)
			if parseErr != nil || parsed.Year() < 1 {
				return web.Abort(422)
			}
		}
	}
	if q.From != "" && q.To != "" && q.From > q.To {
		return web.Abort(422)
	}
	direction := "desc"
	if q.Sort == "oldest" {
		direction = "asc"
	} else if q.Sort != "" && q.Sort != "newest" {
		return web.Abort(422)
	}
	counts, err := db.SelectOne[struct {
		All      int64 `json:"all"`
		Supplier int64 `json:"supplier"`
		Customer int64 `json:"customer"`
	}](r, "select count(*) as all,count(*) filter(where kind='supplier') as supplier,count(*) filter(where kind='customer') as customer from return_orders")
	if err != nil {
		return web.Fail(err)
	}
	where := " where (?='' or r.kind=?) and (?::bigint=0 or r.supplier_id=?) and (nullif(?,'')::date is null or r.created_at >= nullif(?,'')::date::timestamp at time zone 'Asia/Taipei') and (nullif(?,'')::date is null or r.created_at < (nullif(?,'')::date + interval '1 day') at time zone 'Asia/Taipei')"
	args := []any{q.Kind, q.Kind, supplier, supplier, q.From, q.From, q.To, q.To}
	total, err := db.SelectOne[struct {
		Total int64 `json:"total"`
	}](r, "select count(*) as total from return_orders r"+where, args...)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[actions.ReturnOrder](r, actions.ReturnOrderSelect+where+" order by r.created_at "+direction+",r.id "+direction+" limit ? offset ?", append(args, limit, (page-1)*limit)...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows, "counts": counts, "pagination": map[string]any{"page": page, "per_page": limit, "total": total.Total}})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.FindReturnOrder(r, int64(id))
	return Result(o, err)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.ReturnInput]()
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.CreateReturnOrder(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return Result(o, err)
}

func Result(o actions.ReturnOrder, err error) *web.Response {
	if err == nil {
		return web.JSON(map[string]any{"data": o})
	}
	switch {
	case errors.Is(err, actions.ErrReceiptForbidden):
		return web.Abortf(403, "receipt_forbidden")
	case errors.Is(err, actions.ErrReceiptConflict):
		return web.Abortf(409, "%s", err.Error())
	case errors.Is(err, actions.ErrReturnExceedsStock):
		return web.Abortf(409, "return_exceeds_stock")
	case errors.Is(err, actions.ErrReturnExceedsOriginal):
		return web.Abortf(409, "return_exceeds_original")
	case errors.Is(err, inventory.ErrStockOverflow), errors.Is(err, inventory.ErrInvalidStock):
		return web.Abortf(409, "stock_limit")
	case errors.Is(err, actions.ErrReturnLateReason):
		return web.Abortf(422, "late_refund_reason_required")
	case errors.Is(err, actions.ErrReturnInput), errors.Is(err, actions.ErrReceiptKey):
		return web.Abortf(422, "invalid_return")
	case errors.Is(err, actions.ErrReturnNotFound):
		return web.Abortf(404, "return_not_found")
	}
	return web.Fail(err)
}
