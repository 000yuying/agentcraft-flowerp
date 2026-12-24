# ERP-S035：後端 退貨（退供應商、客戶退回）

日期：2026-12-22。分支：`feat/ERP-S035-returns-backend`。基準：`origin/develop`（b75255f）。

## 依據

- 工單 ERP-S035、設計稿「ERPReturns」（退供應商 RTV 與客戶退回 RMA 兩種情境）。
- 範圍只含後端、OpenAPI 與測試；不含前端、Portal，不 commit、不 push。

## API（皆須 Bearer，查詢需 `returns.view`，POST 需 `returns.edit`）

| 方法與路徑 | 說明 |
| --- | --- |
| GET /api/return-orders | 列表；kind、supplier_id、date_from／date_to、sort、page、limit；回 counts（all／supplier／customer）與 pagination |
| GET /api/return-orders/{id} | 單張明細 |
| POST /api/return-orders | 建立；需 Idempotency-Key；同鍵同內容回原單，內容不同 409 |

契約見 `docs/api/openapi.json`（新增 `ReturnOrder`、`ReturnOrderLine`、`ReturnInput`、`ReturnCounts`），並由既有路由對照測試保證與實作一致。

## 規則（本次實作的解讀）

- 建立即完成，沒有草稿或核可狀態；庫存在建立時於單一交易內變動，任一品項失敗整張回滾。
- 單號：退供應商 `RTV-YYYYMMDD-NNNN`，客戶退回 `RMA-YYYYMMDD-NNNN`（台北日期、單據 id）。
- 退供應商 reason：box_damaged、quality_defect、other 扣庫存（不得超過現有庫存，409 `return_exceeds_stock`）；oversent（供應商多送）未入帳、直接退回，不動庫存。對應設計稿「已扣庫存」與「未入帳 · 直接退回」。
- 指定原進貨單（receipt_order_id）時：須同供應商、已點收；品項須在該單內；同一單同商品 oversent 以外的歷次累計退貨量不得超過該行點收數量（409 `return_exceeds_original`）；oversent 不計入、也不受此上限，並鎖住進貨單避免並行重複退。
- 原進貨單點收為 item_damaged 的品項沒有加入可用庫存；指定該單退回時不扣庫存，disposition 記為 direct，但仍受點收數量限制。
- 客戶退回 reason 為檢驗結果：resellable 回儲位並加庫存（必須帶 location_id）；packaging_defect 轉退供應商、scrap 報廢，皆不動庫存。
- 鑑賞期：提供 original_shipped_on 且以台北日期計超過 7 天（相差大於 7 日），須填 late_refund_reason，否則 422 `late_refund_reason_required`；結果存 `over_trial_period`。
- 金額 amount 為新臺幣整數元，由呼叫端提供（商品目前沒有價格欄位），合計於 total_amount。
- 同一張單商品不可重複；明細依商品 id 排序處理，鎖列順序固定。
- 檢視者只能讀；寫入沿用每 IP 每分鐘 60 次限制。

## 資料表

`return_orders`、`return_order_lines`（migration `2026_12_22_000001_create_return_orders`）；請求內容以 SHA-256 雜湊保存做冪等比對。已加入 `inventory:demo-reset` 清除清單，示範資料種子不新增退貨單。

## 驗證

於臨時 PostgreSQL 容器執行（用完移除）：

- `go test ./...`：除 `TestProductPhotosServed`、`TestHomeAndNotFound`（未建前端，預期失敗）外全部通過，含新增 `tests/feature/return_orders_test.go` 與 `support/returnorders` 單元測試。
- `go vet ./...`、`gofmt -l .` 無輸出；`node scripts/check-standard.mjs` 結果見回報。

測試涵蓋：扣庫存與直接退回、冪等重送與衝突、超過庫存、超過原進貨累計、供應商／原單／商品／儲位錯誤、輸入驗證、檢視者拒絕、客戶退回三種去向、鑑賞期邊界、故障注入回滾、HTTP 權限與列表驗證、示範重置清除。

## 與設計稿的落差與待決定

