# ERP-S041：後端：供應商管理

- 日期：2026-12-21
- 分支：`feat/ERP-S041-supplier-admin-backend`
- 狀態：已實作，待 Code Review 與本人決定下列事項；未驗收。
- 範圍：後端、OpenAPI 與測試；沒有前端、沒有新增依賴。
- 依據：Portal 工單 ERP-S041、設計稿 `ERPSuppliers`、`ERPSuppliersMobile`、`ERPPermissions`。

## API

| 方法與路徑 | 說明 | 誰可以 |
| --- | --- | --- |
| `GET /api/suppliers` | 列表與三個分頁籤筆數；`q` 比對名稱、統編、供應品項；`status` 為 `in_use`、`active`、`watch`、`inactive` | 登入者 |
| `GET /api/suppliers/similar` | 名稱相似或統編相同的提醒，不阻擋儲存 | 登入者 |
| `GET /api/suppliers/{id}` | 明細與供應品項（進價、交期） | 登入者 |
| `POST /api/suppliers` | 新增，需 `Idempotency-Key`；代碼自動產生 `SUP-0001` 格式 | operator |
| `PUT /api/suppliers/{id}` | 整筆覆寫（含停用），需帶 `revision`，版本過期回 409 | operator |

- 必填：名稱、統編（8 位數字）、聯絡電話、付款條件。輸入錯誤回 422 並指出欄位。
- 付款條件：`net_30`、`net_45`、`cod`、`prepaid`（設計稿出現的四種）。
- 狀態：`active` 合作中、`watch` 觀察中、`inactive` 已停用；皆由人工設定。沒有刪除 API。
- 進價為新臺幣整數元（回應以字串表示）；`PUT` 必須帶完整 `products`，漏傳會回 422，避免誤清空。
- 寫入共用既有的每 IP 每分鐘 60 次限制。
- migration：`2026_12_21_000002_add_supplier_profiles`（`suppliers` 增欄位、新表 `supplier_products`）。既有供應商的統編與付款條件為 `null`，第一次修改時須補齊。
- 品項以 `on delete cascade` 參照供應商與商品，示範資料重置不需修改清單。
- 相容性：`GET /api/suppliers` 未帶參數時仍回全部供應商，只增加欄位與 `counts`。回復時還原程式即可，新增欄位有預設值或允許 `null`。

## 與文件、設計稿的落差

- 準時到貨率、「近 30 天 8 次到貨、3 次延遲」與低於 80% 的提示未實作：入庫單沒有預計到貨日，無法由實際紀錄計算，未以假值代替。
- 沒有「採購」「倉管主任」職位（ERP-S039）；沿用 operator 可寫、viewer 唯讀。登入者都看得到進價與聯絡電話。
- 供應商匯出、LINE 訊息（沒有 LINE ID 欄位）、撥打電話與「建立採購單」按鈕未在後端處理。
- `products.supplier_id`（庫存總覽的主要供應商）與 `supplier_products` 各自獨立，沒有互相同步。
- 停用的供應商仍可建立入庫單；`GET /api/suppliers` 預設仍包含停用者。
- 示範資料指令沒有填入統編、品項等新欄位。
- 列表沒有分頁（下拉選單依賴完整清單）。
- 沒有稽核紀錄。

## 待本人決定

1. 準時到貨率的依據。建議：ERP-S031 合併後，讓入庫單關聯採購單，以 `expected_date` 對照實際點收日；分批收貨的算法一併決定。
2. 「觀察中」是否自動判定。建議：維持人工設定，低於 80% 只提示。
3. 統編是否禁止重複、是否驗證檢查碼。目前都不做（重複只提醒）。建議：禁止重複；檢查碼暫不驗證，避免擋下示範資料。
4. 停用後是否禁止新的入庫單與採購單。建議：禁止新建、保留舊單，另開工單在 ERP-S031 合併後一起改。
5. `products.supplier_id` 是否併入供應品項（指定一家主要供應商）。建議：另開工單處理。
6. 付款條件是否固定四種。建議：先固定，有需要再擴充。
7. 「名稱相似」規則：忽略空白與大小寫後相同或互相包含。建議：先沿用。

## 與 ERP-S031（flowerp#30）的重疊

沒有改 S031 的採購單程式、`models/user.go` 或示範重置清單。兩邊都改到 `routes/api.go`、`migrations.go`、`docs/api/openapi.json`、`public_demo_test.go`、`docs/progress.md`。S031 的採購單以 `suppliers.id` 參照供應商，本任務未變更主鍵。

## 驗證（2026-12-21）

臨時 `postgres:18.3-alpine` 容器（用完移除）。

| 指令 | 結果 |
| --- | --- |
| `go test ./tests/feature -run 'Supplier\|OpenAPI\|DemoReset' -count=1`（backend） | 通過 |
| `go test ./...`（backend） | 只有 `TestProductPhotosServed`、`TestHomeAndNotFound` 失敗，原因是本工作樹沒有前端建置產物 |
| `go vet ./...`、`go build ./...`、`gofmt -l .` | 通過 |
| `node scripts/check-standard.mjs`、規範 `check.mjs` | 通過 |
| `git diff --check`、gitleaks 掃描本次新增與修改檔案 | 通過 |

未執行：前端建置與 E2E、併發修改實測（以 `FOR UPDATE` 與 `revision` 保護，未以併發測試證明）、人工驗收。

## 派工者驗收（2026-12-21）

除 TestProductPhotosServed、TestHomeAndNotFound（工作樹未建前端）外全部通過。未驗證：併發修改、前端與人工驗收。

## 審查修正：重複提醒移到獨立子資源（2026-12-23）

審查指出 `suppliers.Similar` 不是標準 CRUD 動作，違反 `backend/AGENTS.md` 的慣例，查證屬實。查詢移到 `backend/handlers/similarsuppliers` 的 `Index`，路由改指向新套件。API 路徑、參數、回應與驗證都沒有改，OpenAPI 不需更動。

PostgreSQL 18.3、`TZ=UTC` 執行 `go test ./...`：頂層 61 項、子測試 55 項通過，略過 0（含真實多連線測試，前端已先建置）。`go vet`、`gofmt` 通過；`route:list` 確認 `/api/suppliers/similar` 仍先於 `/api/suppliers/{id}` 比對。

同一條慣例下，既有的 `inventory.Products`、`inventory.Overview`、`receiptorders.Lookup`、`receiptorders.Locations` 也不是標準動作，不屬於本工單，沒有更動。
