package feature_test

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"app/handlers/inventory"
)

func TestOpenAPIInventoryOverviewSchema(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Parameters []struct {
				Name string `json:"name"`
			} `json:"parameters"`
			Responses map[string]json.RawMessage `json:"responses"`
			Security  []map[string][]string      `json:"security"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Required   []string `json:"required"`
				Properties map[string]struct {
					Type json.RawMessage `json:"type"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	op := spec.Paths["/api/inventory-overview"]["get"]
	for _, status := range []string{"200", "401", "422", "500"} {
		if len(op.Responses[status]) == 0 {
			t.Fatalf("缺少回應 %s", status)
		}
	}
	if len(op.Security) != 1 {
		t.Fatal("必須記錄 Bearer 認證")
	}
	if _, ok := op.Security[0]["bearerAuth"]; !ok {
		t.Fatal("必須記錄 Bearer 認證")
	}
	names := []string{}
	for _, p := range op.Parameters {
		names = append(names, p.Name)
	}
	if !reflect.DeepEqual(names, []string{"low_stock", "page", "limit"}) {
		t.Fatalf("參數不一致：%v", names)
	}
	schema := spec.Components.Schemas["InventoryOverviewProduct"]
	typ := reflect.TypeOf(inventory.OverviewProduct{})
	if len(schema.Properties) != typ.NumField() || len(schema.Required) != typ.NumField() {
		t.Fatal("回應欄位數量不一致")
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		prop, ok := schema.Properties[name]
		if !ok {
			t.Fatalf("缺少欄位 %s", name)
		}
		required := false
		for _, r := range schema.Required {
			if r == name {
				required = true
			}
		}
		if !required {
			t.Fatalf("缺少必填欄位 %s", name)
		}
		if field.Type.Kind() == reflect.String && string(prop.Type) != `"string"` {
			t.Fatalf("%s 必須為字串", name)
		}
	}
}
