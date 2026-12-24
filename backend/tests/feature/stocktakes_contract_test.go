package feature_test

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"app/actions"
)

// TestOpenAPIStocktakeSchemas 確認盤點回應的欄位名稱與 OpenAPI schema 一致，避免改了 struct 忘了改契約。
func TestOpenAPIStocktakeSchemas(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	for name, typ := range map[string]reflect.Type{
		"Stocktake":            reflect.TypeOf(actions.Stocktake{}),
		"StocktakeLine":        reflect.TypeOf(actions.StocktakeLine{}),
		"StocktakeInput":       reflect.TypeOf(actions.StocktakeInput{}),
		"StocktakeCountInput":  reflect.TypeOf(actions.CountInput{}),
		"StocktakeReviewInput": reflect.TypeOf(actions.ReviewInput{}),
	} {
		fields := []string{}
		for i := 0; i < typ.NumField(); i++ {
			fields = append(fields, strings.Split(typ.Field(i).Tag.Get("json"), ",")[0])
		}
		documented := []string{}
		for key := range spec.Components.Schemas[name].Properties {
			documented = append(documented, key)
		}
		sort.Strings(fields)
		sort.Strings(documented)
		if !reflect.DeepEqual(fields, documented) {
			t.Fatalf("%s 欄位不一致：實作 %v，契約 %v", name, fields, documented)
		}
	}
}
