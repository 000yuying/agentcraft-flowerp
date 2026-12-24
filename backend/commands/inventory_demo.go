package commands

import (
	"app/support/inventory"
	"app/support/receiptorders"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"time"
)

func SeedDemo(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended('flowerp-demo-seed',0))"); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "insert into products(sku,name,stock) values ('DEMO-ERP-041','手沖濾紙 100 入',0),('DEMO-ERP-042','玻璃公道杯',0) on conflict(sku) do nothing"); err != nil {
			return err
		}
		suppliers := []string{"山嵐茶品供應", "晨光咖啡原料", "日常包材供應", "禾穀食品商行", "淨好清潔用品"}
		supplierIDs := make([]int64, 5)
		for i, name := range suppliers {
			code := fmt.Sprintf("DEMO-SUP-%02d", i+1)
			if _, err := db.Exec(ctx, "insert into suppliers(code,name) values (?,?) on conflict(code) do nothing", code, name); err != nil {
				return err
			}
			row, err := db.SelectOne[struct{ ID int64 }](ctx, "select id from suppliers where code=?", code)
			if err != nil {
				return err
			}
			supplierIDs[i] = row.ID
		}
		for zone := 0; zone < 4; zone++ {
			for slot := 1; slot <= 6; slot++ {
				if _, err := db.Exec(ctx, "insert into storage_locations(code,zone) values (?,?) on conflict(code) do nothing", fmt.Sprintf("%c-%02d", 'A'+zone, slot), fmt.Sprintf("%c 區", 'A'+zone)); err != nil {
					return err
				}
			}
		}
		names := [][]string{
			{"阿里山烏龍茶包", "日月潭紅茶包", "茉莉綠茶包", "四季春茶葉", "焙香鐵觀音", "冷泡青茶包", "桂花烏龍茶", "蜜香紅茶"},
			{"中焙咖啡豆", "深焙咖啡豆", "淺焙咖啡豆", "掛耳咖啡原味", "掛耳咖啡深焙", "義式配方豆", "低咖啡因豆", "冷萃咖啡包"},
			{"紙杯 12 盎司", "紙杯 16 盎司", "平口杯蓋", "熱飲杯蓋", "紙吸管", "木攪拌棒", "外帶紙袋", "牛皮紙杯套"},
			{"原味糖包", "二砂糖包", "燕麥餅乾", "奶油餅乾", "海鹽米果", "堅果隨手包", "可可脆片", "蜂蜜隨手包"},
			{"中性清潔劑", "食品級酒精", "洗手乳補充包", "廚房去油劑", "桌面清潔液", "垃圾袋", "擦手紙", "清潔海綿"},
		}
		categories := []string{"tea", "coffee", "packaging", "snack", "cleaning"}
		ids := make([]int64, 40)
		for group, items := range names {
			for j, name := range items {
				index := group*8 + j
				stock := int64(40 + index*7)
				if j == 0 {
					stock = int64(group * 2)
				}
				sku := fmt.Sprintf("DEMO-ERP-%03d", index+1)
				if _, err := db.Exec(ctx, "insert into products(sku,name,stock,reorder_level,supplier_id,category) values (?,?,?,20,?,?) on conflict(sku) do nothing", sku, name, stock, supplierIDs[group], categories[group]); err != nil {
					return err
				}
				row, err := db.SelectOne[struct{ ID int64 }](ctx, "select id from products where sku=?", sku)
				if err != nil {
					return err
				}
				ids[index] = row.ID
				// 合成進價，讓示範採購單選好供應商就能帶出單價。
				if _, err := db.Exec(ctx, "insert into supplier_products(supplier_id,product_id,unit_price,lead_days) values (?,?,?,3) on conflict do nothing", supplierIDs[group], row.ID, 60+(index*37)%340); err != nil {
					return err
				}
			}
		}
		secret := make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return err
		}
		hashed, err := hash.Make(ctx, hex.EncodeToString(secret))
		if err != nil {
			return err
		}
		if _, err = db.Exec(ctx, "insert into users(name,email,password,inventory_role,created_at,updated_at) values ('示範資料管理員','demo-seed@example.invalid',?,'viewer',current_timestamp,current_timestamp) on conflict(email) do nothing", hashed); err != nil {
			return err
		}
		actor, err := db.SelectOne[struct {
			ID    int64
			Role  string
			Token *string
		}](ctx, "select id,inventory_role as role,api_token_hash as token from users where email='demo-seed@example.invalid'")
		if err != nil {
			return err
		}
		if actor.Role != "viewer" || actor.Token != nil {
			return fmt.Errorf("示範專用使用者已被改動，停止初始化")
		}
		location, err := db.SelectOne[struct{ ID int64 }](ctx, "select id from storage_locations where code='A-01'")
		if err != nil {
			return err
		}
		now := date.Now(ctx).In(receiptorders.Taipei)
		for i := 0; i < 120; i++ {
			key := fmt.Sprintf("demo-s004-%03d", i)
			previous, err := db.Select[struct{ ID int64 }](ctx, "select id from receipt_orders where user_id=? and idempotency_key=?", actor.ID, key)
			if err != nil {
				return err
			}
			if len(previous) > 0 {
				continue
			}
			created := now.AddDate(0, 0, -29+i/4).Add(-time.Duration(i%4) * time.Minute)
			status := "received"
			if i == 108 || i == 112 || i == 116 || i == 119 {
				status = "pending"
			}
			row, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into receipt_orders(number,supplier_reference,user_id,supplier_id,status,note,idempotency_key,created_at) values (?,?,?,?,?,?,?,?) returning id", fmt.Sprintf("seed-temp-%03d", i), fmt.Sprintf("SUP-DEMO-%03d", i+1), actor.ID, supplierIDs[i%5], status, "合成示範到貨，請依現場實際數量點收。", key, created)
			if err != nil {
				return err
			}
			if _, err = db.Exec(ctx, "update receipt_orders set number=? where id=?", receiptorders.Number(created, row.ID), row.ID); err != nil {
				return err
			}
			var batch int64
			if status == "received" {
				created, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into receipt_order_batches(order_id,sequence,completed,user_id,created_at) values (?,1,true,?,?) returning id", row.ID, actor.ID, created)
				if err != nil {
					return err
				}
				batch = created.ID
			}
			for j := 0; j < 2; j++ {
				index := (i%5)*8 + 1 + (i+j)%7
				product := ids[index]
				expected := int64(5 + i%20 + j*3)
				line, err := db.SelectOne[struct{ ID int64 }](ctx, "insert into receipt_order_lines(order_id,product_id,expected_quantity) values (?,?,?) returning id", row.ID, product, expected)
				if err != nil {
					return err
				}
				if status == "pending" {
					continue
				}
				actual := expected
				if i%11 == 0 {
					actual--
				}
				condition := "good"
				if i%17 == 0 {
					condition = "box_damaged"
				}
				if i%29 == 0 && j == 1 {
					condition = "item_damaged"
				}
				p, err := db.SelectOne[struct{ Stock int64 }](ctx, "select stock from products where id=? for update", product)
				if err != nil {
					return err
				}
				after := p.Stock
				if condition != "item_damaged" {
					after, err = inventory.StockAfterReceipt(p.Stock, actual)
					if err != nil {
						return err
					}
					if _, err = db.Exec(ctx, "update products set stock=? where id=?", after, product); err != nil {
						return err
					}
					if _, err = db.Exec(ctx, "insert into stock_receipts(user_id,product_id,quantity,stock_after,idempotency_key,receipt_order_id,created_at) values (?,?,?,?,?,?,?)", actor.ID, product, actual, after, fmt.Sprintf("order:%d:%d", row.ID, line.ID), row.ID, created); err != nil {
						return err
					}
				}
				if _, err = db.Exec(ctx, "insert into receipt_order_batch_lines(batch_id,line_id,quantity,location_id,condition,stock_after) values (?,?,?,?,?,?)", batch, line.ID, actual, location.ID, condition, after); err != nil {
					return err
				}
				if _, err = db.Exec(ctx, "update receipt_order_lines set received_quantity=?,location_id=?,condition=?,stock_after=? where id=?", actual, location.ID, condition, after, line.ID); err != nil {
					return err
				}
			}
			if status == "received" {
				if _, err = db.Exec(ctx, "update receipt_orders set received_by=?,received_at=? where id=?", actor.ID, created, row.ID); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
