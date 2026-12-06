package inventory

import (
	"go.laravel.com/web"
	"path/filepath"
	"regexp"
)

var assetName = regexp.MustCompile(`^[A-Za-z0-9_-]+\.(js|css)$`)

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
