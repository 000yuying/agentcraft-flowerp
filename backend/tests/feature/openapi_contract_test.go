package feature_test

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"app/bootstrap"
	"go.laravel.com/laraveltest"
)

type contractRoute struct {
	URI     string   `json:"uri"`
	Methods []string `json:"methods"`
}

type contractOperations map[string]bool

func TestOpenAPIContract(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		OpenAPI string                                `json:"openapi"`
		Paths   map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.1.") {
		t.Fatalf("OpenAPI 版本必須為 3.1.x，實際為 %q", spec.OpenAPI)
	}
	if len(spec.Paths) == 0 {
		t.Fatal("OpenAPI 缺少 paths")
	}

	// 直接建立正式應用程式，未使用 tests.New 或 RefreshDatabase；路由列舉不執行 handler 或資料庫查詢。
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync",
		"BROADCAST_CONNECTION": "discard", "WORKFLOW_STORE": "memory", "OTEL_SDK_DISABLED": "true",
	}))
	result := client.Command("route:list --json").AssertSuccessful()
	var routes []contractRoute
	if err := json.Unmarshal([]byte(result.Stdout), &routes); err != nil {
		t.Fatalf("無法解析實際路由：%v\n%s", err, result.Stdout)
	}
	actual := registeredJSONOperations(routes)
	documented := contractOperations{}
	for path, item := range spec.Paths {
		for method := range item {
			switch method {
			case "get", "put", "post", "delete", "patch", "head", "options", "trace":
				documented[contractOperation(method, path)] = true
			}
		}
	}
	missing, extra := contractDifferences(actual, documented)
	if len(missing)+len(extra) > 0 {
		t.Fatalf("實作有、規格沒有：%v\n規格有、實作沒有：%v", missing, extra)
	}
	t.Logf("已比對 %d 個實際 JSON API 操作", len(actual))
}

func registeredJSONOperations(routes []contractRoute) contractOperations {
	operations := contractOperations{}
	for _, route := range routes {
		// /docs、/docs/openapi.json 與文件資產是規格展示／下載，非業務 JSON API，排除以免規格自我引用。
		// /api/ 全部納入；框架 /broadcasting/auth 雖在 Web 群組，仍回傳 JSON，亦納入。
		// 排除沒有方法或含 {fallback...} 的框架 fallback，及自動 HEAD／OPTIONS；不依 handler 名稱排除。
		if (!strings.HasPrefix(route.URI, "/api/") && route.URI != "/broadcasting/auth") || len(route.Methods) == 0 || strings.Contains(route.URI, "{fallback...") {
			continue
		}
		for _, method := range route.Methods {
			if strings.EqualFold(method, "HEAD") || strings.EqualFold(method, "OPTIONS") {
				continue
			}
			operations[contractOperation(method, route.URI)] = true
		}
	}
	return operations
}

func contractOperation(method, path string) string {
	return strings.ToUpper(method) + " " + strings.ReplaceAll(path, "...}", "}")
}

func contractDifferences(actual, documented contractOperations) (missing, extra []string) {
	for operation := range actual {
		if !documented[operation] {
			missing = append(missing, operation)
		}
	}
	for operation := range documented {
		if !actual[operation] {
			extra = append(extra, operation)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	return
}

func TestOpenAPIContractDifferences(t *testing.T) {
	for _, tc := range []struct {
		name               string
		actual, documented contractOperations
		missing, extra     []string
	}{
		{"規格缺少", contractOperations{"GET /api/new": true}, contractOperations{}, []string{"GET /api/new"}, nil},
		{"規格多出", contractOperations{}, contractOperations{"POST /api/old": true}, nil, []string{"POST /api/old"}},
		{"一致", contractOperations{"GET /api/products": true}, contractOperations{"GET /api/products": true}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			missing, extra := contractDifferences(tc.actual, tc.documented)
			if !reflect.DeepEqual(missing, tc.missing) || !reflect.DeepEqual(extra, tc.extra) {
				t.Fatalf("差異不符：缺少 %v，多出 %v", missing, extra)
			}
		})
	}
}

func TestOpenAPIContractRouteFiltering(t *testing.T) {
	got := registeredJSONOperations([]contractRoute{
		{"/api/items/{id...}", []string{"get", "HEAD", "OPTIONS"}},
		{"/api/{fallback...}", []string{"GET"}}, {"/api/empty", nil},
		{"/docs", []string{"GET"}}, {"/docs/openapi.json", []string{"GET"}}, {"/docs/assets/{asset}", []string{"GET"}},
		{"/inventory", []string{"GET"}}, {"/broadcasting/auth", []string{"POST"}},
	})
	want := contractOperations{"GET /api/items/{id}": true, "POST /broadcasting/auth": true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("路由篩選不符：%v", got)
	}
}

func TestOpenAPISessionAuthenticationContract(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			Security  []map[string][]string `json:"security"`
			Responses map[string]struct {
				Content map[string]struct {
					Schema struct {
						Required []string `json:"required"`
					} `json:"schema"`
				} `json:"content"`
			} `json:"responses"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	session := spec.Paths["/api/session"]
	if session["post"].Security == nil || len(session["post"].Security) != 0 {
		t.Fatal("登入必須明確允許未驗證請求")
	}
	security := session["delete"].Security
	if len(security) != 1 {
		t.Fatal("登出必須驗證目前 Bearer Token")
	}
	if _, ok := security[0]["bearerAuth"]; !ok {
		t.Fatal("登出缺少 Bearer 驗證契約")
	}
	required := session["post"].Responses["200"].Content["application/json"].Schema.Required
	for _, field := range []string{"token", "expires_at", "user"} {
		found := false
		for _, actual := range required {
			if actual == field {
				found = true
			}
		}
		if !found {
			t.Errorf("登入回應缺少必要欄位 %s", field)
		}
	}
}
