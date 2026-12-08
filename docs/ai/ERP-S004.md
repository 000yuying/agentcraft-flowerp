# ERP-S004：儀表板與入庫單介面改版

日期：2026-12-07。分支：feat/ERP-S004-ui-redesign；基底：feat/ERP-S003-perf-backup。狀態為開發中、待沙箱外資料庫與人工驗收，未提交、推送、開 PR、合併或部署。

## 目的與範圍

把既有單品入庫擴充為商用產品展示流程：登入 → 儀表板 → 建立預計入庫單 → 單號掃描查詢 → 逐項點收 → 實際庫存入帳。保留原 API、安全語意與既有 A／B 示範商品；不新增 npm 或 Go 相依，不下載、不連網、不修改 backend/.env。

依據本機 BRIEF 的共用規則、FlowERP 與最後補充參考，優先採 receiving-flow 的點收模式，摘要／圖表／列表採 orders-tracking，分類庫存與活動採 warehouse-dashboard。已閱讀 Repo、後端官方技能、v0.2.0 查詢／遷移／路由／請求／測試文件及鎖定工程規範；沒有 CodeGraph 索引。使用 Laravel Go 官方技能與 postman:api-engineer 的本機契約原則；依離線限制未執行雲端初始化或同步。

## 修改內容

資料庫新增供應商、儲位、預計入庫單及品項；商品附加安全庫存、供應商及分類，舊流水附加單據關聯。新的 Migration 加在既有清單尾端，不改舊 Migration。單號使用臺北日期與識別碼補零。

建立預計單依操作者及冪等鍵鎖定、正規化商品順序後比對完整內容。點收先鎖單，再依商品 id 鎖定庫存；同內容重送回原入庫結果，內容不同回 409。損壞品不加入可用庫存；零數量不寫流水。數量及溢位沿用既有純規則，交易期限五秒。供應商單號可能不唯一，查到多張時回 409，要求改用入庫單號。

新增 8 個 API 操作，連同舊有 6 個共 14 個；OpenAPI 3.1 與正式 route:list 雙向一致。商品舊欄位及 stock 字串格式保留，另附 reorder_level、supplier、category。新單據品項及總件數也以字串回傳。

儀表板每日入帳數量採 stock_receipts 真實流水，損壞品不計入；今日單數採今日已確認單據。每日補足 30 天、分類庫存與低庫存從 products 計算，活動由單據建立及確認時間推得。沒有前端假資料。

seed 在一個交易內執行，另以 advisory lock 防止平行初始化互相重複入帳。固定 code／SKU／冪等鍵只新增缺少資料；保留既有商品庫存與帳號。新增 40 項商品、5 家供應商、24 儲位、120 張近 30 天單據，其中 4 張 pending，含今日已入庫單。專用合成 viewer 使用隨機雜湊密碼且無 Token，不對外提供可登入帳密。

前端以 hash 路由拆為 6 個頁面元件與 3 個展示元件，統一 tokens；未建立元件庫。支援作業角色、深淺色、手機抽屜、區域橫向表格、搜尋與低庫存篩選、SVG 圖表／分類長條／活動時間軸／商品插圖。主畫面只顯示作業資訊，開發說明放頁尾。Vite 本機 API 代理對齊 README 的 8035。

Token 僅留記憶體，401 回登入。建立與點收分別保存操作者專屬 sessionStorage 的原內容，建立另保存原冪等鍵；成功才清除。重新登入提供原內容重試入口。點收回應遺失、查到已入庫時保留唯讀與原內容重試，避免無法清除待確認紀錄。不可手動刪除未知結果後另開新單。

## 實際檢查

Go 指令全部於 backend/ 執行；除 gofmt 外均使用下列完整前綴：

```sh
GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod
```

