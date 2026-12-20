# ERP-S023：後端：庫存總覽與補貨建議

- 日期：2026-12-19
- 分支：`feat/ERP-S023-inventory-overview-backend`
- 狀態：待 Code Review；2026-12-20 已依本人答案實作，資料庫整合驗證受環境限制，尚未完成驗收。
- 範圍：後端、測試及既有 OpenAPI；不做前端、採購單，不新增依賴，不 commit、push 或部署。

## 現況查證

- `backend/database/migrations/2026_12_07_000001_create_receipt_orders.go` 已有非負 bigint 的 `products.reorder_level`（既有預設 20），可作安全存量來源，不另設新門檻。入庫單僅有 pending／received 與 expected_quantity，沒有預計到貨日、採購單或分批點收。
- `backend/handlers/dashboard/dashboard.go` 以 stock <= reorder_level 判定低庫存，與本工單「低於」文字有相等邊界差異。
- `backend/handlers/inventory/api.go` 商品查詢回傳庫存、安全存量與供應商，固定最多 100 筆，沒有在途、補貨或低庫存參數。
- 查詢沿用 Bearer 認證，operator／viewer 都可查詢；本任務不新增寫入權限或採購草稿操作。參考 `backend/routes/api.go`、`backend/tests/feature/inventory_api_test.go`。
- 契約沿用 `docs/api/openapi.json` 與正式路由雙向比對測試，不先加入尚未實作端點。
- 已核對 Portal portfolio.json，ERP-S023 已登記，前置為 ERP-S022；未重複配置編號。

## 計算公式提案（待人確認，未實作）

S＝現有可用庫存，R＝既有 reorder_level。

- 在途 T＝商品所有 pending 入庫單的 expected_quantity 總和；received 不計，不設日期窗口。是否可將待點收視為在途，仍待確認。
- 建議補貨 Q＝max(R − S − T, 0)；替代方案 Q＝max(R − S, 0)，在途只供參考。
- 低於安全存量：提案 S < R；替代方案沿用 S <= R。S＝R＝0 亦須依核准邊界處理。

確認後需用精確整數計算及十進位字串輸出數量，涵蓋零值、等於門檻、在途足額／超額、加總超過 int64。只讀查詢不建立採購單；資料不變時重複 GET 應一致，並行入庫後資料可以改變。

## 工單留言

```ticket
{"task":"ERP-S023","author":"工程","kind":"待人決定","text":"工單寫低於安全存量，但既有儀表板採小於等於。請確認篩選邊界；確認前暫停相關 API 與測試實作。","evidence":["file:backend/handlers/dashboard/dashboard.go"],"options":[{"label":"嚴格低於 stock < reorder_level","why":"符合工單文字，保留並記錄與既有儀表板的差異"},{"label":"沿用 stock <= reorder_level","why":"與既有儀表板一致，但須確認調整工單語意"}],"recommend":1}
{"task":"ERP-S023","author":"工程","kind":"待人決定","text":"目前只有待點收單，沒有採購單或預計到貨日。請確認在途來源與補貨公式；確認前暫停計算 API。","evidence":["file:backend/database/migrations/2026_12_07_000001_create_receipt_orders.go"],"options":[{"label":"在途＝pending 預計量總和，補貨 max(R-S-T,0)","why":"避免待入庫量被再次建議補購，不引入日期窗口"},{"label":"在途＝pending 預計量總和，補貨 max(R-S,0)","why":"在途只供參考，補貨僅依現有庫存缺口"},{"label":"另訂在途來源及公式","why":"待點收若不等於在途，需先指定其他資料來源"}],"recommend":1}
```

## 驗證與未完成項目

- `node scripts/check-standard.mjs`：通過，引用 0.2.1 一致。
- `node workspace-packages/engineering-standard/scripts/check.mjs`：通過，規範內容與格式一致。
- `cd backend && go test ./tests/feature -run '^TestOpenAPI' -count=1`：未執行測試案例，setup failed，沙箱拒絕存取 Go 建置快取；申請沙箱外重跑時工具回覆 `approval request failed`，未取得通過結果。
- 本任務功能測試、完整 Go 測試、vet、資料庫整合與 migration：未執行；產品規則尚待確認、沒有產品修改。不是刪減驗收範圍，續作仍須完成正常、驗證錯誤、認證／權限、邊界與重送測試。
- 尚未新增／修改 API、OpenAPI、資料表或產品程式。業務答案確認後續作。
- Portal 全域索引在工作樹可寫範圍外，未更新，交由派工者依本紀錄同步受阻狀態與待決事項。

