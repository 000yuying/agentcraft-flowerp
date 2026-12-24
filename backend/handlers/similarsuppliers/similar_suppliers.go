package similarsuppliers

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

type SimilarSupplier struct {
	ID        int64   `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	TaxID     *string `json:"tax_id"`
	Status    string  `json:"status"`
	SameName  bool    `json:"similar_name"`
	SameTaxID bool    `json:"same_tax_id"`
}

// Index 供儲存前提醒可能重複，不阻擋建立或修改。
func Index(r *web.Request) *web.Response {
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
