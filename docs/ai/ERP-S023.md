# ERP-S023：後端：庫存總覽與補貨建議

- 日期：2026-12-19
- 分支：`feat/ERP-S023-inventory-overview-backend`
- 狀態：受阻，等待本人確認業務規則；尚未實作 API。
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
