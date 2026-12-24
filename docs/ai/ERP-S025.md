# ERP-S025：後端：盤點（平板）

- 日期：2026-12-22
- 分支：`feat/ERP-S025-stocktake-backend`（來自 origin/develop `b75255f`）
- 狀態：已實作，待 Code Review 與本人決定下列事項；未驗收。
- 範圍：後端、OpenAPI 與測試；沒有前端、沒有新增依賴。前端畫面另由 ERP-S026 處理。
- 依據：Portal 工單 ERP-S025、設計稿 `FlowERPCount`，並參考 `FlowERPRoles`、`ERPAnomaly`、`ERPStatesMobileA`、`ERPNegativeStock`。

## 這是什麼

倉管人員拿平板逐項數貨，送出後由主管覆核；覆核通過才改帳上庫存。設計稿的重點是「盲盤」：盤點時不顯示系統數量，避免照著數字數。

## 流程與 API

狀態：`counting`（盤點中）→ `submitted`（待覆核）→ `approved`（已核准）或 `rejected`（已退回，終態）。

| 方法與路徑 | 說明 | 誰可以 |
| --- | --- | --- |
| `GET /api/stocktakes` | 列表、狀態篩選、分頁、各狀態筆數 | 登入者 |
| `GET /api/stocktakes/{id}` | 明細；盤點中不回傳系統數量與差異 | 登入者 |
| `POST /api/stocktakes` | 建立，指定儲位與 1～100 項商品，需 `Idempotency-Key` | operator |
| `PUT /api/stocktakes/{id}/lines/{line}` | 填單一品項實盤數量，或標記「找不到這項」；可重複修改 | operator，僅盤點中 |
| `POST /api/stocktakes/{id}/submission` | 全部品項都有結果才可送出；送出當下快照帳上庫存 | operator |
| `POST /api/stocktakes/{id}/approval` | 覆核通過，庫存改為實盤數量並寫入調整流水 | 覆核人，且不是送出人 |
| `POST /api/stocktakes/{id}/rejection` | 退回，不動庫存 | 覆核人，且不是送出人 |

- 寫入共用既有的每 IP 每分鐘 60 次限制；交易期限五秒。
- 重送：建立以冪等鍵辨識（同鍵不同內容回 409）；送出、核准、退回對已在目標狀態的單回傳原結果。
- 錯誤代碼：`stocktake_forbidden`、`stocktake_self_review`（403）、`stocktake_not_found`（404）、`idempotency_conflict`、`stocktake_state`、`stock_changed`（409）、`invalid_stocktake`、`stocktake_incomplete`（422）。
- 覆核通過時依商品 id 鎖庫存；任一品項帳上庫存和送出時快照不同，就整張回 409 `stock_changed`，完全不調整。
- 標記「找不到」的品項覆核通過時不調整庫存，`stock_after` 為 null。
- 單號：`CNT-YYYYMMDD-流水（至少四位）`，臺北時間，比照入庫單。
- 覆核權限：依職位 `stocktakes.approve`，目前只有倉管主任；不能覆核自己送出的單（ERP-S072 整合時由個人名單改為職位權限）。
- migration：`2026_12_22_000001_create_stocktakes`，新增 `stocktakes`、`stocktake_lines`、`stock_adjustments`。三張表都已加入示範站重置的刪除清單，並有測試。

## 與文件、設計稿的落差

- 商品沒有綁儲位：設計稿以「貨架」帶出品項，但資料庫裡商品和儲位沒有關聯。目前由建立的人自己指定要盤哪些商品，儲位只當作標示。
- 盲盤沒辦法完全保證：`GET /api/products`、`/api/inventory-overview` 本來就會回傳庫存，盤點人員從其他畫面仍看得到系統數量。
- 角色只有 operator／viewer，沒有「倉管主任／主管」；覆核權限先用獨立的表處理（與 ERP-S031 採購核准做法一致：決定前沒有人有權限）。
- 盤點中掃到不在清單上的商品：設計稿沒畫，未實作。
- `ERPAnomaly` 的「盤差超標 ±2%」屬於 ERP-S053 異常功能，本輪未做。
- `ERPNegativeStock`／`ERPDamageMobile` 的「建立盤點任務」屬於 ERP-S049／S050，本輪只提供建立盤點單 API。

