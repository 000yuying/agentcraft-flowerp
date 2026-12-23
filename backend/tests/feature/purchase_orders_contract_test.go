package feature_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"app/actions"
	purchases "app/support/purchaseorders"
)

func TestOpenAPIPurchaseOrderContract(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	type schema struct {
		Required   []string `json:"required"`
		Properties map[string]struct {
			Enum []string `json:"enum"`
		} `json:"properties"`
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Security  []map[string][]string      `json:"security"`
			Responses map[string]json.RawMessage `json:"responses"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]schema `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	for operation, statuses := range map[string]string{
		"get /api/purchase-orders":                  "200 401 403 422 500",
		"post /api/purchase-orders":                 "200 400 401 403 404 409 422 429 500",
		"get /api/purchase-orders/{id}":             "200 401 403 404 500",
		"put /api/purchase-orders/{id}":             "200 400 401 403 404 409 422 429 500",
		"post /api/purchase-orders/{id}/submission": "200 400 401 403 404 409 422 429 500",
		"post /api/purchase-orders/{id}/approval":   "200 400 401 403 404 409 429 500",
		"post /api/purchase-orders/{id}/rejection":  "200 400 401 403 404 409 422 429 500",
	} {
		method, path, _ := strings.Cut(operation, " ")
		op := spec.Paths[path][method]
		for _, status := range strings.Fields(statuses) {
			if len(op.Responses[status]) == 0 {
				t.Errorf("%s 缺少回應 %s", operation, status)
			}
		}
		if len(op.Security) != 1 {
			t.Errorf("%s 必須記錄 Bearer 認證", operation)
		}
	}
	// 回應型別的 JSON 欄位必須與 schema 一一對應。
	for name, typ := range map[string]reflect.Type{
		"PurchaseOrder": reflect.TypeFor[actions.PurchaseOrder](),
		"PurchaseLine":  reflect.TypeFor[actions.PurchaseLine](),
		"PurchaseEvent": reflect.TypeFor[actions.PurchaseEvent](),
	} {
		documented := spec.Components.Schemas[name]
		if len(documented.Properties) != typ.NumField() {
			t.Errorf("%s 欄位數量不一致", name)
		}
		for i := range typ.NumField() {
			tag := typ.Field(i).Tag.Get("json")
			field := strings.Split(tag, ",")[0]
			if _, ok := documented.Properties[field]; !ok {
				t.Errorf("%s 缺少欄位 %s", name, field)
			}
			if !strings.Contains(tag, "omitempty") && !slices.Contains(documented.Required, field) {
				t.Errorf("%s 缺少必填欄位 %s", name, field)
			}
		}
	}
	reasons := spec.Components.Schemas["PurchaseRejection"].Properties["reason"].Enum
	if !reflect.DeepEqual(reasons, purchases.RejectionReasons) {
		t.Errorf("退回原因不一致：%v", reasons)
	}
}
