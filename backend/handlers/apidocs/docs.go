package apidocs

import "go.laravel.com/web"

func Index(*web.Request) *web.Response {
	return web.HTML(`<!doctype html><html lang="zh-Hant"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>FlowERP API 文件</title><link rel="stylesheet" href="/docs/assets/swagger-ui.css"></head><body><div id="swagger-ui"></div><script src="/docs/assets/swagger-ui-bundle.js"></script><script>SwaggerUIBundle({url:'/docs/openapi.json',dom_id:'#swagger-ui',persistAuthorization:false,validatorUrl:null});</script></body></html>`)
}

func Show(*web.Request) *web.Response {
	return web.File("../docs/api/openapi.json").WithHeader("Content-Type", "application/json").WithHeader("Cache-Control", "no-store")
}

func Asset(r *web.Request) *web.Response {
	switch name := r.PathValue("asset"); name {
	case "swagger-ui.css", "swagger-ui-bundle.js", "LICENSE", "NOTICE":
		return web.File("resources/swagger-ui/" + name)
	default:
		return web.Abort(404)
	}
}
