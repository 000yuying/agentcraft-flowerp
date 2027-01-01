# ERP-S049：後端負庫存擋下

日期：2026-12-22。分支：`feat/ERP-S049-negative-stock-guard`。基準：`origin/develop`（b75255f）。

## 這是什麼

設計稿 ERP-15（`ERPNegativeStock`）規定：出貨、調撥、報廢、退供應商、盤點調整等所有會扣庫存的動作，送出前都要檢查；只要任一品項會變成負數就整張擋下，沒有「強制送出」，也不能由職位權限關閉。本任務提供後端的共用防線與預覽 API，讓之後的出庫單據與前端（ERP-S050）共用同一套規則。

## 既有路徑盤點（develop b75255f）

| 路徑 | 動作 | 是否扣庫存 | 負庫存防護 | 併發 |
| --- | --- | --- | --- | --- |
| `POST /api/receipts`（`actions.ReceiveStock`） | 單品入庫 | 否，只加 | `StockAfterReceipt` 擋既有負數與溢位 | 單一商品 `for update`，有真實多連線測試 |
| `POST /api/receipt-orders/{id}/receive`（`actions.ReceiveReceiptOrder`） | 點收入庫 | 否，只加；`item_damaged` 不入帳 | 同上 | 單據列 `for update`，品項依 `product_id` 排序逐一 `for update`，順序固定不會死結 |
| `inventory:seed-demo`、`inventory:demo-reset` | 建示範資料 | 否，只加 | 同上 | 指令內 `for update` |
| 資料庫 | — | — | `products.stock >= 0`、`stock_receipts.stock_after >= 0`、`receipt_order_lines.stock_after >= 0` CHECK（建立資料表的 migration 即有） | — |

結論：develop 目前**沒有任何扣庫存的 API**，所以沒有可被繞過的出庫路徑；資料庫 CHECK 已是最後防線，不需要新 migration。

尚未合併、會動到庫存的 PR（本任務未修改，只核對）：

- #34 ERP-S035 退貨：退供應商扣庫存，已 `for update` 後檢查 `ErrReturnExceedsStock` 回 409 `return_exceeds_stock`，資料庫 CHECK 兜底。逐列鎖定順序依請求內容，多張退貨單同時扣同一批商品時有死結可能（Postgres 會偵測並讓其中一筆失敗，不會變負數）。
- #33 ERP-S025 盤點：覆核時把庫存設為實盤數（`counted_quantity >= 0`），依 ID 排序 `for update`，帳上數量在送審後變動會擋下；不會產生負數。

## 本次修改

- `backend/support/inventory/issue.go`：`StockAfterIssue`、`ErrInsufficientStock`、`ErrInvalidIssueQuantity`；純函式與單元測試 `issue_test.go`。
- `backend/actions/stock_issues.go`：
  - `IssueStock`：所有扣庫存動作共用的防線。交易內依商品 ID 順序 `for update`，任一品項不足就回 `*InsufficientStockError`（`errors.Is(err, inventory.ErrInsufficientStock)` 成立，`Lines` 列出所有不足品項），一個都不扣；在呼叫端交易內呼叫時一起提交或回滾。
  - `CheckIssue`：唯讀預覽，不上鎖、不寫入。
  - 輸入規則：1～100 個品項、同一商品不可重複、數量 1～1,000,000。
- `backend/handlers/stockchecks/stockchecks.go` 與 `routes/api.go` 追加一行：`POST /api/stock-checks`，登入即可呼叫（含檢視者），回 `{data:{allowed, lines:[{product_id, sku, name, available, requested, after, reorder_level, status}]}}`，`status` 為 `ok`／`low_stock`（扣完後小於或等於安全存量，與庫存總覽 `low_stock` 同定義）／`insufficient`；錯誤 422 `invalid_stock_check`、404 `product_not_found`、409 `stock_limit`、401、400、413、500。數量欄位沿用既有慣例以字串回傳。
- `docs/api/openapi.json`：只追加 `/api/stock-checks` 與 `StockCheckInput`、`StockCheckLine`、`StockCheckResult`。
- 測試：`tests/feature/stock_issues_test.go`（整張擋下、剛好扣到 0、輸入錯誤不扣、資料庫 CHECK 兜底、API 正常與失敗情境）、`stock_issues_concurrency_test.go`（真實多連線）、`stock_checks_contract_test.go`（OpenAPI 欄位、型別、必填、狀態列舉與實作結構比對）。

