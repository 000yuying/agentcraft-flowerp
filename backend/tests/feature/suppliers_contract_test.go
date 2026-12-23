package feature_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"app/actions"
	"app/handlers/similarsuppliers"
	"app/handlers/suppliers"
)

func TestOpenAPISupplierContract(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Security  []map[string][]string      `json:"security"`
			Responses map[string]json.RawMessage `json:"responses"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Required   []string `json:"required"`
				Properties map[string]struct {
					Enum []string `json:"enum"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	for operation, statuses := range map[string]string{
		"get /api/suppliers":         "200 401 403 422 500",
		"post /api/suppliers":        "200 400 401 403 404 409 422 429 500",
		"get /api/suppliers/similar": "200 401 403 422 500",
		"get /api/suppliers/{id}":    "200 401 403 404 500",
		"put /api/suppliers/{id}":    "200 400 401 403 404 409 422 429 500",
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
	for name, typ := range map[string]reflect.Type{
		"Supplier":        reflect.TypeFor[actions.Supplier](),
		"SupplierProduct": reflect.TypeFor[actions.SupplierProduct](),
		"SupplierCounts":  reflect.TypeFor[suppliers.Counts](),
		"SimilarSupplier": reflect.TypeFor[similarsuppliers.SimilarSupplier](),
	} {
		documented := spec.Components.Schemas[name]
		if len(documented.Properties) != typ.NumField() {
			t.Errorf("%s 欄位數量不一致", name)
		}
		for i := range typ.NumField() {
			field := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
			if _, ok := documented.Properties[field]; !ok || !slices.Contains(documented.Required, field) {
				t.Errorf("%s 缺少必填欄位 %s", name, field)
			}
		}
	}
	input := spec.Components.Schemas["SupplierInput"].Properties
	if !reflect.DeepEqual(input["payment_terms"].Enum, actions.SupplierPaymentTerms) || !reflect.DeepEqual(input["status"].Enum, actions.SupplierStatuses) {
		t.Error("付款條件或狀態列舉與實作不一致")
	}
}
