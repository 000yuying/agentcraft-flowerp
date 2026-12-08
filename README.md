# flowerp

本專案用途與 Agent 協作開發紀錄見 docs/ai/ERP-S002.md。既有私人 Repository、任務編號與 spikes 試作保留；產品尚未完成。

目前採用方向：Laravel Go v0.2.0、Go 1.27.4、PostgreSQL 18.3。實際初始化位於 backend/；[決策及驗證](docs/adr/framework-initialization.md)列出成功項目與限制。舊候選說明屬歷史，已由本次人工指定取代。

操作方式見 backend/README.md；開發前先閱讀 AGENTS.md，涉及官方框架 API 時主動讀取附帶的 Agent Skills 與版本文件。

## ERP-S003 入庫操作

已新增 Vue 入庫介面與帳號登入；使用真實 PostgreSQL，非 Mock。先在 backend 的本機 .env 設定專用資料庫，依 backend/README.md 啟動；從根目錄執行 `npm ci --prefix frontend`、`npm run build --prefix frontend`，再於 backend 執行 `go run . migrate` 與 `go run . serve --host 127.0.0.1`。啟動成功後開啟 http://127.0.0.1:8120/inventory。

建立自己的入庫員：在 backend 執行 `go run . inventory:create-user`，互動輸入電子郵件、operator 角色及密碼；viewer 只能查詢。`go run . inventory:seed-demo` 會先確認再新增合成商品，保留既有庫存。沒有預設正式帳密。登入 Token 一小時到期；同帳號可同時有多個有效 Token，登出只撤銷目前 Token。

入庫頁可選商品及數量，完成後顯示後端庫存；連線結果不明時保留原冪等鍵，重新登入後可原鍵重試，避免重複入庫。不要為未知結果任意改鍵再送。驗證及限制見 docs/ai/ERP-S003.md；目前仍待人工驗收，尚未部署或完成整套 ERP。

## API 契約

API 規格位於 [docs/api/openapi.json](docs/api/openapi.json)，採 OpenAPI 3.1。於 `backend/` 執行不依賴資料庫的契約測試：

```sh
GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod go test ./tests/feature -run 'OpenAPI|Contract' -v
```

測試透過正式應用程式的 `route:list --json` 雙向核對路徑與方法，涵蓋 `/api/` 及框架 JSON 廣播授權 `/broadcasting/auth`；排除 fallback 與自動 HEAD／OPTIONS。此測試驗證路由覆蓋與規格版本，尚非完整請求／回應 schema 驗證或資料庫整合驗收。

## ERP-S004 儀表板與點收入庫

本輪介面新增儀表板、庫存、預計入庫單、掃描點收、單據明細與商品目錄。既有單筆 `POST /api/receipts` 保留。入庫員先建立預計單，到貨後輸入入庫單號或供應商單號，以實收數量、儲位及品況確認；品項損壞不加入可用庫存。檢視者只能查詢。

所有 Go 指令在 `backend/` 執行，使用既有模組快取，不下載相依：

```sh
GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod go run . migrate
GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod go run . inventory:seed-demo --yes
GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod go run . serve --host 127.0.0.1
```

seed 僅在自己的本機示範資料庫執行；新增 5 家合成供應商、40 項商品（另保留既有 A／B）、24 個儲位及 120 張單據，其中 4 張待確認。固定識別碼與冪等鍵避免重跑重複入帳；不重設既有商品、使用者或單據。示範資料管理員為不可取得登入密碼的專用合成使用者，不提供預設帳密。請沿用帳號建立 CLI 建立自己的 operator／viewer。

在 `frontend/` 執行 `npm test`、`npm run build`；依賴已備妥時不必安裝。後端啟動後開啟 `http://127.0.0.1:8120/inventory#/dashboard`，或執行 `npm run dev` 使用既有 Vite 代理。頁首可搜尋商品、切換深淺色，手機以導覽抽屜操作。

新增 API 皆需 Bearer 驗證，完整 OpenAPI 3.1 見 [契約](docs/api/openapi.json)：

| 方法 | 路徑 | 用途 |
| --- | --- | --- |
| GET | /api/dashboard | 摘要、30 天件數、分類、低庫存及活動 |
| GET | /api/suppliers | 供應商 |
| GET | /api/storage-locations | 儲位 |
| GET | /api/receipt-orders | 狀態篩選、最近單據與全部狀態筆數 |
| GET | /api/receipt-orders/lookup?code= | 精確查詢入庫單號／供應商單號 |
| GET | /api/receipt-orders/{id} | 單據與品項明細 |
| POST | /api/receipt-orders | 預計單；Idempotency-Key 必填，僅 operator |
| POST | /api/receipt-orders/{id}/receive | 實際點收，僅 operator；同單同內容重送回原結果 |

