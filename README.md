# FlowERP｜倉儲入庫管理系統

供中小型倉儲的入庫人員與管理者建立預計入庫單、核對到貨內容，並依實收結果更新庫存。

## 為什麼做這個

到貨數量與預計數量不符時，若直接照單入帳，帳面庫存就可能與現場不同。網路不穩造成重複送出，也可能讓同一批貨被重複計入。FlowERP 以實際點收的數量與品況作為入帳依據，保留單據紀錄，並處理重送請求以避免重複增加庫存。

## 主要功能

- 營運儀表板：查詢低庫存品項、當日入庫量、待點收單據與近 30 天入庫趨勢。
- 預計入庫單：選擇供應商、商品與預計數量，建立到貨核對依據。
- 單號點收：手動輸入或以鍵盤輸入型掃描槍帶入單號，查詢單據並逐項核對。
- 依實收入帳：記錄實收數量、儲位與品況，商品損壞時不增加可用庫存。
- 庫存與單據查詢：查看商品庫存、單據狀態及各品項點收後的庫存紀錄。
- 角色權限控管：入庫人員（operator）可建立與點收，檢視者（viewer）只能查詢。
- API 文件：非 production 環境提供 Swagger UI，可查閱與試呼叫 API。

## 技術棧

- 語言：Go、TypeScript。
- 框架：Laravel Go v0.2.0。
- 資料庫：PostgreSQL；CI 使用 18.3。
- 前端：Vue 3、Vite、CSS。
- API 規格：OpenAPI 3.1、Swagger UI。
- 測試：Go testing、Node.js 內建測試、Playwright、vue-tsc 型別檢查。
- CI：GitHub Actions，執行 Go 測試與建置、前端測試與建置、工程規範一致性檢查。

## 技術亮點

- **冪等鍵與重送內容比對**：建立單據及單筆入庫使用 Idempotency-Key，同一操作者以同鍵重送相同內容時回傳原結果，內容不同則拒絕，避免重複入帳。（`backend/actions/receipts.go`、`backend/actions/receipt_orders.go`）
- **PostgreSQL 交易與列鎖**：將庫存更新與入庫紀錄放在同一交易，以 `FOR UPDATE` 鎖住商品；點收另鎖定單據，避免同時操作互相覆蓋，失敗時整筆回滾。（`backend/actions/receipts.go`、`backend/actions/receipt_orders.go`）
- **實收與品況分開記錄**：保留預計量、實收量、儲位與品況；商品損壞不增加庫存，已點收單據以原內容重送時不再次入帳。（`backend/actions/receipt_orders.go`）
- **前端保存待確認請求**：送出前以 sessionStorage 保存依操作者區分的重試內容；結果不明時保留原內容，讓重新登入後仍能重試。（`frontend/src/workspace.ts`、`frontend/src/views/CreateOrderView.vue`、`frontend/src/views/ReceivingView.vue`）
- **後端角色查核**：建立及點收時在後端驗證 operator 角色，避免只靠前端隱藏按鈕限制寫入。（`backend/actions/receipts.go`、`backend/actions/receipt_orders.go`）
- **OpenAPI 與正式路由雙向比對**：測試核對規格與應用程式的路徑、方法，協助發現漏列或過時端點；Swagger 靜態資產隨 Repo 保存，文件介面不依賴 CDN。（`docs/api/openapi.json`、`backend/tests/feature/openapi_contract_test.go`、`backend/handlers/apidocs/docs.go`）

## 畫面

![營運儀表板](docs/images/dashboard.png)
![點收入庫](docs/images/receiving.png)

## 本機啟動

正式環境容器（Docker）的建置與驗證方式見 [docs/deployment/docker.md](docs/deployment/docker.md)。

準備 Go 1.27.4、Node.js 22、npm 與可連線的 PostgreSQL，建立專用開發資料庫。以下指令從 Repo 根目錄開始執行。

