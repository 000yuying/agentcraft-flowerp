package purchaseorders

import (
	"errors"
	"slices"
	"strconv"

	"app/actions"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type Counts struct {
	All             int64 `json:"all"`
	Draft           int64 `json:"draft"`
	PendingApproval int64 `json:"pending_approval"`
	Approved        int64 `json:"approved"`
	Rejected        int64 `json:"rejected"`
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
	limit, page := 50, 1
	if q.Limit != "" {
		limit, err = strconv.Atoi(q.Limit)
		if err != nil || limit < 1 || limit > 100 {
			return web.Abort(422)
		}
	}
	if q.Page != "" {
		page, err = strconv.Atoi(q.Page)
		if err != nil || page < 1 || page > 1000000 {
			return web.Abort(422)
		}
	}
	if !slices.Contains([]string{"", "draft", "pending_approval", "approved", "rejected"}, q.Status) {
		return web.Abort(422)
	}
	counts, err := db.SelectOne[Counts](r, "select count(*) as all,count(*) filter(where status='draft') as draft,count(*) filter(where status='pending_approval') as pending_approval,count(*) filter(where status='approved') as approved,count(*) filter(where status='rejected') as rejected from purchase_orders")
	if err != nil {
		return web.Fail(err)
	}
	total := map[string]int64{"": counts.All, "draft": counts.Draft, "pending_approval": counts.PendingApproval, "approved": counts.Approved, "rejected": counts.Rejected}[q.Status]
	order := " order by o.id desc"
	if q.Status == "pending_approval" {
		order = " order by o.submitted_at,o.id"
	}
	rows, err := db.Select[actions.PurchaseOrder](r, actions.PurchaseOrderSelect+" where (?='' or o.status=?)"+order+" limit ? offset ?", q.Status, q.Status, limit, (page-1)*limit)
	if err != nil {
		return web.Fail(err)
	}
	for i := range rows {
		if err := rows[i].FillApprovalReasons(); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"data": rows, "counts": counts, "pagination": map[string]any{"page": page, "per_page": limit, "total": total}})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.FindPurchaseOrder(r, int64(id))
	return Result(o, err)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.PurchaseOrderInput]()
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.CreatePurchaseOrder(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return Result(o, err)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[actions.PurchaseOrderUpdate]()
	if err != nil {
		return web.Fail(err)
	}
	o, err := actions.UpdatePurchaseOrder(r, models.CurrentUser(r).ID, int64(id), input)
	return Result(o, err)
}

// Result 以錯誤值本身作為穩定的回應代碼。
func Result(o actions.PurchaseOrder, err error) *web.Response {
	if err == nil {
		return web.JSON(map[string]any{"data": o})
	}
	for status, known := range map[int][]error{
		403: {actions.ErrPurchaseForbidden, actions.ErrPurchaseNotCreator, actions.ErrApprovalForbidden, actions.ErrSelfApproval, actions.ErrApprovalLimit},
		404: {actions.ErrPurchaseNotFound},
		409: {actions.ErrPurchaseKeyConflict, actions.ErrPurchaseState},
		422: {actions.ErrPurchaseInput, actions.ErrPurchasePriceRequired},
	} {
		for _, target := range known {
			if errors.Is(err, target) {
				return web.Abortf(status, "%s", target.Error())
			}
		}
	}
	if errors.Is(err, actions.ErrReceiptKey) {
		return web.Abortf(422, "invalid_purchase_order")
	}
	return web.Fail(err)
}
