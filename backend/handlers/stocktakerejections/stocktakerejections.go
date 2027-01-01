package stocktakerejections

import (
	"app/actions"
	"app/handlers/stocktakes"
	"app/models"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[actions.ReviewInput]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.RejectStocktake(r, models.CurrentUser(r).ID, int64(id), input)
	return stocktakes.Result(s, err)
}
