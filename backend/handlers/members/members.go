package members

import (
	"errors"
	"strconv"

	"app/actions"
	"app/support/permissions"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Role  string `json:"role"`
		Page  string `json:"page"`
		Limit string `json:"limit"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if _, ok := permissions.Find(q.Role); q.Role != "" && !ok {
		return web.Abort(422)
	}
	page, limit := 1, 50
	for _, field := range []struct {
		value  string
		target *int
		max    int
	}{{q.Page, &page, 1000000}, {q.Limit, &limit, 100}} {
		if field.value == "" {
			continue
		}
		n, err := strconv.Atoi(field.value)
		if err != nil || n < 1 || n > field.max {
			return web.Abort(422)
		}
		*field.target = n
	}
	rows, total, err := actions.Members(r, q.Role, limit, (page-1)*limit)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []actions.Member{}
	}
	return web.JSON(map[string]any{"data": rows, "pagination": map[string]any{"page": page, "per_page": limit, "total": total}}).WithHeader("Cache-Control", "no-store")
}

func Result(member actions.Member, err error) *web.Response {
	switch {
	case err == nil:
		return web.JSON(map[string]any{"data": member}).WithHeader("Cache-Control", "no-store")
	case errors.Is(err, actions.ErrMemberForbidden):
		return web.Abortf(403, "permission_denied")
	case errors.Is(err, actions.ErrMemberSelf):
		return web.Abortf(403, "member_self_change")
	case errors.Is(err, actions.ErrMemberProtected):
		return web.Abortf(403, "demo_account_protected")
	case errors.Is(err, actions.ErrMemberNotFound):
		return web.Abortf(404, "member_not_found")
	case errors.Is(err, actions.ErrLastManager):
		return web.Abortf(409, "last_manager")
	case errors.Is(err, actions.ErrMemberInput):
		return web.Abortf(422, "invalid_member")
	}
	return web.Fail(err)
}
