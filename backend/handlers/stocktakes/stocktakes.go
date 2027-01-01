package stocktakes

import (
	"app/actions"
	"app/models"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"strconv"
)

type Counts struct {
	All       int64 `json:"all"`
	Counting  int64 `json:"counting"`
	Submitted int64 `json:"submitted"`
	Approved  int64 `json:"approved"`
	Rejected  int64 `json:"rejected"`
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
	case "", "counting", "submitted", "approved", "rejected":
	default:
		return web.Abort(422)
	}
	limit := 50
	if q.Limit != "" {
		limit, err = strconv.Atoi(q.Limit)
		if err != nil || limit < 1 || limit > 100 {
			return web.Abort(422)
		}
	}
	page := 1
	if q.Page != "" {
		page, err = strconv.Atoi(q.Page)
		if err != nil || page < 1 || page > 1000000 {
			return web.Abort(422)
		}
	}
	counts, err := db.SelectOne[Counts](r, "select count(*) as all,count(*) filter(where status='counting') as counting,count(*) filter(where status='submitted') as submitted,count(*) filter(where status='approved') as approved,count(*) filter(where status='rejected') as rejected from stocktakes")
	if err != nil {
		return web.Fail(err)
	}
	total, err := db.SelectOne[struct{ Total int64 }](r, "select count(*) as total from stocktakes where (?='' or status=?)", q.Status, q.Status)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[actions.Stocktake](r, actions.StocktakeSelect+" where (?='' or s.status=?) order by s.created_at desc,s.id desc limit ? offset ?", q.Status, q.Status, limit, (page-1)*limit)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows, "counts": counts, "pagination": map[string]any{"page": page, "per_page": limit, "total": total.Total}})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.FindStocktake(r, int64(id))
	return Result(s, err)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.StocktakeInput]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.CreateStocktake(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return Result(s, err)
}

// Result 統一盤點相關 API 的錯誤代碼，供盤點、送出與覆核子資源共用。
func Result(s actions.Stocktake, err error) *web.Response {
	if err == nil {
		return web.JSON(map[string]any{"data": s})
	}
	switch {
	case errors.Is(err, actions.ErrStocktakeForbidden):
		return web.Abortf(403, "stocktake_forbidden")
	case errors.Is(err, actions.ErrStocktakeSelfReview):
		return web.Abortf(403, "stocktake_self_review")
	case errors.Is(err, actions.ErrStocktakeNotFound):
		return web.Abortf(404, "stocktake_not_found")
	case errors.Is(err, actions.ErrStocktakeConflict):
		return web.Abortf(409, "idempotency_conflict")
	case errors.Is(err, actions.ErrStocktakeState):
		return web.Abortf(409, "stocktake_state")
	case errors.Is(err, actions.ErrStocktakeStockChanged):
		return web.Abortf(409, "stock_changed")
	case errors.Is(err, actions.ErrStocktakeIncomplete):
		return web.Abortf(422, "stocktake_incomplete")
	case errors.Is(err, actions.ErrStocktakeInput), errors.Is(err, actions.ErrReceiptKey):
		return web.Abortf(422, "invalid_stocktake")
	}
	return web.Fail(err)
}
