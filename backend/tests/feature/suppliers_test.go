package feature_test

import (
	"context"
	"fmt"
	"testing"

	"app/database/factories"
	"app/tests"
	"go.laravel.com/db"
)

type supplierBody struct {
	Data struct {
		ID       int64   `json:"id"`
		Code     string  `json:"code"`
		Name     string  `json:"name"`
		TaxID    *string `json:"tax_id"`
		Status   string  `json:"status"`
		Revision int64   `json:"revision"`
		Products []struct {
			ProductID int64  `json:"product_id"`
			UnitPrice string `json:"unit_price"`
			LeadDays  int64  `json:"lead_days"`
		} `json:"products"`
	} `json:"data"`
}

func supplierInput(name string, products ...map[string]any) map[string]any {
	list := []map[string]any{}
	return map[string]any{"name": name, "tax_id": "12345678", "phone": "02-0000-0000", "payment_terms": "net_30", "status": "active", "products": append(list, products...)}
}

func TestSupplierCreateShowUpdate(t *testing.T) {
	client := tests.New(t)
	operator := client.Create(factories.User)
	setOperator(t, client.Context(), operator.ID)
	product, err := db.SelectOne[struct{ ID int64 }](client.Context(), "insert into products(sku,name,stock) values ('SUP-ITEM','冷萃咖啡豆',0) returning id")
	if err != nil {
		t.Fatal(err)
	}
	api := client.ActingAs(&operator)
	input := supplierInput("  山嵐咖啡  ", map[string]any{"product_id": product.ID, "unit_price": 690, "lead_days": 0})
	delete(input, "status")

	api.WithHeader("Idempotency-Key", "short").PostJSON("/api/suppliers", input).AssertUnprocessable()
	create := api.WithHeader("Idempotency-Key", "test-order-101")
	created := create.PostJSON("/api/suppliers", input).AssertOK().JSON[supplierBody]().Data
	if created.Code != fmt.Sprintf("SUP-%04d", created.ID) || created.Name != "山嵐咖啡" || created.Status != "active" || created.Revision != 1 || len(created.Products) != 1 || created.Products[0].UnitPrice != "690" || created.Products[0].LeadDays != 0 {
		t.Fatalf("建立結果不符：%+v", created)
	}
	if replay := create.PostJSON("/api/suppliers", input).AssertOK().JSON[supplierBody]().Data; replay.ID != created.ID {
		t.Fatal("重送應回同一筆")
	}
	input["name"] = "別家"
	create.PostJSON("/api/suppliers", input).AssertStatus(409)
	client.AssertDatabaseCount("suppliers", 1)

	url := fmt.Sprintf("/api/suppliers/%d", created.ID)
	update := supplierInput("山嵐咖啡烘焙")
	update["status"], update["revision"] = "inactive", 1
	updated := api.PutJSON(url, update).AssertOK().JSON[supplierBody]().Data
	if updated.Status != "inactive" || updated.Revision != 2 || len(updated.Products) != 0 {
		t.Fatalf("修改結果不符：%+v", updated)
	}
	api.PutJSON(url, update).AssertStatus(409)
	api.GetJSON(url).AssertOK().AssertJSONPath("data.name", "山嵐咖啡烘焙")
	api.GetJSON("/api/suppliers/999999").AssertNotFound()
	update["revision"] = 2
	api.PutJSON("/api/suppliers/999999", update).AssertNotFound()
	delete(update, "products")
	api.PutJSON(url, update).AssertUnprocessable().AssertInvalid("products")
}

func TestSupplierInvalidInputRollsBack(t *testing.T) {
	client := tests.New(t)
	operator := client.Create(factories.User)
	setOperator(t, client.Context(), operator.ID)
	api := client.ActingAs(&operator).WithHeader("Idempotency-Key", "test-order-102")
	for field, value := range map[string]any{
		"name": "   ", "tax_id": "1234567", "phone": "", "payment_terms": "weekly", "status": "deleted",
		"products": []map[string]any{{"product_id": 1, "unit_price": 0, "lead_days": 1}},
	} {
		input := supplierInput("晨光烘焙")
		input[field] = value
		api.PostJSON("/api/suppliers", input).AssertUnprocessable().AssertInvalid(field)
	}
	input := supplierInput("晨光烘焙")
	input["tax_id"] = "1234567a"
	api.PostJSON("/api/suppliers", input).AssertUnprocessable().AssertInvalid("tax_id")
	// 缺交期不可默認為當天到貨。
	api.PostJSON("/api/suppliers", supplierInput("晨光烘焙", map[string]any{"product_id": 1, "unit_price": 1})).AssertUnprocessable().AssertInvalid("products")
	api.PostJSON("/api/suppliers", supplierInput("晨光烘焙", map[string]any{"product_id": 999999, "unit_price": 1, "lead_days": 1})).AssertNotFound()
	client.AssertDatabaseCount("suppliers", 0)
}

