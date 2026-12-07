# flowerp

本專案用途與 Agent 協作開發紀錄見 docs/ai/ERP-S002.md。既有私人 Repository、任務編號與 spikes 試作保留；產品尚未完成。

目前採用方向：Laravel Go v0.2.0、Go 1.27.4、PostgreSQL 18.3。實際初始化位於 backend/；[決策及驗證](docs/adr/framework-initialization.md)列出成功項目與限制。舊候選說明屬歷史，已由本次人工指定取代。

操作方式見 backend/README.md；開發前先閱讀 AGENTS.md，涉及官方框架 API 時主動讀取附帶的 Agent Skills 與版本文件。

## ERP-S003 入庫操作

已新增 Vue 入庫介面與帳號登入；使用真實 PostgreSQL，非 Mock。先在 backend 的本機 .env 設定專用資料庫，依 backend/README.md 啟動；從根目錄執行 `npm ci --prefix frontend`、`npm run build --prefix frontend`，再於 backend 執行 `go run . migrate` 與 `go run . serve --host 127.0.0.1 --port 8035`。啟動成功後開啟 http://127.0.0.1:8035/inventory。

建立自己的入庫員：在 backend 執行 `go run . inventory:create-user`，互動輸入電子郵件、operator 角色及密碼；viewer 只能查詢。`go run . inventory:seed-demo` 會先確認再新增合成商品，保留既有庫存。沒有預設正式帳密。登入 Token 一小時到期；重新登入會撤銷舊 Token，登出立即撤銷目前 Token。

入庫頁可選商品及數量，完成後顯示後端庫存；連線結果不明時保留原冪等鍵，重新登入後可原鍵重試，避免重複入庫。不要為未知結果任意改鍵再送。驗證及限制見 docs/ai/ERP-S003.md；目前仍待人工驗收，尚未部署或完成整套 ERP。

## API 契約

API 規格位於 [docs/api/openapi.json](docs/api/openapi.json)，採 OpenAPI 3.1。於 `backend/` 執行不依賴資料庫的契約測試：

```sh
GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod go test ./tests/feature -run 'OpenAPI|Contract' -v
```

測試透過正式應用程式的 `route:list --json` 雙向核對路徑與方法，涵蓋 `/api/` 及框架 JSON 廣播授權 `/broadcasting/auth`；排除 fallback 與自動 HEAD／OPTIONS。此測試驗證路由覆蓋與規格版本，尚非完整請求／回應 schema 驗證或資料庫整合驗收。