| 目錄 | 指令（Go 需加上述前綴） | 實際結果 |
| --- | --- | --- |
| frontend | npm test | 通過，5 項 Node 原生 TypeScript 純邏輯測試 |
| frontend | npm run build | 通過，vue-tsc 型別檢查與 Vite 正式建置 |
| backend | gofmt -l . | 通過，無輸出 |
| backend | go vet ./... | 通過，無輸出；含新增資料庫測試編譯與檢查 |
| backend | go build ./... | 通過，無輸出 |
| backend | go test ./tests/feature -run 'OpenAPI\|Contract' -v | 通過，14 個正式 JSON API 操作一致，含差異及篩選反向測試 |
| backend | go test ./support/... ./cmd/... | 通過，既有庫存規則、日期／單號與效能統計純測試 |
| 根目錄 | node scripts/check-standard.mjs | 通過，工程規範引用 0.2.1 一致 |
| 根目錄 | node workspace-packages/engineering-standard/scripts/check.mjs | 通過，工程規範 0.2.1 內容與格式通過 |
| frontend | node node_modules/@playwright/test/cli.js test --list | 通過，列出 12 個桌面／手機案例；僅載入測試，未實際執行 |
| 根目錄 | node --check frontend/scripts/e2e.mjs | 通過，E2E 啟動腳本語法可解析 |
| 根目錄 | git diff --check | 通過，無空白錯誤 |

首次 npm test 失敗：Node 25 不會自動遍歷明確給定的目錄，將其當成模組入口。已新增 tests/unit/index.js 載入 .test.ts，維持指定的 test script；之後重跑通過。第一次建置誤由非 frontend 目錄呼叫，缺少 package.json；改於 frontend 執行後通過，未安裝任何相依。

另嘗試以 Playwright 攔截全部請求、讀取本機 dist 進行離線登入頁截圖，未成功：預設 Chromium 所需版本未安裝；改用已存在 Chrome 後於沙箱啟動時 SIGABRT。沒有下載瀏覽器、沒有截圖產物，也沒有登入後視覺測試結果。

## 測試原始碼與未執行項目

新增 feature 測試涵蓋：401／viewer 403、建立原內容重送與衝突、重複商品、單號與供應商單號 lookup／404、點收良品／外箱破損／品項損壞／零數量、庫存與流水、缺列、重複確認與不同內容衝突、流水失敗完整回滾、dashboard 30 天、seed 重跑結果一致。這些依賴 PostgreSQL 的測試未執行；go vet 能編譯不代表 SQL、遷移、交易或測試斷言已實測通過。

前端純測試涵蓋大整數、庫存界線、庫存推算、損壞／零／溢位、表單重複與上下限、圖表空資料與座標。E2E 原始碼更新為真實登入、儀表板、預計單、單號點收、庫存增加、建立與點收回應遺失重試、viewer/API 403、跳至主要內容、無橫向整頁捲動、主題與抽屜 Esc、Token 輪替後重新登入原鍵重試；共 6 情境 × 2 裝置。未執行 E2E，也未執行完整 go test ./...。

派工者需於隔離 PostgreSQL 環境套用遷移，以上述前綴執行 `go test ./tests/feature`（或完整 `go test ./...`）；再於 frontend 執行 `npm run e2e`。若使用已安裝 Chrome，可設 `ERP_E2E_BROWSER_CHANNEL=chrome`，不需下載瀏覽器。另補 390／768／1280px、淺／深色截圖與手動鍵盤操作；axe-core 不在既有相依中，未安裝／未執行自動無障礙掃描。品牌對比度公式與實算見 docs/design/brand.md，不能代替完整 WCAG 驗收。

## 已知限制與草稿差異

- 依追加要求以長條圖取代草稿面積圖；分類庫存與活動時間軸為本輪增加。
- 沒有照片上傳、倉庫容量環圈、儲區使用率與儲位格。後端只記錄點收儲位，尚無分儲位可用庫存、移倉、容量資料；列為後續需求，沒有前端假數據。
- 商品上限 100；入庫列表顯示最近 100，儀表板最近 10。狀態筆數顯示全部單據，清單內按狀態篩選；更早單據可依完整單號查詢，未做分頁排序或批次匯出。
- 庫存推算依目前查詢值；併發作業後以後端實際 stock_after 為準。圖形座標使用近似數值，隱藏表與提示保留後端精確字串。
- 瀏覽器與 PostgreSQL 在本沙箱尚未完成執行驗證，因此無法宣稱可直接展示已驗收的完整流程。需派工者完成實際操作、視覺與交易測試。
- Portal workspace-management 在本工作目錄可寫範圍之外，未更新全域索引；請派工者依本文件與 docs/progress.md 同步，不把「已編譯」登記為資料庫或人工驗收成功。