1. 複製環境檔，編輯 `backend/.env` 的 `DATABASE_URL`，指向自己的開發資料庫；`APP_PORT` 預設為 8120。

   ```sh
   cp backend/.env.example backend/.env
   ```

2. 安裝依賴並建置前端。

   ```sh
   npm ci --prefix frontend
   npm run build --prefix frontend
   cd backend
   go mod download
   ```

3. 在 `backend/` 產生 APP_KEY、執行遷移，互動建立自己的帳號；角色選 operator 或 viewer，沒有預設帳密。

   ```sh
   go run . key:generate
   go run . migrate
   go run . inventory:create-user
   ```

4. 可選擇在專用示範資料庫執行 `go run . inventory:seed-demo`，確認後加入合成商品與單據。若要建立固定的示範帳號，先在執行環境設定 `FLOWERP_DEMO_PASSWORD`（至少 12 個字元，不接受指令參數），再執行 `go run . inventory:seed-accounts`，會建立或更新 `operator@test.com`（入庫員）與 `viewer@test.com`（檢視者）；production 與非本機、非 demo／test 資料庫一律拒絕。接著啟動：

   ```sh
   go run . serve --host 127.0.0.1
   ```

預設入口為 <http://127.0.0.1:8120/>，登入後進入儀表板；非 production 的 Swagger UI 位於 <http://127.0.0.1:8120/docs>。

開發前端時另開終端機，在 `frontend/` 執行 `npm run dev`，開啟 <http://127.0.0.1:8122/inventory/>。Vite 使用 `APP_PORT + 2`，API 代理指向後端 `APP_PORT`；程序環境變數優先於 `backend/.env`。詳細操作及歷史差異見[開發操作紀錄](docs/development-log.md)。

## 測試

前端純測試、型別檢查與建置：

```sh
npm test --prefix frontend
npm run typecheck --prefix frontend
npm run build --prefix frontend
```

後端測試與靜態檢查，在 `backend/` 執行；完整測試需可連線且已遷移的專用測試資料庫，請勿指向正式或需保留的資料：

```sh
go test ./...
go vet ./...
```

只核對 OpenAPI 與路由契約，不需資料庫連線：

```sh
go test ./tests/feature -run 'OpenAPI|Contract' -v
```

瀏覽器 E2E 在 `frontend/` 執行 `npm run e2e`。需事先建置前端、備妥 Playwright 瀏覽器及 Go 依賴快取；腳本不下載瀏覽器或 Go 依賴。`DATABASE_URL` 必須指向本機獨立驗收資料庫，名稱以 `_erp_s003` 或 `_e2e` 結尾；腳本會遷移並新增驗收資料。執行前先關閉占用 `APP_PORT` 的服務；使用既有 Chrome 可執行 `ERP_E2E_BROWSER_CHANNEL=chrome npm run e2e`。

工程規範檢查從根目錄執行；這兩項只驗證規範一致性：

```sh
node scripts/check-standard.mjs
node workspace-packages/engineering-standard/scripts/check.mjs
```

## 專案狀態與限制

- 目前為私人作品，聚焦入庫流程；尚未正式部署，也尚未完成整套 ERP。
- 儲位用於點收紀錄；尚未實作分儲位庫存、儲位容量與儲位格管理。
- 數量採整數；點收確認後無法修改原單，尚無拆批點收流程。
- 掃描功能接收鍵盤輸入型掃描槍的單號，未實作相機條碼辨識。
- 登入與待確認請求保存在 sessionStorage；關閉分頁後不保留，登入憑證有效期為一小時。
- 路由契約測試尚非完整請求／回應 schema 驗證；ERP-S004 已由本人人工驗收；Playwright 端對端測試仍待在乾淨資料庫重新實跑，詳見[專案進度](docs/progress.md)及[任務紀錄](docs/ai/ERP-S005.md)。

## 開發方式

本專案以 AI Agent 協作開發，每次變更經本人審查程式碼與測試結果後才合併；詳細任務紀錄見 [docs/](docs/)，原 README 的操作與驗收內容完整保留於[開發操作紀錄](docs/development-log.md)。
