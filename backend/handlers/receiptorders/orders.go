package receiptorders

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

type Counts struct {
	All      int64 `json:"all"`
	Pending  int64 `json:"pending"`
	Received int64 `json:"received"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Status   string `json:"status"`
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
	if q.Status != "" && q.Status != "pending" && q.Status != "received" {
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
	counts, err := db.SelectOne[Counts](r, "select count(*) as all,count(*) filter(where status='pending') as pending,count(*) filter(where status='received') as received from receipt_orders")
	if err != nil {
		return web.Fail(err)
	}
	where := " where (?='' or o.status=?) and (?::bigint=0 or o.supplier_id=?) and (nullif(?,'')::date is null or o.created_at >= nullif(?,'')::date) and (nullif(?,'')::date is null or o.created_at < nullif(?,'')::date + interval '1 day')"
	args := []any{q.Status, q.Status, supplier, supplier, q.From, q.From, q.To, q.To}
	total, err := db.SelectOne[struct {
		Total int64 `json:"total"`
	}](r, "select count(*) as total from receipt_orders o"+where, args...)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[actions.Order](r, actions.OrderSelect+where+" order by o.created_at "+direction+",o.id "+direction+" limit ? offset ?", append(args, limit, (page-1)*limit)...)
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
	o, err := actions.FindOrder(r, int64(id))
	return Result(o, err)
}
func Lookup(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Code string `json:"code"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if q.Code == "" || len(q.Code) > 256 {
		return web.Abort(422)
	}
	o, err := actions.LookupOrder(r, q.Code)
	return Result(o, err)
}
func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.OrderInput]()
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.CreateReceiptOrder(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return Result(o, err)
}
func Result(o actions.Order, err error) *web.Response {
	if err != nil {
		return Failure(err)
	}
	return web.JSON(map[string]any{"data": o})
}
func Failure(err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrReceiptForbidden):
		return web.Abortf(403, "receipt_forbidden")
	case errors.Is(err, actions.ErrReceiptConflict), errors.Is(err, actions.ErrOrderAmbiguous), errors.Is(err, actions.ErrOrderHasBatches), errors.Is(err, actions.ErrOrderClosed), errors.Is(err, actions.ErrOverReceipt):
		return web.Abortf(409, "%s", err.Error())
	case errors.Is(err, actions.ErrOrderInput), errors.Is(err, actions.ErrReceiptKey):
		return web.Abortf(422, "invalid_order")
	case errors.Is(err, actions.ErrOrderNotFound):
		return web.Abortf(404, "order_not_found")
	case errors.Is(err, inventory.ErrStockOverflow), errors.Is(err, inventory.ErrInvalidStock):
		return web.Abortf(409, "stock_limit")
	}
	return web.Fail(err)
}
func Suppliers(r *web.Request) *web.Response {
	rows, err := db.Select[struct {
		ID   int64  `json:"id"`
		Code string `json:"code"`
		Name string `json:"name"`
	}](r, "select id,code,name from suppliers order by code")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows})
}
func Locations(r *web.Request) *web.Response {
	rows, err := db.Select[struct {
		ID   int64  `json:"id"`
		Code string `json:"code"`
		Zone string `json:"zone"`
	}](r, "select id,code,zone from storage_locations order by code")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows})
}