```ticket
{"task":"ERP-S023","author":"工程","kind":"證據","text":"兩項工程規範一致性檢查通過，僅為規範驗證，不代表功能完成。規則待本人確認；Go 契約測試因快取權限與沙箱外重跑申請失敗，未執行案例。","evidence":["file:docs/ai/ERP-S023.md"]}
```


## 本人答案與本輪實作（2026-12-20）

派工者轉達本人定案：低庫存採 **S <= R**，包含 S＝R＝0；在途 T＝商品所有 **pending** 入庫單 `expected_quantity` 總和，received 不計、不設日期窗口；建議補貨 **Q＝max(R − S − T, 0)**。S 為 products.stock，R 為既有 products.reorder_level。上述答案取代前輪提案，不再等待同項規則確認；前輪記錄及 ticket 原樣保留。

### API 與資料設計

- 新增 `GET /api/inventory-overview`，沿用 Bearer 認證；operator、viewer 皆可查詢，沒有新增寫入權限或採購草稿操作。
- `low_stock=true` 篩選 S <= R；false 篩選 S > R；省略或空字串不篩選。只接受小寫 true／false，其他值回 422。
- `page` 預設 1、範圍 1～1,000,000；`limit` 預設 50、範圍 1～100；空字串沿用預設。沿用既有單據分頁技術限制，不作業務門檻。
- 商品依 id 遞增排序，回傳 `data` 與 `pagination.page/per_page/total`；越界頁回空陣列但保留篩選總數。
- 商品欄位：id、sku、name、stock、reorder_level、in_transit、suggested_quantity、low_stock、supplier_id、supplier_name。後兩欄為商品既有預設供應商，可為 null；商品 id 供前端勾選，不推導採購供應商選擇規則。
- 所有數量使用十進位字串；SQL 用 numeric 加總與相減，避免 bigint 加總或加減溢位，亦避免前端 Number 精度遺失。零在途回 "0"，建議量最低為 "0"。
- 使用單筆商品資料查詢中的 pending 彙總，避免每商品各查一次；總數與明細沿用既有分頁做法各自查詢，併行異動時可能短暫不一致。回應 `Cache-Control: no-store`。
- GET 不變更資料，不需 Idempotency-Key；相同資料重送結果一致。後續點收會影響在途與庫存，結果不是預留或採購承諾，採購草稿功能須在自己的寫入流程重新檢查資料。
- 沿用現有錯誤格式：401 未認證、422 參數無效、500 查詢錯誤。正常查詢無 403；viewer 本來就能讀取庫存。
- 不需 migration，沒有新增套件、修改既有測試判定、前端或部署設定。

### 本輪檔案

- `backend/handlers/inventory/overview.go`：查詢驗證、分頁與精確補貨計算。
- `backend/routes/api.go`：認證後的新 GET 路由。
- `backend/tests/feature/inventory_overview_test.go`：4 項資料庫 HTTP 測試，涵蓋角色、Bearer／過期、空結果、分頁、重送無寫入、供應商 null、查詢失敗、點收狀態變化及公式邊界。
- `backend/tests/feature/inventory_overview_input_test.go`：不依賴資料庫的正式 HTTP 認證與兩種角色的無效參數驗證。
- `backend/tests/feature/inventory_overview_contract_test.go`：OpenAPI 欄位、必填、字串型別、參數、安全宣告及狀態碼檢查。
- `docs/api/openapi.json`：新操作及 InventoryOverviewProduct schema。
- `docs/ai/ERP-S023.md`、`docs/progress.md`：保留歷史並追加答案、測試及交接。

### 本輪驗證

以下 Go 指令皆在 backend 執行，環境固定為 `GOCACHE=/private/tmp/erp-s023-gocache GOPROXY=off GOTOOLCHAIN=local`；快取可寫，禁止下載新依賴。

