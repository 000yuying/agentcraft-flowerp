package feature_test

import (
	"path/filepath"
	"testing"

	"app/tests"
)

// 建置後的樣式、程式與字型都要能下載；其他副檔名與不存在的檔案回 404。
func TestInventoryAssetsServed(t *testing.T) {
	client := tests.New(t)
	for _, extension := range []string{"js", "css", "woff2"} {
		files, err := filepath.Glob("../../../frontend/dist/assets/*." + extension)
		if err != nil || len(files) == 0 {
			t.Fatalf("請先在 frontend 執行 npm run build：找不到 %s 檔", extension)
		}
		client.Get("/inventory/assets/" + filepath.Base(files[0])).AssertOK()
	}
	client.Get("/inventory/assets/missing.woff2").AssertStatus(404)
	client.Get("/inventory/assets/secret.txt").AssertStatus(404)
}