func TestSupplierPermissions(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/suppliers/1").AssertUnauthorized()
	client.GetJSON("/api/suppliers/similar?name=a").AssertUnauthorized()
	client.PostJSON("/api/suppliers", supplierInput("甲商行")).AssertUnauthorized()
	client.PutJSON("/api/suppliers/1", supplierInput("甲商行")).AssertUnauthorized()
	viewer := client.Create(factories.User)
	api := client.ActingAs(&viewer).WithHeader("Idempotency-Key", "test-order-103")
	api.GetJSON("/api/suppliers").AssertOK()
	api.PostJSON("/api/suppliers", supplierInput("甲商行")).AssertForbidden()
	api.PutJSON("/api/suppliers/1", supplierInput("甲商行")).AssertForbidden()
	client.AssertDatabaseCount("suppliers", 0)
}

func TestSupplierListSearchAndSimilar(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	// 第一筆模擬升級前只有代碼與名稱的資料。
	for _, query := range []string{
		"insert into suppliers(code,name) values ('A','晨光 烘焙')",
		"insert into suppliers(code,name,tax_id,status) values ('B','日日乳品','97531234','watch')",
		"insert into suppliers(code,name,tax_id,status) values ('C','北方堅果','55661234','inactive')",
		"insert into products(sku,name,stock) values ('MILK','燕麥奶 1L',0)",
		"insert into supplier_products(supplier_id,product_id,unit_price,lead_days) select s.id,p.id,115,2 from suppliers s,products p where s.code='B'",
	} {
		if _, err := db.Exec(client.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	api := client.ActingAs(&viewer)
	type list struct {
		Data []struct {
			Code string `json:"code"`
		} `json:"data"`
		Counts struct {
			InUse    int `json:"in_use"`
			Watch    int `json:"watch"`
			Inactive int `json:"inactive"`
		} `json:"counts"`
	}
	for query, want := range map[string]string{
		"": "ABC", "status=in_use": "AB", "status=active": "A", "status=watch": "B", "status=inactive": "C",
		"q=%E4%B9%B3%E5%93%81": "B", "q=5566": "C", "q=%E7%87%95%E9%BA%A5": "B", "q=%25": "",
	} {
		got := api.GetJSON("/api/suppliers?" + query).AssertOK().JSON[list]()
		codes := ""
		for _, row := range got.Data {
			codes += row.Code
		}
		if codes != want || got.Counts.InUse != 2 || got.Counts.Watch != 1 || got.Counts.Inactive != 1 {
			t.Errorf("%q：得到 %q %+v，預期 %q", query, codes, got.Counts, want)
		}
	}
	api.GetJSON("/api/suppliers?status=deleted").AssertUnprocessable()
	// 晨光烘焙坊
	similar := "/api/suppliers/similar?name=%E6%99%A8%E5%85%89%E7%83%98%E7%84%99%E5%9D%8A"
	api.GetJSON(similar).AssertOK().AssertJSONPath("data.0.code", "A").AssertJSONPath("data.0.similar_name", true).AssertJSONPath("data.0.same_tax_id", false).AssertJSONCount("data", 1)
	api.GetJSON("/api/suppliers/similar?tax_id=97531234").AssertOK().AssertJSONPath("data.0.code", "B").AssertJSONPath("data.0.same_tax_id", true).AssertJSONPath("data.0.similar_name", false)
	first, err := db.SelectOne[struct{ ID int64 }](client.Context(), "select id from suppliers where code='A'")
	if err != nil {
		t.Fatal(err)
	}
	api.GetJSON(fmt.Sprintf("%s&exclude_id=%d", similar, first.ID)).AssertOK().AssertJSONCount("data", 0)
	for _, query := range []string{"", "exclude_id=1", "name=a&exclude_id=x"} {
		api.GetJSON("/api/suppliers/similar?" + query).AssertUnprocessable()
	}
}

func setOperator(t *testing.T, ctx context.Context, id int64) {
	t.Helper()
	if _, err := db.Exec(ctx, "update users set inventory_role='operator' where id=?", id); err != nil {
		t.Fatal(err)
	}
}