建立與點收在送出前保存 sessionStorage 重試內容，依操作者隔離；回應不明或重新登入後請使用同一帳號及原內容重試。成功才清除暫存；不要自行刪除待確認資料後重建。登入資料保存在 sessionStorage，同分頁重新整理會恢復登入，關閉分頁即清除；API 回 401 時清除登入資料並顯示「登入已過期，請重新登入」。

資料庫測試由派工者在可連線 PostgreSQL 的隔離環境執行：`go test ./tests/feature`（同上 Go 環境變數）。E2E 於 `frontend/` 執行 `npm run e2e`，腳本會檢查獨立本機資料庫命名、遷移並建立隨機驗收帳號，不下載瀏覽器；可用 `ERP_E2E_BROWSER_CHANNEL=chrome npm run e2e` 選擇既有 Chrome。尚未部署；本輪實際檢查與限制見 [交接紀錄](docs/ai/ERP-S004.md)、[品牌設計](docs/design/brand.md)。

## 首頁與離線 API 文件（ERP-S004 第二輪）

前端建置完成後，開啟 `http://127.0.0.1:8120/` 即進入 FlowERP：未登入顯示 `#/login`，登入成功與已登入回首頁時顯示 `#/dashboard`。登入資料使用 sessionStorage；同分頁重新整理或重新開啟網址會恢復登入，關閉分頁即清除。不存在的網址顯示繁中 404 與回首頁連結。

非 production 環境可開啟 [Swagger UI](http://127.0.0.1:8120/docs)，原始規格下載為 [OpenAPI JSON](http://127.0.0.1:8120/docs/openapi.json)。Swagger UI 5.36.0 使用儲存庫內靜態檔，不使用 CDN 或線上規格驗證；授權值不持久保存。規格 `servers` 使用 `/`，Try it out 會呼叫目前主機。`APP_ENV=production` 時文件、規格下載與文件資產皆回 404。

`/docs`、`/docs/openapi.json` 與 `/docs/assets/*` 為契約展示、下載與靜態資產，非業務 JSON API，雙向契約測試排除並以獨立 feature 測試驗證；其餘 JSON API 仍全數比對。Swagger 靜態檔的 Apache-2.0 授權與聲明保留於 `backend/resources/swagger-ui/LICENSE`、`NOTICE`。

第三輪改用獨立 `api_tokens` 資料表（僅保存 SHA-256 雜湊）。更新後先執行既有 `migrate` 指令；新遷移搬移舊 Token 雜湊及原到期時間，再清空使用者的舊欄位，不延長效期。每次登入各自簽發一小時有效 Token，登出不影響其他登入。

## 本機埠號（ERP-S005／STD-S008）

1. 複製 `backend/.env.example` 為 `backend/.env`，設定資料庫與 APP_KEY，修改 `APP_PORT`（預設 8120）。實際環境檔已由 Git 忽略。
2. 在 `frontend/` 執行 `npm ci`、`npm run build`；在 `backend/` 執行 `go run . serve`，開啟 `http://127.0.0.1:<APP_PORT>/`。
3. 開發 Vue 時，在 `frontend/` 執行 `npm run dev`，開啟 APP_PORT + 2 的本機網址；API 代理指向 APP_PORT。兩程序共讀 backend/.env，FlowERP 不使用 API_PORT。

Infrastructure 傳入的程序環境變數優先於環境檔；沒有環境檔時仍使用預設埠號（資料庫／金鑰仍依原需求設定）。`go run . serve --host ... --port ...` 保留官方明確覆寫能力；一般啟動請使用 APP_PORT，避免與衍生網址不一致。SERVER_PORT 不再作為本專案埠號入口。非 production 的 APP_URL 由 APP_PORT 推算，既有 .env 的舊 APP_URL 不影響本機；production 保留正式 APP_URL。

E2E 及 Playwright 同樣讀取 APP_PORT，會在該埠啟動驗收後端，執行前請關閉同埠服務，並使用獨立本機驗收資料庫。可由程序環境變數指定另一 APP_PORT。Vite 僅監聽 127.0.0.1，允許來源僅 localhost／127.0.0.1 與衍生開發埠。

執行時預設值集中在 `backend/localport/default.txt`，Go 嵌入二進位檔、Node 直接讀取；`.env.example` 明列相同預設供複製。詳細驗證見 [ERP-S005](docs/ai/ERP-S005.md)。