| 指令 | 結果 |
| --- | --- |
| `go test ./tests/feature -run '^Test(OpenAPI|InventoryOverviewHTTPInputWithoutDatabase)' -count=1 -v` | 通過；6 項頂層測試，含 16 個正式 API 操作雙向比對與兩角色各 11 種錯誤參數。 |
| `go vet ./...` | 通過。 |
| `go build ./...` | 通過。 |
| `go test ./...` | 已嘗試但失敗；非資料庫套件通過。首次資料庫 feature 缺 DATABASE_URL；最終設定隔離庫網址重跑仍因 operation not permitted 於 setup 失敗。首頁／照片案例另缺 frontend/dist 產物；不能宣稱完整通過。 |
| `DATABASE_URL=postgres://postgres@127.0.0.1:5440/flowerp_erp_s023 go test ./tests/feature -run '^TestInventoryOverview' -count=1` | 已嘗試，資料庫測試在 setup 因連線 operation not permitted 失敗；整合案例未執行。框架自建 flowerp_erp_s023_test_1，沒有對既有開發庫套 migration。 |
| 沙箱外 PostgreSQL 探測及上述整合重跑 | 工具均回 `approval request failed`，未執行。 |
| `npm run build --prefix frontend` | 已嘗試但失敗：vue-tsc: command not found；未安裝套件，未修改前端。 |
| `node scripts/check-standard.mjs` | 通過，引用 0.2.1 一致。 |
| `node workspace-packages/engineering-standard/scripts/check.mjs` | 通過，規範內容與格式一致；不代表全部架構檢查通過。 |
| `git diff --check`、修改檔 gofmt 檢查 | 通過。 |

數量測試包含 0、等於安全存量、庫存高於門檻、pending 多單加總、received 排除、在途不足／剛好足額／超額、int64 最大安全存量與最大庫存。真實加總超過 int64 需要超過兆筆合法單據，本輪未建此資料量；實作以 numeric 保留精度，但資料庫行為仍須實跑驗證，不以靜態檢查代替。

### 未完成、風險與交接

- 待 Code Review、資料庫 HTTP 整合測試與完整 Go 回歸。需提供可連線且能建立隔離測試庫的 PostgreSQL，以及先備好前端既有建置依賴與產物；再用上述可寫快取與停用下載設定執行 `go test ./...`。
- `ERP_CONCURRENCY_DATABASE_URL` 未設定，既有真實多連線測試未執行；本輪沒有變更寫入流程。大資料量效能、人工驗收未執行。
- 不做前端、採購草稿、設定安全存量的寫入 API、採購權限與供應商分單規則；沒有新業務待決項目。
- 未 commit、push、merge 或部署。
- Portal 全域索引位於可寫範圍外；已備妥僅更新 ERP-S023 結果的同步腳本並申請執行，但自動核准機制回 `approval request failed`，**未更新**。派工者請將該任務由「尚未開始」更新為「部分完成／待後續驗收」，引用本紀錄並註明資料庫驗證受限，再執行 Portal `workspace-management/scripts/progress.mjs` 與 `--check`；不要標成驗收完成。

### 本輪工單留言

```ticket
{"task":"ERP-S023","author":"工程","kind":"證據","text":"已依本人定案實作唯讀庫存總覽、低庫存篩選、在途與補貨公式，OpenAPI 同步；契約及無資料庫 HTTP 驗證、Go vet/build 與兩項規範檢查通過。尚待資料庫驗證及人工審查，未提交或發布。","evidence":["file:backend/handlers/inventory/overview.go","file:backend/tests/feature/inventory_overview_input_test.go","file:docs/api/openapi.json","file:docs/ai/ERP-S023.md"]}
{"task":"ERP-S023","author":"工程","kind":"疑慮","text":"資料庫整合測試遭沙箱拒絕連線，沙箱外重跑與 Portal 全域索引更新均遭自動核准機制拒絕。完整測試另缺前端建置產物且 vue-tsc 未安裝；整合案例未執行，需派工者補驗並同步索引。","evidence":["file:backend/tests/feature/inventory_overview_test.go","file:docs/ai/ERP-S023.md"]}
```

## 派工者驗收（2026-12-20）

- 臨時 PostgreSQL 18.3 容器：`go test ./tests/feature` 只有 `TestProductPhotosServed` 與 `TestHomeAndNotFound` 失敗，原因是本工作樹沒有前端建置產物；庫存總覽的資料庫整合測試通過。
- `go vet ./...` 通過，`gofmt` 無差異。完整流程由 CI 執行。
