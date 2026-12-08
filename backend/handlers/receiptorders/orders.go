package receiptorders

import (
	"app/actions"
	"app/models"
	"app/support/inventory"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"strconv"
)

type Counts struct {
	All      int64 `json:"all"`
	Pending  int64 `json:"pending"`
	Received int64 `json:"received"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Status string `json:"status"`
		Limit  string `json:"limit"`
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
	counts, err := db.SelectOne[Counts](r, "select count(*) as all,count(*) filter(where status='pending') as pending,count(*) filter(where status='received') as received from receipt_orders")
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[actions.Order](r, actions.OrderSelect+" where (?='' or o.status=?) order by o.created_at desc,o.id desc limit ?", q.Status, q.Status, limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows, "counts": counts})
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
	if err == nil {
		return web.JSON(map[string]any{"data": o})
	}
	switch {
	case errors.Is(err, actions.ErrReceiptForbidden):
		return web.Abortf(403, "receipt_forbidden")
	case errors.Is(err, actions.ErrReceiptConflict), errors.Is(err, actions.ErrOrderAmbiguous):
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