## 與其他未合併分支的重疊

以下是共用的登記檔，合併時一定會衝突，但內容可以並存，按順序合併即可：

- `backend/routes/api.go`（import 與路由各加一段）：ERP-S031、ERP-S041 也改。
- `backend/database/migrations/migrations.go`（各加一行）：ERP-S031、ERP-S041 也改。
- `backend/commands/inventory_demo_reset.go` 的 `demoResetTables` 同一行：ERP-S031 也改，合併時兩邊的表都要保留，盤點的四張表要排在 `products`、`storage_locations`、`users` 之前。
- `docs/api/openapi.json`：本分支只新增（1155 行新增、0 行刪除）；ERP-S031 有大幅重新排版，合併時要以 JSON 層級合併。
- `docs/progress.md`：只在開頭加一段本任務。
- 沒有改 `public_demo_test.go`、`models/user.go`；示範重置測試放在本任務自己的 `stocktakes_test.go`。

## 待本人決定

1. 誰是覆核人：已由 ERP-S039 職位權限決定，為倉管主任。
2. 「找不到這項」覆核通過後怎麼處理。目前不調整庫存。建議：當作實盤 0 並寫調整流水（業界常見做法）；另一個選項：強制要重盤，不准直接核准。
3. 送出後到覆核之間庫存有變動。目前整張擋下，只能退回重盤。建議：改成在覆核時套用差額（實盤減快照），保留期間的進出；另一個選項：盤點期間凍結該批商品的進出。
4. 系統數量的快照時間點。目前是送出時。建議：維持送出時；另一個選項：建立盤點單時就快照並凍結。
5. 送出人不能覆核自己的單：目前有擋（比照 ERP-S031）。請確認是否要保留。
6. 退回後怎麼處理。目前是終態，要重盤就另建一張。建議：維持；另一個選項：退回後回到盤點中、讓同一張單重盤。
7. 退回是否要求必填原因。目前選填。建議：必填，讓盤點人知道要重盤什麼。
8. 誰可以填數量。目前任何 operator 都可以填任何一張盤點中的單。建議：維持，方便多人分工；另一個選項：只限建立人。
9. 盤差超過門檻（設計稿寫 ±2%）是否擋下或升級處理：建議等 ERP-S053 一起定。

## 驗證（2026-12-22）

臨時 `postgres:18.3-alpine` 容器，隨機空閒埠，用完已移除。

| 指令 | 結果 |
| --- | --- |
| `go test ./tests/feature -run Stocktake -count=1 -v`（backend） | 6 項全部通過：建立／重送／衝突／驗證、盲盤／送出／覆核調整、覆核防呆（權限、自我覆核、庫存變動、退回）、失敗整筆回滾、HTTP API 與權限、示範重置清除。 |
| 把示範重置清單還原後重跑 `TestDemoResetClearsStocktakes` | 如預期失敗（外鍵擋下），證明測試有效；之後已還原修改。 |
| `go test ./... -count=1`（backend） | 只有 `TestProductPhotosServed`、`TestHomeAndNotFound` 失敗，原因是本工作樹沒有前端建置產物；其他全部通過（含 OpenAPI 雙向比對與新增的盤點 schema 欄位比對）。 |
| `go vet ./...`、`gofmt -l .` | 通過，沒有差異。 |
| `node scripts/check-standard.mjs`、規範 `check.mjs` | 通過。 |
| `git diff --check` | 通過。 |

未執行：前端與 E2E、多連線併發覆核實測（以 `FOR UPDATE` 鎖單與鎖商品，未以併發測試證明）、gitleaks 掃描、人工驗收。

## 更新（2026-12-25）

系統數量改在點數當下記錄，不是送出時；點數後庫存有變動的品項要重新盤點。填過數量的人也不能覆核。詳見 [ERP-S072](ERP-S072.md)。
