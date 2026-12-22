package inventory

import (
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

type OverviewProduct struct {
	ID                int64   `json:"id"`
	SKU               string  `json:"sku"`
	Name              string  `json:"name"`
	Stock             string  `json:"stock"`
	ReorderLevel      string  `json:"reorder_level"`
	InTransit         string  `json:"in_transit"`
	SuggestedQuantity string  `json:"suggested_quantity"`
	LowStock          bool    `json:"low_stock"`
	SupplierID        *int64  `json:"supplier_id"`
	SupplierName      *string `json:"supplier_name"`
}

func Overview(r *web.Request) *web.Response {
	q, err := r.Query[struct {
		LowStock string `json:"low_stock"`
		Page     string `json:"page"`
		Limit    string `json:"limit"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if q.LowStock != "" && q.LowStock != "true" && q.LowStock != "false" {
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
	where := " where (?='' or (p.stock<=p.reorder_level)= (?='true'))"
	total, err := db.SelectOne[struct{ Total int64 }](r, "select count(*) as total from products p"+where, q.LowStock, q.LowStock)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[OverviewProduct](r, `select p.id,p.sku,p.name,p.stock::text as stock,p.reorder_level::text as reorder_level,
 coalesce(t.quantity,0)::text as in_transit,
 greatest(p.reorder_level::numeric-p.stock-coalesce(t.quantity,0),0)::text as suggested_quantity,
 p.stock<=p.reorder_level as low_stock,p.supplier_id,s.name as supplier_name
 from products p left join suppliers s on s.id=p.supplier_id
 left join (select l.product_id,sum(greatest(l.expected_quantity-coalesce(l.received_quantity,0),0)::numeric) as quantity
 from receipt_order_lines l join receipt_orders o on o.id=l.order_id
 where o.status='pending' group by l.product_id) t on t.product_id=p.id`+where+" order by p.id limit ? offset ?", q.LowStock, q.LowStock, limit, int64(page-1)*int64(limit))
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []OverviewProduct{}
	}
	return web.JSON(map[string]any{"data": rows, "pagination": map[string]any{"page": page, "per_page": limit, "total": total.Total}}).WithHeader("Cache-Control", "no-store")
}
