package suppliers

import (
	"errors"
	"slices"
	"strings"
	"unicode"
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

type SimilarSupplier struct {
	ID        int64   `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	TaxID     *string `json:"tax_id"`
	Status    string  `json:"status"`
	SameName  bool    `json:"similar_name"`
	SameTaxID bool    `json:"same_tax_id"`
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

// Similar 供儲存前提醒可能重複，不阻擋建立或修改。
func Similar(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		Name    string `json:"name"`
		TaxID   string `json:"tax_id"`
		Exclude string `json:"exclude_id"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.ToLower(strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) {
			return -1
		}
		return c
	}, q.Name))
	if (name == "" && q.TaxID == "") || utf8.RuneCountInString(q.Name) > 255 || len(q.TaxID) > 8 || len(q.Exclude) > 18 || strings.Trim(q.Exclude, "0123456789") != "" {
		return web.Abort(422)
	}
	// 單一字只比對完全相同，避免幾乎每家都被列出。
	rows, err := db.Select[SimilarSupplier](r, `select * from (select s.id,s.code,s.name,s.tax_id,s.status,(?<>'' and (n.name=? or (char_length(?)>1 and char_length(n.name)>1 and (position(? in n.name)>0 or position(n.name in ?)>0)))) as same_name,(?<>'' and coalesce(s.tax_id,'')=?) as same_tax_id from suppliers s cross join lateral (select lower(regexp_replace(s.name,'[[:space:]]','','g')) as name) n where s.id<>coalesce(nullif(?,'')::bigint,0)) m where same_name or same_tax_id order by same_tax_id desc,id limit 10`, name, name, name, name, name, q.TaxID, q.TaxID, q.Exclude)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": rows})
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
