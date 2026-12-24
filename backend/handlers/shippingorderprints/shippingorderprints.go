package shippingorderprints

import (
	"app/actions"
	"app/handlers/shippingorders"
	"app/models"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.ShippingBatch]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.PrintShippingOrders(r, models.CurrentUser(r).ID, input)
	return shippingorders.Result(list, err)
}
