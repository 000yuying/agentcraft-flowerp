package suppliers

import (
	"errors"
	"slices"
	"unicode/utf8"

	"app/actions"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type Counts struct {
	InUse    int64 `json:"in_use"`
	Watch    int64 `json:"watch"`
	Inactive int64 `json:"inactive"`
}

// Index 未帶參數時回傳全部供應商，入庫單等下拉選單依賴此行為。
func Index(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Status string `json:"status"`
		Search string `json:"q"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains([]string{"", "in_use", "active", "watch", "inactive"}, q.Status) || utf8.RuneCountInString(q.Search) > 100 {
		return web.Abort(422)
	}
	counts, err := db.SelectOne[Counts](r, "select count(*) filter(where status<>'inactive') as in_use,count(*) filter(where status='watch') as watch,count(*) filter(where status='inactive') as inactive from suppliers")
	if err != nil {
		return web.Fail(err)
	}
	// 以 position 比對，避免使用者輸入的 % 與 _ 被當成萬用字元。
	rows, err := db.Select[actions.Supplier](r, actions.SupplierSelect+` where (?='' or (?='in_use' and s.status<>'inactive') or s.status=?) and (?='' or position(lower(?) in lower(s.name))>0 or position(? in coalesce(s.tax_id,''))>0 or exists(select 1 from supplier_products l join products p on p.id=l.product_id where l.supplier_id=s.id and position(lower(?) in lower(p.name))>0)) order by s.code`, q.Status, q.Status, q.Status, q.Search, q.Search, q.Search, q.Search)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows, "counts": counts})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.FindSupplier(r, int64(id))
	return result(s, err)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Bind[actions.SupplierInput]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.CreateSupplier(r, models.CurrentUser(r).ID, r.Header.Get("Idempotency-Key"), input)
	return result(s, err)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[actions.SupplierUpdate]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.UpdateSupplier(r, models.CurrentUser(r).ID, int64(id), input)
	return result(s, err)
}

func result(s actions.SupplierDetail, err error) *web.Response {
	if err == nil {
		return web.JSON(map[string]any{"data": s})
	}
	if field, ok := errors.AsType[*actions.SupplierFieldError](err); ok {
		return web.Invalid(field.Field, field.Message)
	}
	for target, status := range map[error]int{
		actions.ErrSupplierForbidden:       403,
		actions.ErrSupplierNotFound:        404,
		actions.ErrSupplierProductNotFound: 404,
		actions.ErrSupplierKeyConflict:     409,
		actions.ErrSupplierState:           409,
		actions.ErrSupplierKey:             422,
	} {
		if errors.Is(err, target) {
			return web.Abortf(status, "%s", target.Error())
		}
	}
	return web.Fail(err)
}
