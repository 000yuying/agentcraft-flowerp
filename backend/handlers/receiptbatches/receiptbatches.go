package receiptbatches

import (
	"app/actions"
	"app/handlers/receiptorders"
	"app/models"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	batches, err := actions.ReceiptBatches(r, int64(id))
	if err != nil {
		return receiptorders.Failure(err)
	}
	return web.JSON(map[string]any{"data": batches})
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[actions.ReceiveInput]()
	if err != nil {
		return web.Fail(err)
	}
	batch, err := actions.ReceiveBatch(r, models.CurrentUser(r).ID, int64(id), r.Header.Get("Idempotency-Key"), input)
	if err != nil {
		return receiptorders.Failure(err)
	}
	return web.JSON(map[string]any{"data": batch})
}
