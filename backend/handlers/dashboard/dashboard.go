package dashboard

import (
	"app/actions"
	orders "app/support/receiptorders"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"math/big"
	"time"
)

func Index(r *web.Request) *web.Response {
	today := date.Now(r).In(orders.Taipei).Format("2006-01-02")
	summary, err := db.SelectOne[struct {
		ProductCount  int64  `json:"product_count"`
		LowStockCount int64  `json:"low_stock_count"`
		TodayOrders   int64  `json:"today_orders"`
		TodayQuantity string `json:"today_quantity"`
		PendingOrders int64  `json:"pending_orders"`
	}](r, `select (select count(*) from products) as product_count,(select count(*) from products where stock<=reorder_level) as low_stock_count,(select count(*) from receipt_orders where status='received' and (received_at at time zone 'Asia/Taipei')::date=?::date) as today_orders,(select coalesce(sum(quantity),0)::text from stock_receipts where (created_at at time zone 'Asia/Taipei')::date=?::date) as today_quantity,(select count(*) from receipt_orders where status='pending') as pending_orders`, today, today)
	if err != nil {
		return web.Fail(err)
	}
	daily, err := db.Select[orders.Day](r, `select to_char(created_at at time zone 'Asia/Taipei','YYYY-MM-DD') as date,sum(quantity)::text as quantity from stock_receipts where (created_at at time zone 'Asia/Taipei')::date between ?::date-29 and ?::date group by 1 order by 1`, today, today)
	if err != nil {
		return web.Fail(err)
	}
	values := map[string]string{}
	total := new(big.Int)
	for _, d := range daily {
		values[d.Date] = d.Quantity
		n, ok := new(big.Int).SetString(d.Quantity, 10)
		if ok {
			total.Add(total, n)
		}
	}
	average := new(big.Rat).SetFrac(total, big.NewInt(30)).FloatString(2)
	categories, err := db.Select[struct {
		Category   string  `json:"category"`
		Quantity   string  `json:"quantity"`
		Percentage float64 `json:"percentage"`
	}](r, `select category,sum(stock)::text as quantity,coalesce(round(100.0*sum(stock)/nullif(sum(sum(stock)) over(),0),2),0)::float8 as percentage from products group by category order by category`)
	if err != nil {
		return web.Fail(err)
	}
	low, err := db.Select[struct {
		ID           int64  `json:"id"`
		SKU          string `json:"sku"`
		Name         string `json:"name"`
		Stock        string `json:"stock"`
		ReorderLevel string `json:"reorder_level"`
	}](r, `select id,sku,name,stock::text,reorder_level::text from products where stock<=reorder_level order by case when reorder_level=0 then 0 else stock::numeric/reorder_level end,stock,id limit 10`)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := db.Select[actions.Order](r, actions.OrderSelect+" order by o.created_at desc,o.id desc limit 10")
	if err != nil {
		return web.Fail(err)
	}
	activity, err := db.Select[struct {
		Number   string    `json:"number"`
		Actor    string    `json:"actor"`
		Event    string    `json:"event"`
		Quantity string    `json:"quantity"`
		At       time.Time `json:"at"`
	}](r, `select * from (select o.number,u.name as actor,'created' as event,(select coalesce(sum(expected_quantity),0)::text from receipt_order_lines where order_id=o.id) as quantity,o.created_at as at from receipt_orders o join users u on u.id=o.user_id union all select o.number,u.name as actor,'received' as event,(select coalesce(sum(received_quantity),0)::text from receipt_order_lines where order_id=o.id) as quantity,o.received_at as at from receipt_orders o join users u on u.id=o.received_by where o.status='received') events order by at desc,number desc,event limit 10`)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := db.SelectOne[struct {
		All      int64 `json:"all"`
		Pending  int64 `json:"pending"`
		Received int64 `json:"received"`
	}](r, "select count(*) as all,count(*) filter(where status='pending') as pending,count(*) filter(where status='received') as received from receipt_orders")
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"data": map[string]any{"summary": summary, "daily": orders.Days(date.Now(r), values), "average": average, "categories": categories, "low_stock": low, "recent_orders": recent, "activities": activity, "counts": counts}})
}