## 檔案清單

以下列出本輪修改／新增的來源檔與文件；建置 dist 與相依未納入版本控制。

- `CHANGELOG.md`
- `README.md`
- `backend/commands/inventory.go`
- `backend/database/migrations/migrations.go`
- `backend/handlers/inventory/inventory.go`
- `backend/routes/api.go`
- `docs/api/openapi.json`
- `docs/progress.md`
- `frontend/e2e/receipt.spec.ts`
- `frontend/index.html`
- `frontend/package.json`
- `frontend/playwright.config.ts`
- `frontend/scripts/e2e.mjs`
- `frontend/src/App.vue`
- `frontend/src/api.ts`
- `frontend/src/style.css`
- `frontend/tsconfig.json`
- `frontend/vite.config.ts`
- `backend/actions/receipt_orders.go`
- `backend/commands/inventory_demo.go`
- `backend/database/migrations/2026_12_07_000001_create_receipt_orders.go`
- `backend/handlers/dashboard/dashboard.go`
- `backend/handlers/orderreceipts/receipts.go`
- `backend/handlers/receiptorders/orders.go`
- `backend/support/receiptorders/rules.go`
- `backend/support/receiptorders/rules_test.go`
- `backend/tests/feature/receipt_orders_test.go`
- `docs/ai/ERP-S004.md`
- `docs/design/brand.md`
- `frontend/src/components/OrderTable.vue`
- `frontend/src/components/ProductArt.vue`
- `frontend/src/components/ReceiptChart.vue`
- `frontend/src/lib/inventory.ts`
- `frontend/src/tokens.css`
- `frontend/src/views/CreateOrderView.vue`
- `frontend/src/views/DashboardView.vue`
- `frontend/src/views/DetailView.vue`
- `frontend/src/views/InventoryView.vue`
- `frontend/src/views/OrdersView.vue`
- `frontend/src/views/ReceivingView.vue`
- `frontend/src/workspace.ts`
- `frontend/tests/unit/index.js`
- `frontend/tests/unit/inventory.test.ts`

## 第二輪：首頁、404 與離線 Swagger（2026-12-07）

接續第一輪未提交成果，未回退既有修改。`/` 改以既有 Vue 入口取代框架 Welcome；前端依記憶體登入狀態使用 `#/login` 或 `#/dashboard`，登入成功、登出與回首頁會同步導覽。維持原先 Token 僅存記憶體的安全語意：整頁重新整理或重新輸入網址會失去登入狀態，需重新登入；不是新增 Cookie 登入或 HTTP 302 驗證導向。未知 HTTP 路徑回繁中 HTML 404 與回首頁連結，前端未知 hash 路徑也有可讀的 404。

新增 `/docs`、`/docs/openapi.json`、受白名單限制的 `/docs/assets/{asset}`，只在非 production 註冊。規格直接傳送原檔，測試比對完整內容；Swagger UI 使用提供的 5.36.0 本機 CSS／bundle 與 LICENSE／NOTICE，沒有 CDN、map 或新套件，關閉線上 validator 與授權持久保存。production 的文件、JSON 下載及資產皆測得 404。OpenAPI servers 改成 `/`，Try it out 使用目前主機。

再次以正式 route:list 雙向核對，第一輪新增 8 個操作及既有 6 個操作全數在契約內，共 14 個一致；文件展示與原始規格下載非業務 API，契約篩選註解與反向測試明確排除，獨立 feature 測試驗證其行為。路由契約測試仍不等同完整 schema 或 SQL 驗證。

本輪修改／新增檔案（不重列第一輪）：

