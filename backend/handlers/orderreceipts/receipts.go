package orderreceipts

import (
	"app/actions"
	"app/handlers/receiptorders"
	"app/models"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[actions.ReceiveInput]()
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.ReceiveReceiptOrder(r, models.CurrentUser(r).ID, int64(id), input)
	return receiptorders.Result(o, err)
}