## 驗證（實際執行）

臨時 `postgres:18.3-alpine` 容器，`backend` 目錄：

- `go test ./... -count=1`：除 `TestProductPhotosServed`、`TestHomeAndNotFound`（工作樹未建前端，預期失敗）外全部通過；feature 套件 46 項頂層測試通過，兩項併發測試因未設環境變數跳過。
- 另建 `_concurrency` 資料庫並執行實際 migration 後，`ERP_CONCURRENCY_DATABASE_URL=... go test -race ./tests/feature -run ConcurrentConnections -count=1`：`TestReceiptConcurrentConnections`、`TestIssueStockConcurrentConnectionsNeverGoNegative` 連跑三次通過（四個不同 PostgreSQL 連線同時從 5 個各扣 2 個、兩兩以相反順序送出：兩次成功、兩次擋下、庫存停在 1）。暫時拿掉 `for update` 時該測試失敗（死結），確認測試能抓到缺鎖。
- 另建資料庫執行 migrate 與 `inventory:seed-demo --yes`：42 項商品最低庫存 0，`stock_receipts`、`receipt_order_lines` 沒有負的 `stock_after`；`products` 有 `products_stock_check`。`inventory:demo-reset` 因未設 `FLOWERP_DEMO_MODE` 拒絕執行，未跑，但它重建時呼叫同一個 `SeedDemo`。
- `go vet ./...` 通過；`gofmt -l .` 無輸出；`node scripts/check-standard.mjs`、`node workspace-packages/engineering-standard/scripts/check.mjs` 通過；`git diff --check` 通過。

## 落差與未完成

- 出貨（ERP-S033）、調撥、報廢等扣庫存單據 API 尚未存在；`IssueStock` 目前只有測試呼叫，要等那些工單接上。#34 退貨目前用自己的檢查，合併後可改呼叫 `IssueStock` 統一錯誤格式與鎖定順序（需另開工單或在 #34 調整）。
- 設計稿「擋下事件記到異常儀表板與操作紀錄」：目前沒有操作紀錄或異常資料表，未做。
- 設計稿擋下對話框的三個處理方式（建立盤點任務、拆單出貨、前往待處理區）依賴盤點、出貨、待處理區功能，本任務不做。
- 「帳上可用」目前等於 `products.stock`；尚無保留量（已揀未出）與儲位別庫存，多倉／多儲位上線後要調整計算。
- 前端 ERP-S050、人工驗收未做。

## 與未合併 PR 的重疊檔案

`backend/routes/api.go`（#30、#31、#33、#34 都改；本次只在 `API()` 最後追加一行與一個 import）、`docs/api/openapi.json`（四個 PR 都改；本次只追加）、`docs/progress.md`（四個 PR 都改；本次只追加段落）。未修改 `migrations.go` 與 `inventory_demo_reset.go`。其餘皆為新檔案。

## 待人決定

1. **是否允許主任覆寫**：建議不允許。設計稿已寫明「沒有強制送出按鈕」「不能由職位權限關閉」，本次照此實作；如需例外，建議改走「先盤點或待處理區入帳（需主任確認）再出貨」，不在出庫時放寬。
2. **出庫被擋時的錯誤格式**：建議 409，`message` 為 `insufficient_stock`，另帶 `lines` 陣列（欄位同 `StockCheckLine`，只列不足品項），讓前端不必再呼叫一次預覽就能畫出設計稿的「帳上／本次要出／會變成」。既有 `Error` schema 只有 `message`，需要新增 `InsufficientStockError` schema；第一個出庫 API 上線時一起定案。
3. **預覽 API 是否保留給所有登入者**：建議保留（唯讀、與 `/api/products` 可見資料相同）；若要限制為作業員，請告知。
4. **`low_stock` 是否含等於**：建議沿用庫存總覽「小於或等於安全存量」的定義，維持一致。
