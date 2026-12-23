package inventory

import (
	"go.laravel.com/web"
	"path/filepath"
	"regexp"
)

var assetName = regexp.MustCompile(`^[A-Za-z0-9_-]+\.(js|css|woff2)$`)

// photoName 只接受商品照片的檔名（小寫英數與連字號加 .webp），
// 不含斜線或點點，因此無法跳出 dist/products，也不提供目錄列表。
var photoName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*\.webp$`)

func Index(*web.Request) *web.Response {
	return web.File("../frontend/dist/index.html").WithHeader("Cache-Control", "no-store")
}
func Asset(r *web.Request) *web.Response {
	name := r.PathValue("asset")
	if !assetName.MatchString(name) {
		return web.Abort(404)
	}
	return web.File(filepath.Join("../frontend/dist/assets", name))
}

// ProductPhoto 提供 Vite 從 public/products 複製到 dist/products 的商品照片（ERP-S018）。
// 檔名沒有雜湊值，快取一天後以 Last-Modified 重新驗證，替換照片最晚一天生效。
func ProductPhoto(r *web.Request) *web.Response {
	name := r.PathValue("photo")
	if !photoName.MatchString(name) {
		return web.Abort(404)
	}
	return web.File(filepath.Join("../frontend/dist/products", name)).
		WithHeader("Content-Type", "image/webp").
		WithHeader("Cache-Control", "public, max-age=86400").
		WithHeader("X-Content-Type-Options", "nosniff")
}