- `README.md`、`docs/ai/ERP-S004.md`、`docs/progress.md`
- `backend/routes/web.go`
- `backend/handlers/apidocs/docs.go`
- `backend/resources/swagger-ui/swagger-ui.css`、`swagger-ui-bundle.js`、`LICENSE`、`NOTICE`
- `backend/tests/feature/welcome_test.go`、`openapi_contract_test.go`
- `docs/api/openapi.json`
- `frontend/src/App.vue`、`frontend/e2e/receipt.spec.ts`

實際執行：

| 目錄 | 指令 | 結果 |
| --- | --- | --- |
| backend | go test ./tests/feature -run 'HomeAndNotFound\|Swagger\|OpenAPI\|Contract' -v | 通過，首頁 HTTP 入口／404、Swagger 原檔與資產、production 404、14 操作契約及反向測試 |
| backend | go vet ./... | 通過 |
| frontend | npm test | 通過，5 項 |
| frontend | npm run build | 通過，型別檢查及正式建置 |
| frontend | node node_modules/@playwright/test/cli.js test --list | 成功載入 14 個案例，包含新增首頁登入導覽 × 桌面／手機；未實際執行 |
| 根目錄 | node scripts/check-standard.mjs | 通過 |
| 根目錄 | node workspace-packages/engineering-standard/scripts/check.mjs | 通過 |
| 根目錄 | git diff --check | 通過 |

Go 指令沿用本文件前述離線環境前綴。首次編譯將回應狀態方法寫錯，依官方實作改為 WithStatus 後通過；首次 production 測試遇到測試主機 example.com 未信任，設定測試 APP_URL 後通過。另一次文件編輯指令誤在 frontend 目錄執行，未修改成功，已於根目錄補做。測試仍輸出骨架 Vite manifest 缺少警告；實際 FlowERP 用 frontend/dist，首頁及 Swagger HTTP 檢查通過，未改動骨架相依。

尚未完成：第一輪 PostgreSQL 整合、完整 Go 測試、瀏覽器 E2E／視覺與人工驗收；沿用第一輪沙箱瀏覽器啟動限制，本輪未再啟動瀏覽器或常駐伺服器。首頁依登入狀態的瀏覽器斷言已寫入 E2E，但不可宣稱實測通過。Swagger Try it out 的資料庫操作亦未實測。Portal 全域進度在可寫沙箱外，仍交由派工者同步。未 git add、commit、push、安裝、下載或部署；沒有新增測試密碼檔案。


## 第三輪：多 Token、分頁登入與側欄修正（2026-12-07）

沿用現有分支及前兩輪已提交成果，本輪未執行 git add、commit、push 或部署。起始工作目錄乾淨；沒有 CodeGraph 索引。使用後端官方 writing-laravel-go-apps 技能與 postman:api-engineer 的本機契約流程；依離線限制未初始化雲端工作區、下載或安裝套件。

### 實作與操作

- 新增 `api_tokens` 資料表，以 SHA-256 雜湊為主鍵、關聯使用者及各自到期時間。登入新增一筆 Token，不影響其他登入；登出只刪除目前 Bearer Token。每個 Token 一小時到期，查詢時嚴格排除到期值，沒有延長期限。過期資料目前保留，不影響驗證。
- 新增向前遷移並登記在清單尾端；搬移既有使用者 Token 雜湊及原到期時間後清空舊欄位。更新後須先在 backend 執行 README 的離線 `go run . migrate`，再啟動應用程式。本沙箱沒有執行實際遷移。
- 前端以 `sessionStorage` 的 `flowerp.session` 保存登入回應（Token、到期時間及使用者）；同分頁整頁載入恢復登入並重新取得資料，關閉分頁即清除。登出與 API 401 清除登入暫存；401 導回登入並顯示「登入已過期，請重新登入」。建立／點收的操作者專屬待確認內容保留，避免重複入庫。登入密碼不保存。
- 401 即使沒有 JSON 主體也能辨識。帳密登入失敗維持登入錯誤說明。登入頁改為「FlowERP 進貨入庫系統」與「請使用管理人員建立的帳號登入」；儀表板改為統計項目的直述。
- 桌面側欄採 sticky、100dvh、align-self:start 與內容溢出捲動；手機沿用隱藏／固定抽屜及既有操作。
- OpenAPI 3.1 同步多 Token 語意；雙向路由仍為 14 操作，新增登入免驗證、登出 Bearer 驗證及登入必要回應欄位契約檢查。既有 `/docs` 排除理由與 production 404 測試保留，沿用已備妥離線 Swagger 資產，沒有重複複製。
- 後端登入測試改驗證同帳號多 Token、指定登出、各自到期與只存雜湊；測試密碼改為執行期隨機產生。前端新增 sessionStorage 恢復／登出／401 清除／保留待確認資料測試。E2E 更新重新整理與 404 回首頁預期，失效測試明確攔截回 401，不再依賴重新登入撤銷 Token。

