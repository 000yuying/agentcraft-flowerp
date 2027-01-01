# ERP-S047：破損與報廢登記（後端）

日期：2026-12-22。分支：`feat/ERP-S047-scrap-backend`。基準：最新 `develop`（b75255f）。

## 依據

- 工單：Portal `tasks/ERP-S047.md`（唯讀）。
- 設計稿：`ERPDamage.dc.html`（破損報廢，ERP-14）與 `FeatureChecklist.dc.html`。

## 範圍

只做後端：報廢登記、庫存扣減、列表與單筆查詢。不含前端、核准流程、報表匯出、操作紀錄頁。

## 完成內容

- 新資料表 `stock_scraps`（遷移 `2026_12_22_000001_create_stock_scraps`）：商品、數量、原因、備註、報廢後庫存、冪等鍵、登記人、時間。單號 `SC-000123` 由 id 即時組出，不另存；不足六位補零，超過六位完整保留（如 `SC-1000000`）。
- `POST /api/scraps`：operator 限定、需 `Idempotency-Key`。同一交易內鎖商品列、檢查庫存、扣庫存並寫單；同鍵同內容回原單、同鍵不同內容 409；庫存不足 409 `insufficient_stock` 且不動資料；任何寫入失敗整筆回滾。
- `GET /api/scraps`：商品、原因、日期區間篩選與分頁，回傳 `summary`（筆數與報廢總數量）。檢視者可讀。
- `GET /api/scraps/{id}`。
- 示範重置：`stock_scraps` 已加入 `demoResetTables`（排在 `stock_receipts` 前）。
- OpenAPI 只追加 `/api/scraps`、`/api/scraps/{id}` 與 `Scrap`、`ScrapInput`、`ScrapReason` 三個 schema；既有內容未改（契約測試比對實際路由）。

## 文件與程式落差

1. 設計稿以「金額（成本 NT$）」判斷是否超過 NT$2,000 需主任核准，且列表顯示金額、本月報廢金額；程式的 `products` 沒有成本或單價欄位，無法計算金額。
2. 設計稿需要「倉管主任」核准；程式只有 `viewer`、`operator` 兩種 `inventory_role`，沒有主任角色。
3. 設計稿的批號、儲位（A3-01）、去向（報廢區 X-01）、外箱／品項照片、登記人「系統自動」（過期自動鎖定）：後端目前沒有批號（ERP 批號效期是另一個功能）、商品沒有儲位欄位、沒有檔案上傳。本次都不做。
4. 設計稿有「匯出本月報表」「最多原因」「最多品項」統計：本次只提供 `summary`（筆數與數量）；其他統計待前端工單確認需要再加。
5. 工單前置為 ERP-S022（前端改版），與後端範圍無實質相依。

## 待決定（附建議）

| # | 事項 | 本次暫行做法 | 建議 |
|---|------|------------|------|
| 1 | 原因分類 | 照設計稿六種代碼：expired、dropped、box_damaged、package_leak、quality_defect、customer_return；只在程式驗證（`support/scraps`），資料庫不加約束，改清單不必遷移 | 「客退報廢」可能屬退貨流程（#34），建議確認是否保留；其餘沿用 |
| 2 | 核可門檻與流程 | 沒有核准流程，operator 登記即生效 | 先決定是否要做。要做需先有商品成本與主任角色；建議另開工單（成本欄位、角色、核准／退回 API），門檻 NT$2,000 做成設定值而非寫死 |
| 3 | 扣庫存時機 | 登記當下立即扣 | 若採核准制，建議「待核准不扣、核准才扣」（符合設計稿文案），並在登記時檢查庫存足夠；本次結構可再加 `status` 欄位擴充 |
| 4 | 商品成本 | 不處理 | 若要金額統計，建議在 `products` 加 `unit_cost`（整數，新台幣元），報廢單登記時快照成本 |
| 5 | 數量上限 | 1～1,000,000，沿用入庫 | 沿用即可 |
| 6 | 檢視者權限 | 可讀列表、不可登記 | 沿用入庫權限模型 |
| 7 | 報廢單可否更正或作廢 | 不提供（扣庫存不可逆） | 建議以「反向調整單」處理，與盤點（#33）調整機制一致後再做 |

## 與其他未合併 PR 重疊的檔案

- `backend/routes/api.go`：只在最後追加三行路由與一行 import。
- `backend/database/migrations/migrations.go`：追加一筆遷移（日期 2026_12_22_000001）。
- `backend/commands/inventory_demo_reset.go`：`demoResetTables` 插入 `"stock_scraps"`（在 `stock_receipts` 前），同一行可能與 #30、#33、#34 衝突，合併時需把各自新表依外鍵順序合在一起。
- `docs/api/openapi.json`：追加兩條 path 與三個 schema；各 PR 都在尾端追加，預期要手動合併。
- `docs/progress.md`：尾端追加一節。

其餘皆為新檔案。與盤點 #33 的 `stock_adjustments` 不相依；報廢以獨立表記錄，若日後要統一庫存調整流水，可由報廢單與盤點調整共同寫入一張調整表，需另案決定。

## 測試

見 progress.md 對應段；新增測試在 `backend/tests/feature/scraps_test.go` 與 `scraps_concurrency_test.go`。併發測試沿用 `ERP_CONCURRENCY_DATABASE_URL` 閘門，未設定時略過。

## 限制

- 未實測真實前端整合；契約與實作以 OpenAPI 契約測試比對路由，欄位格式以功能測試覆蓋。
- 未 commit、push、開 PR；Portal 全域進度由派工者同步。

## 審查修正：單號超過六位不再截斷（2026-12-23）

原本 id 1000000 會顯示成 `SC-100000`，與既有單號重複。現在只在不足六位時補零。登記、重送、單筆與列表共用同一段查詢，一併修正；沒有依單號搜尋的功能，示範資料也不含報廢單，其他後端程式沒有同樣寫法。OpenAPI 原本就允許六位以上，不需修改。
