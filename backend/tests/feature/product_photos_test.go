package feature_test

import (
	"os"
	"testing"
)

// ERP-S021：建置後的商品照片由 Go 伺服器提供，只開放 dist/products 內的 WebP。
func TestProductPhotosServed(t *testing.T) {
	data, err := os.ReadFile("../../../frontend/dist/products/chocolate.webp")
	if err != nil {
		t.Fatalf("請先在 frontend 執行 npm run build：%v", err)
	}
	client := pageClient(t, "production")
	client.Get("/inventory/products/chocolate.webp").AssertOK().
		AssertHeader("Content-Type", "image/webp").
		AssertHeader("Cache-Control", "public, max-age=86400").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeaderMissing("Content-Disposition")
	if res := client.Get("/inventory/products/chocolate.webp"); res.Body != string(data) {
		t.Fatalf("照片內容與 dist 檔案不同：%d／%d 位元組", len(res.Body), len(data))
	}
}

func TestProductPhotosRejectUnknownAndTraversal(t *testing.T) {
	client := pageClient(t, "production")
	for _, path := range []string{
		"/inventory/products/",
		"/inventory/products",
		"/inventory/products/missing.webp",
		"/inventory/products/chocolate.png",
		"/inventory/products/Chocolate.webp",
		"/inventory/products/.webp",
		"/inventory/products/..%2Findex.html",
		"/inventory/products/..%2F..%2F..%2Fbackend%2Fgo.mod",
		"/inventory/products/%2E%2E%2Fassets",
		"/inventory/products/../index.html",
		"/inventory/products/chocolate.webp%00.js",
		"/inventory/products/sub/chocolate.webp",
	} {
		// 404 頁會回顯網址，因此以檔案內容判斷：不得回傳照片、目錄列表或 dist／backend 的其他檔案。
		client.Get(path).AssertStatus(404).
			AssertDontSee("RIFF").
			AssertDontSee(`<a href="chocolate.webp">`).
			AssertDontSee("/inventory/assets/index-").
			AssertDontSee("module app")
	}
}
