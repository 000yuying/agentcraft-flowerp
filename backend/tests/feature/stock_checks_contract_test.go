package feature_test

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"app/actions"
	"app/handlers/stockchecks"
)

func TestOpenAPIStockCheckSchema(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Responses map[string]json.RawMessage `json:"responses"`
			Security  []map[string][]string      `json:"security"`
		} `json:"paths"`
		Components struct {
			Schemas map[string]struct {
				Required   []string `json:"required"`
				Properties map[string]struct {
					Type json.RawMessage `json:"type"`
					Enum []string        `json:"enum"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	op := spec.Paths["/api/stock-checks"]["post"]
	for _, status := range []string{"200", "400", "401", "404", "409", "413", "422", "500"} {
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
	for schemaName, typ := range map[string]reflect.Type{
		"StockCheckLine":   reflect.TypeOf(actions.IssueCheck{}),
		"StockCheckResult": reflect.TypeOf(stockchecks.Result{}),
	} {
		schema := spec.Components.Schemas[schemaName]
		var fields []string
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			tag := strings.Split(field.Tag.Get("json"), ",")
			fields = append(fields, tag[0])
			prop, ok := schema.Properties[tag[0]]
			if !ok {
				t.Fatalf("%s 缺少欄位 %s", schemaName, tag[0])
			}
			stringy := field.Type.Kind() == reflect.String || (len(tag) > 1 && tag[1] == "string")
			if stringy && string(prop.Type) != `"string"` {
				t.Fatalf("%s.%s 必須為字串", schemaName, tag[0])
			}
		}
		required := append([]string{}, schema.Required...)
		sort.Strings(fields)
		sort.Strings(required)
		if !reflect.DeepEqual(fields, required) || len(schema.Properties) != len(fields) {
			t.Fatalf("%s 欄位不一致：實作 %v，規格必填 %v", schemaName, fields, required)
		}
	}
	status := spec.Components.Schemas["StockCheckLine"].Properties["status"].Enum
	if !reflect.DeepEqual(status, []string{actions.IssueOK, actions.IssueLowStock, actions.IssueInsufficient}) {
		t.Fatalf("狀態列舉不一致：%v", status)
	}
}
