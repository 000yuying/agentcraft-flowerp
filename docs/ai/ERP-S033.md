# ERP-S033：後端 揀貨單、出貨單列印資料

日期：2026-12-22。分支：`feat/ERP-S033-pick-ship-docs`。基準：`origin/develop`（b75255f）。
用途：給 ERP-S034（前端列印與揀貨畫面）串接，也讓本人決定下方待定事項。狀態：待審查與人工驗收。

## 開工核對：設計稿與現有資料的落差

develop 上**沒有任何銷售訂單或出庫資料**，只有入庫。沒有來源就無法產生揀貨單，因此本次新增最小的「出貨單」資料（只有商品與數量）作為來源。這是新的資料模型，請本人確認（待決定 1）。

| 設計稿欄位 | 本次處理 |
|---|---|
| 訂單號、品項、SKU、數量、件數 | 有。單號 `SO-YYYYMMDD-NNNN` |
| 揀貨單號／波次 | 有。兩者合一為 `PK-YYYYMMDD-NNNN` |
| 儲位、走道順序 | 用該商品「最近一次點收入庫」的儲位（排除品項損壞與數量 0）；沒有就回 `null` 排最後。這不是即時的儲位庫存 |
| 建立人、完成人與時間 | 有 |
| 物流商、溫層、尺寸、物流單號、條碼 | 沒有資料來源，不提供（ERP-S059） |
| 寄件／收件人、地址、電話 | 沒有資料來源，不提供 |
| 批號 | 系統沒有批號，不提供 |
| 倉庫名稱（信義倉） | 系統沒有多倉庫，不提供 |
| 冷藏品排最後 | 商品沒有溫層屬性，只依儲位代碼排序 |
| 印表機、紙張、列印波次 | 屬前端／裝置（ERP-S034） |

## API（皆須 Bearer；權限依職位：查詢 `shipping.view`、寫入 `shipping.edit`；沿用每 IP 每分鐘 60 次寫入限制）

| 方法與路徑 | 說明 |
|---|---|
| GET /api/shipping-orders | 列表（含品項）；status、page、limit；回各狀態筆數 |
| GET /api/shipping-orders/{id} | 出貨單列印資料 |
| POST /api/shipping-orders | 建立；需 Idempotency-Key |
| POST /api/shipping-orders/print | `order_ids` 批次列印：記錄時間並回傳列印資料 |
| POST /api/pick-lists | `order_ids` 合併成揀貨單；需 Idempotency-Key |
| GET /api/pick-lists/{id} | 揀貨單列印資料 |
| POST /api/pick-lists/{id}/complete | 整張回報揀貨完成 |

錯誤：401 未登入、403 職位沒有權限、404 不存在、409 狀態不符或同鍵不同內容、422 輸入不合法。契約見 `docs/api/openapi.json`。

## 狀態與防重複

`pending`（待揀貨）→ `picking`（已排入揀貨單）→ `picked`（已揀貨）→ `packing`（待包裝）。

- 列印不挑狀態（設計稿允許未揀貨先印）。只有已揀貨者會改為待包裝；先印過的單，揀貨完成時直接進待包裝。重印保留第一次列印時間與列印人。
- 建立類用冪等鍵；完成與列印重複呼叫結果相同。
- 寫入在單一交易（五秒期限），依識別值順序鎖列；批次任一張不符就整批不寫入。
- **本次完全不扣庫存**，建立時也不檢查庫存是否足夠。

## 檔案

- `backend/actions/shipping.go`、`backend/handlers/`（`shippingorders`、`shippingorderprints`、`picklists`、`picklistcompletions`）
- `backend/database/migrations/2026_12_22_000033_create_shipping_orders.go`（`pick_lists`、`shipping_orders`、`shipping_order_lines`）
- `backend/tests/feature/shipping_test.go`
- 追加：`routes/api.go`、`migrations.go`、`inventory_demo_reset.go`（清除清單）、`docs/api/openapi.json`

## 驗證（2026-12-22，臨時容器 postgres:18.3-alpine，127.0.0.1:55433，用完已刪除）

| 指令 | 結果 |
|---|---|
| `go run . migrate`（APP_ENV=local） | 8 個 migration 成功 |
| `go test -p 2 -count=1 ./...`（含 `DATABASE_URL`、`ERP_CONCURRENCY_DATABASE_URL`） | 全部通過，含新舊並行測試與 OpenAPI 路由對照（23 個操作） |
| `go vet ./...`、`gofmt -l .` | 無輸出 |
| `node scripts/check-standard.mjs`、`node workspace-packages/engineering-standard/scripts/check.mjs` | 通過 |
| `git diff --check` | 通過 |
| `inventory:demo-reset`（demo 資料庫內先放出貨單與揀貨單再重置） | 成功，三張新表清空 |

首頁與商品照片測試需要前端建置產物：暫時複製 `flowerp-ERP-S049/frontend/dist`，測完已移除；本分支未自行建置前端。OpenAPI 回應 schema 沒有逐欄自動比對；未做 E2E 與人工驗收。

## 限制

- 不能取消、修改出貨單，也不能撤銷揀貨單。
- 只能整張回報完成；沒有逐項掃碼、缺貨回報、掃錯品項阻擋（手持稿有）。
- 儲位在建立揀貨單時固定；之後點收到別處不會更新。
- 示範資料不含出貨單。

## 待決定

1. 出貨單來源：本次由 API 手動建立（暫行）。是否正式採用，或改由銷售訂單／外部平台匯入？
2. 扣庫存時機：建議揀貨完成時扣，並共用 ERP-S049（未合併）的 `IssueStock` 防負庫存；另需決定缺貨與取消如何處理。
3. 收件人、寄件資料是否要保存（屬個資，需定保存與遮蔽規則）？沒有前，出貨單只能當內部裝箱清單。
4. 是否要逐項掃碼核對與缺貨回報，或另開工單？
5. 儲位是否要改為獨立的商品儲位資料？冷藏排序需商品溫層欄位。
6. 權限：已改用職位權限，倉管主任、揀貨員、出貨員與入庫員可寫入。揀貨員與出貨員目前權限相同，是否要分開？

## 併入 develop 與審查修正（2026-12-25）

- 併入最新 `develop`（#41、#42）。衝突都是同處追加，兩邊內容全部保留；OpenAPI 以 JSON 三方合併後重新輸出。
- 改用 ERP-S039 的職位權限：查詢 `shipping.view`、寫入 `shipping.edit`，已停用帳號一併擋下。職位對照測試補上 7 條路由。
- 依 Codex 審查意見，把列印、揀貨單與揀貨完成拆成獨立的資源處理器；API 路徑與回應不變。
- 驗證（postgres:18.3-alpine 臨時容器，`TZ=UTC`）：後端頂層 102 項全部通過，無略過，含並行測試；`go vet`、`gofmt`、兩項規範檢查通過。

「待決定」各項仍待本人決定，決定前請勿合併。
