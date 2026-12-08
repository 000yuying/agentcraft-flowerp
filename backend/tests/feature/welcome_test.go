package feature_test

import (
	"os"
	"testing"

	"app/bootstrap"
	"go.laravel.com/laraveltest"
)

func pageClient(t *testing.T, environment string) *laraveltest.Client {
	return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV": environment, "APP_URL": "http://example.com", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync", "BROADCAST_CONNECTION": "discard", "WORKFLOW_STORE": "memory", "OTEL_SDK_DISABLED": "true",
	}))
}

func TestHomeAndNotFound(t *testing.T) {
	client := pageClient(t, "testing")
	client.Get("/").AssertOK().AssertSee(`<div id="app">`)
	client.Get("/unknown-page").AssertStatus(404).AssertSee("找不到頁面").AssertSee(`href="/"`).AssertSee("回首頁")
}

func TestSwaggerDocumentation(t *testing.T) {
	client := pageClient(t, "testing")
	client.Get("/docs").AssertOK().AssertSee("/docs/assets/swagger-ui-bundle.js").AssertSee("/docs/openapi.json").AssertDontSee("https://")
	data, err := os.ReadFile("../../../docs/api/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/docs/openapi.json").AssertOK().AssertHeader("Content-Type", "application/json").AssertSee(string(data))
	for _, path := range []string{"swagger-ui.css", "swagger-ui-bundle.js", "LICENSE", "NOTICE"} {
		client.Get("/docs/assets/" + path).AssertOK()
	}
	client.Get("/docs/assets/unknown.map").AssertStatus(404)
}

func TestSwaggerDisabledInProduction(t *testing.T) {
	client := pageClient(t, "production")
	for _, path := range []string{"/docs", "/docs/openapi.json", "/docs/assets/swagger-ui.css", "/docs/assets/swagger-ui-bundle.js"} {
		client.Get(path).AssertStatus(404).AssertSee("回首頁")
	}
}