1. 批號：設計稿以批號（L-1201）為單位檢查「不得超過該批號現有庫存」，目前系統沒有批號資料（另有批號效期工單）；本次以商品總庫存為上限。建議批號工單完成後再加 lot_id。
2. 客戶退回的「原出貨單／原出貨數量」：系統沒有出貨單資料，無法核對「退回數量超過原出貨數量」；目前 original_reference 與 original_shipped_on 只是自填。建議出貨單工單完成後改為外鍵並加數量上限。
3. 退款「需主任核可」：現有角色只有 viewer／operator，沒有主任；目前只要求填原因。建議職位權限工單加入核可角色後再做核准流程。
4. 處理進度（設計稿的步驟列）、取件狀態：目前單據建立即完成，沒有狀態欄。建議是否需要草稿／待取件／完成三態由本人決定。
5. 包裝瑕疵「退供應商（併入 RTV）」：目前只記錄去向，不自動建立或併入退供應商單。建議保持人工建立。
6. 報廢「開報廢單 SC-118」：報廢單屬破損報廢工單，這裡只記錄 scrap，不建立報廢單。
7. 金額由呼叫端傳入，鑑賞期天數（7）與計算方式（出貨日起算、相差大於 7 日）為依設計稿「第 11 天」的推定，請確認。
8. 原因代碼（外箱破損、品質不良、供應商多送、其他；可再售、包裝瑕疵、報廢）取自設計稿文字，若要增減請於前端工單前決定。
9. 設計稿的列印退貨單、供應商折讓單未實作。

## 重疊提醒

只新增檔案，另修改 `routes/api.go`（加三條路由）、`database/migrations/migrations.go`（加一筆）、`commands/inventory_demo_reset.go`（重置清單）、`docs/api/openapi.json`（只新增）、`docs/progress.md`（追加）。ERP-S031 採購單、ERP-S041 供應商若也改這些檔案，合併時會在上述附加位置產生簡單衝突。

## 審查修正：多送退回與已點收額度分開（2026-12-23）

原本先退 2 件多送，就會讓已點收的 10 件只剩 8 件可退。現在只有會扣庫存的退貨計入與受限於已點收數量；多送不動庫存，兩者互不影響。同一張單的不同商品可以混用原因，任一品項超過上限時整張不成立。同商品仍不可在同一張單重複，要分兩張單。

待人決定：多送數量要用什麼核對？目前進貨單沒有記錄未入帳的多送數量，系統只檢查單行 1～1,000,000 件及品項屬於原單，無法確認填寫的多送數量是否屬實。它不影響庫存，但會寫進退貨單與金額合計。

1. 點收時另記「多送未入帳」數量，退回累計不得超過它（建議；需新增欄位並調整點收畫面，另開工單）。
2. 維持人工填寫，不核對。

## 審查修正：未入帳的損壞品退回不扣庫存（2026-12-23）

審查指出，點收為「品項損壞」的商品沒有加入可用庫存，退供應商時卻仍扣庫存。測試重現：庫存 10 件良品，點收 5 件損壞品後仍是 10；退回 2 件損壞品，良品被扣成 8。

- 入帳狀態可以確定：進貨單每項商品只有一行、一種品況，點收完成後不能修改；`item_damaged` 整行都沒入帳，`good` 與 `box_damaged` 整行都已入帳。
- 指定原進貨單且該行為 `item_damaged` 時，box_damaged、quality_defect、other 都改記 `direct`，不動庫存，也不受現有庫存限制。
- 可退額度沿用前一次修正：多送不計入也不受限；其他原因累計不得超過點收數量，未入帳的損壞品也一樣。改以原因判斷，避免損壞品記為 `direct` 後漏算。
- 重送回原單；任一品項超過上限時整張不成立；並行退貨由進貨單的列鎖保護，已用四條真實連線測試。
- 沒有新增欄位或 migration。

驗證：新測試在修正前失敗、修正後通過。PostgreSQL 18.3、`TZ=UTC` 執行 `go test ./...`：頂層 70 項、子測試 57 項通過，略過 0。`go vet`、`gofmt`、兩項工程規範檢查通過。

待人決定：沒有指定原進貨單時，系統無法判斷退回的是良品還是未入帳的損壞品。目前維持原行為，依原因扣庫存，所以損壞品若沒選原單，仍會多扣良品。

1. 退供應商時，除多送外一律要選原進貨單（建議；資料最準，但找不到原單的舊貨無法退）。
2. 維持可不選，由前端提醒「退回點收時已損壞的商品，請選原進貨單」。