### 實際執行結果

Go 指令於 backend 執行，沿用 `GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod` 前綴。

| 目錄 | 指令 | 結果 |
| --- | --- | --- |
| backend | go test ./... | 未通過：非 feature 套件成功／無測試；15 項需資料庫 feature 測試於準備階段因 PostgreSQL 連線遭沙箱拒絕而失敗（operation not permitted）。目前測試設定並未自動略過，不登記為略過或通過。 |
| backend | go test ./tests/feature -run 'HomeAndNotFound\|Swagger\|OpenAPI\|Contract' -v | 通過，14 個正式 JSON API 雙向一致，含新增登入契約、差異／路由篩選、首頁／404、Swagger 原檔／資產及 production 404。 |
| backend | go vet ./... | 通過。 |
| frontend | npm test | 通過，7 項；含新增無 JSON 的 401 與分頁登入暫存測試。 |
| frontend | npm run build | 通過，vue-tsc 與 Vite。 |
| 根目錄 | node frontend/node_modules/@playwright/test/cli.js test --list --config frontend/playwright.config.ts | 成功列出 14 項桌面／手機案例，僅載入，未實跑。 |
| 根目錄 | node scripts/check-standard.mjs | 通過。 |
| 根目錄 | node workspace-packages/engineering-standard/scripts/check.mjs | 通過。 |
| 根目錄 | git diff --check | 通過。 |

另一次 Go 指令誤由根目錄呼叫，因根目錄沒有 Go module 而失敗；後端正式測試結果如表。Swagger 測試仍有官方骨架 Vite manifest 缺少警告，但 HTTP 驗證通過；產品前端建置於 frontend/dist。人工檢查本輪差異未新增固定測試密碼、憑證、環境檔或私人路徑；未執行專用 secret 掃描，不能據此宣稱零洩漏。

### 未完成與交接

- 沙箱禁止 PostgreSQL 連線，實際遷移、舊 Token 搬移及完整資料庫 feature 行為需派工者在隔離資料庫重跑 `go test ./...`。
- 未啟動常駐伺服器；未實跑瀏覽器 E2E、側欄視覺與手機人工驗收。前端單元測試使用記憶體 storage 替身及合成 401，不能取代真實瀏覽器與資料庫證據。
- Portal workspace-management 位於本沙箱可寫範圍外，未修改。請派工者同步本輪摘要：多 Token／分頁登入與 UI 已修改，7 項前端及離線契約檢查通過；資料庫與人工驗收待辦，未提交或發布。

### 本輪修改檔案

- `README.md`
- `backend/database/migrations/2026_12_07_000002_create_api_tokens.go`
- `backend/database/migrations/migrations.go`
- `backend/handlers/inventory/inventory.go`
- `backend/handlers/sessions/sessions.go`
- `backend/tests/feature/inventory_api_test.go`
- `backend/tests/feature/openapi_contract_test.go`
- `backend/tests/feature/session_test.go`
- `docs/api/openapi.json`
- `docs/ai/ERP-S004.md`
- `docs/progress.md`
- `frontend/e2e/receipt.spec.ts`
- `frontend/src/App.vue`
- `frontend/src/api.ts`
- `frontend/src/style.css`
- `frontend/src/views/DashboardView.vue`
- `frontend/src/workspace.ts`
- `frontend/tests/unit/index.js`
- `frontend/tests/unit/api.test.ts`
- `frontend/tests/unit/session.test.ts`
