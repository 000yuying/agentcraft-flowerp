package picklistcompletions

import (
	"app/actions"
	"app/handlers/shippingorders"
	"app/models"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.CompletePickList(r, models.CurrentUser(r).ID, int64(id))
	return shippingorders.Result(list, err)
}
