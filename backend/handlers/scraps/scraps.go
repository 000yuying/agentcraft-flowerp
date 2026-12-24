package scraps

import (
	"app/actions"
	"app/models"
	scrapRules "app/support/scraps"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"strconv"
	"time"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.ScrapInput]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.RegisterScrap(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return result(s, err)
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.FindScrap(r, int64(id))
	return result(s, err)
}

func result(s actions.Scrap, err error) *web.Response {
	if err == nil {
		return web.JSON(map[string]any{"data": s})
	}
	switch {
	case errors.Is(err, actions.ErrScrapForbidden):
		return web.Abortf(403, "scrap_forbidden")
	case errors.Is(err, actions.ErrScrapConflict):
		return web.Abortf(409, "idempotency_conflict")
	case errors.Is(err, actions.ErrScrapInsufficient):
		return web.Abortf(409, "insufficient_stock")
	case errors.Is(err, actions.ErrScrapInput), errors.Is(err, actions.ErrScrapKey):
		return web.Abortf(422, "invalid_scrap")
	case errors.Is(err, actions.ErrScrapNotFound):
		return web.Abortf(404, "scrap_not_found")
	}
	return web.Fail(err)
}

type Summary struct {
	Count    int64 `json:"count"`
	Quantity int64 `json:"quantity,string"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Limit     string `json:"limit"`
		Page      string `json:"page"`
		ProductID string `json:"product_id"`
		Reason    string `json:"reason"`
		From      string `json:"date_from"`
		To        string `json:"date_to"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	limit, page, product := 50, 1, int64(0)
	if q.Limit != "" {
		if limit, err = strconv.Atoi(q.Limit); err != nil || limit < 1 || limit > 100 {
			return web.Abort(422)
		}
	}
	if q.Page != "" {
		if page, err = strconv.Atoi(q.Page); err != nil || page < 1 || page > 1000000 {
			return web.Abort(422)
		}
	}
	if q.ProductID != "" {
		if product, err = strconv.ParseInt(q.ProductID, 10, 64); err != nil || product < 1 {
			return web.Abort(422)
		}
	}
	if q.Reason != "" && !scrapRules.ValidReason(q.Reason) {
		return web.Abort(422)
	}
	for _, value := range []string{q.From, q.To} {
		if value != "" {
			if parsed, parseErr := time.Parse("2006-01-02", value); parseErr != nil || parsed.Year() < 1 {
				return web.Abort(422)
			}
		}
	}
	if q.From != "" && q.To != "" && q.From > q.To {
		return web.Abort(422)
	}
	where := " where (?::bigint=0 or s.product_id=?) and (?='' or s.reason=?) and (nullif(?,'')::date is null or s.created_at >= nullif(?,'')::date::timestamp at time zone 'Asia/Taipei') and (nullif(?,'')::date is null or s.created_at < (nullif(?,'')::date + interval '1 day') at time zone 'Asia/Taipei')"
	args := []any{product, product, q.Reason, q.Reason, q.From, q.From, q.To, q.To}
	summary, err := db.SelectOne[Summary](r, "select count(*) as count,coalesce(sum(s.quantity),0) as quantity from stock_scraps s"+where, args...)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[actions.Scrap](r, actions.ScrapSelect+where+" order by s.created_at desc,s.id desc limit ? offset ?", append(args, limit, (page-1)*limit)...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows, "summary": summary, "pagination": map[string]any{"page": page, "per_page": limit, "total": summary.Count}})
}
