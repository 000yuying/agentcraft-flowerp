package feature_test

import (
	"app/bootstrap"
	"app/models"
	"testing"

	"go.laravel.com/laraveltest"
)

func TestInventoryOverviewHTTPInputWithoutDatabase(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "memory", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync",
		"BROADCAST_CONNECTION": "discard", "WORKFLOW_STORE": "memory", "OTEL_SDK_DISABLED": "true",
	}))
	client.GetJSON("/api/inventory-overview").AssertStatus(401)
	client.WithToken("invalid-token").GetJSON("/api/inventory-overview").AssertStatus(401)
	for _, role := range []string{"viewer", "operator"} {
		browser := client.ActingAs(&models.User{ID: 1, InventoryRole: role})
		for _, query := range []string{"low_stock=1", "low_stock=TRUE", "low_stock=x%27", "page=0", "page=-1", "page=1.5", "page=1000001", "page=999999999999999999999", "limit=0", "limit=101", "limit=abc"} {
			browser.GetJSON("/api/inventory-overview?" + query).AssertStatus(422)
		}
	}
}
