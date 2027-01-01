package stocktakecounts

import (
	"app/actions"
	"app/handlers/stocktakes"
	"app/models"
	"go.laravel.com/web"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	line, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[actions.CountInput]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.RecordCount(r, models.CurrentUser(r).ID, int64(id), int64(line), input)
	return stocktakes.Result(s, err)
}
