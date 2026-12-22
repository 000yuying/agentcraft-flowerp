// Package shipping 提供出貨單、揀貨單的列印資料 API。
package shipping

import (
	"errors"
	"strconv"

	"app/actions"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type Counts struct {
	All     int64 `json:"all"`
	Pending int64 `json:"pending"`
	Picking int64 `json:"picking"`
	Picked  int64 `json:"picked"`
	Packing int64 `json:"packing"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Status string `json:"status"`
		Limit  string `json:"limit"`
		Page   string `json:"page"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	switch q.Status {
	case "", "pending", "picking", "picked", "packing":
	default:
		return web.Abort(422)
	}
	limit, page := 50, 1
	if q.Limit != "" {
		limit, err = strconv.Atoi(q.Limit)
		if err != nil || limit < 1 || limit > 100 {
			return web.Abort(422)
		}
	}
	if q.Page != "" {
		page, err = strconv.Atoi(q.Page)
		if err != nil || page < 1 || page > 1000000 {
			return web.Abort(422)
		}
	}
	counts, err := db.SelectOne[Counts](r, "select count(*) as all,count(*) filter(where status='pending') as pending,count(*) filter(where status='picking') as picking,count(*) filter(where status='picked') as picked,count(*) filter(where status='packing') as packing from shipping_orders")
	if err != nil {
		return web.Fail(err)
	}
	where := " where (?='' or o.status=?)"
	total, err := db.SelectOne[struct{ Total int64 }](r, "select count(*) as total from shipping_orders o"+where, q.Status, q.Status)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[actions.ShippingOrder](r, actions.ShippingSelect+where+" order by o.id limit ? offset ?", q.Status, q.Status, limit, (page-1)*limit)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ShippingLines(r, rows); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows, "counts": counts, "pagination": map[string]any{"page": page, "per_page": limit, "total": total.Total}})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	order, err := actions.FindShippingOrder(r, int64(id))
	return result(order, err)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.ShippingInput]()
	if err != nil {
		return web.Fail(err)
	}
	order, err := actions.CreateShippingOrder(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return result(order, err)
}

func Print(r *web.Request) *web.Response {
	input, err := r.Bind[actions.ShippingBatch]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.PrintShippingOrders(r, models.CurrentUser(r).ID, input)
	return result(list, err)
}

func ShowPickList(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.FindPickList(r, int64(id))
	return result(list, err)
}

func StorePickList(r *web.Request) *web.Response {
	input, err := r.Bind[actions.ShippingBatch]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.CreatePickList(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return result(list, err)
}

func CompletePickList(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.CompletePickList(r, models.CurrentUser(r).ID, int64(id))
	return result(list, err)
}

func result(data any, err error) *web.Response {
	switch {
	case err == nil:
		return web.JSON(map[string]any{"data": data})
	case errors.Is(err, actions.ErrShippingForbidden):
		return web.Abortf(403, "shipping_forbidden")
	case errors.Is(err, actions.ErrShippingState), errors.Is(err, actions.ErrReceiptConflict):
		return web.Abortf(409, "%s", err.Error())
	case errors.Is(err, actions.ErrShippingInput), errors.Is(err, actions.ErrReceiptKey):
		return web.Abortf(422, "invalid_shipping")
	case errors.Is(err, actions.ErrShippingNotFound):
		return web.Abortf(404, "shipping_not_found")
	}
	return web.Fail(err)
}
