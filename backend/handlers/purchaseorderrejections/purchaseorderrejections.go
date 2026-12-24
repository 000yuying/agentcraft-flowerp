package purchaseorderrejections

import (
	"app/actions"
	"app/handlers/purchaseorders"
	"app/models"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[actions.PurchaseDecision]()
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.RejectPurchaseOrder(r, models.CurrentUser(r).ID, int64(id), input)
	return purchaseorders.Result(o, err)
}
