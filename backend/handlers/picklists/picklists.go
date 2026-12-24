package picklists

import (
	"app/actions"
	"app/handlers/shippingorders"
	"app/models"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.FindPickList(r, int64(id))
	return shippingorders.Result(list, err)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.ShippingBatch]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.CreatePickList(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return shippingorders.Result(list, err)
}
