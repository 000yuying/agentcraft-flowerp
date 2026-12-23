# ERP-S031：後端：採購單建立與核准

- 日期：2026-12-21
- 分支：`feat/ERP-S031-purchase-orders-backend`
- 狀態：已實作，待 Code Review 與本人決定下列事項；未驗收。
- 範圍：後端、OpenAPI 與測試；沒有前端、沒有新增依賴。
- 依據：Portal 工單 ERP-S031、設計稿 `ERPPurchase`、`ERPPurchaseMobile`、`ERPPermissions`。

## 流程與 API

狀態：`draft`（草稿）→ `pending_approval`（待核准）→ `approved`（已核准）或 `rejected`（已退回）。已退回可修改後重新送審。

| 方法與路徑 | 說明 | 誰可以 |
| --- | --- | --- |
| `GET /api/purchase-orders` | 列表、狀態篩選、分頁、各狀態筆數 | 登入者 |
| `GET /api/purchase-orders/{id}` | 明細、現有／安全／在途量、操作紀錄 | 登入者 |
| `POST /api/purchase-orders` | 建立草稿，需 `Idempotency-Key` | operator |
| `PUT /api/purchase-orders/{id}` | 修改草稿或已退回單 | 建立人 |
| `POST /api/purchase-orders/{id}/submission` | 送出核准 | 建立人 |
| `POST /api/purchase-orders/{id}/approval` | 核准 | 有核准上限者，且不是建立人 |
| `POST /api/purchase-orders/{id}/rejection` | 退回，原因必填 | 有核准上限者，且不是建立人 |

- 寫入共用既有的每 IP 每分鐘 60 次限制。
- 修改、送審、核准、退回都要帶 `revision`（單據版本）；修改與送審會加一。舊版本的核准請求不會套用到改過的內容，回 409。
- 重送：建立以冪等鍵辨識；送審、核准、退回以同一版本重送回原單。`PUT` 重送回 409，重新讀取即可。
- 金額為新臺幣整數元；營業稅 5% 四捨五入至元；核准上限比較含稅總計。
- 草稿的單價可省略（庫存總覽只帶得出商品與數量），送審前必填。一張單只有一個供應商。
- 退回原因：`quantity_too_high` 數量太多、`price_abnormal` 單價異常、`change_supplier` 改其他供應商、`delivery_too_late` 交期太晚、`other` 其他。
- 核准權限：`users.purchase_approval_limit`，預設 `NULL`（沒有權限）。目前沒有任何指令或 API 會設定它。
- migration：`2026_12_21_000001_create_purchase_orders`（三個新資料表與一個欄位）。示範站重置一併清除採購資料。

## 與文件、設計稿的落差

- 現有角色只有 operator／viewer，沒有設計稿的「採購」「倉管主任」；暫以 operator 代表採購。
- 供應商沒有付款條件、進價、聯絡方式；商品沒有單位與單價；沒有倉庫資料。畫面上的這些欄位本輪沒有。
- 「傳給供應商」（PDF、LINE、信件）、「供應商確認交期」、預覽 PDF 未實作。
- 設計稿手機版寫「退回後採購單回到草稿」，桌機版顯示「已退回」；採 `rejected` 狀態且可編輯。
- 設計稿單號為兩位流水；沿用入庫單慣例 `PO-YYYYMMDD-id（至少四位）`。
- 在途量沿用 ERP-S023 定案（pending 入庫單）。已核准的採購單不會建立入庫單，也不計入在途，補貨建議仍會提示同一商品。
- `approval_reasons` 只有超過 30,000 與加急，沒有「首次合作供應商」。

## 待本人決定

1. 誰是核准人、怎麼指派。建議：待 ERP-S039 職位權限；之前另加指令指定上限（倉管主任 100,000）。另一選項：在 ERP-S039 前新增第三種角色。
2. 未超過 30,000、非新供應商、非加急的單是否免核准。建議：暫維持全部都要核准（目前行為）；另一選項：送審即自動核准。
3. 超過核准人上限時的上一層。目前停在待核准、無人可核。建議：ERP-S039 定義上一層職位；另一選項：先指定一個更高上限的帳號。
4. 「首次合作」定義。建議：該供應商沒有已核准採購單且沒有已點收入庫單；另一選項：供應商資料加人工標記（ERP-11）。
5. 核准後的在途量。建議：核准時建立 pending 入庫單（沿用現有公式）；另一選項：在途公式加計已核准未收貨的採購單。前者需先定分批收貨與取消規則。
6. 取消或刪除草稿、撤回待核准單：設計稿沒有，未實作。建議：另開工單。
7. 退回是否也受核准上限限制。目前不受限（退回不會花錢）。

## 驗證（2026-12-21）

臨時 `postgres:18.3-alpine` 容器（用完已移除）。

| 指令 | 結果 |
| --- | --- |
| `go test ./tests/feature -run 'PurchaseOrder\|OpenAPI\|DemoReset' -count=1 -v`（backend） | 通過；23 個 API 操作雙向比對。 |
| `go test ./...`（backend） | 只有 `TestProductPhotosServed`、`TestHomeAndNotFound` 失敗，原因是本工作樹沒有前端建置產物；其他通過。 |
| `go vet ./...`、`go build ./...`、`gofmt -l .` | 通過，無差異。 |
| `node scripts/check-standard.mjs`、規範 `check.mjs` | 通過。 |
| `git diff --check` | 通過。 |

未執行：前端建置與 E2E、多連線併發核准實測（以 `FOR UPDATE` 鎖單據，未以併發測試證明）、人工驗收。

## 派工者驗收（2026-12-21）

除 TestProductPhotosServed、TestHomeAndNotFound（工作樹未建前端）外全部通過。未驗證：併發核准實測、前端與人工驗收。
