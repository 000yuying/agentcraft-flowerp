```yaml
task: ERP-S072
title: 整合庫存異動後端：出庫預檢、退貨、報廢、盤點
branch: feat/ERP-S072-inventory-changes
base_sha: 6b90ebc
status: 待審查
related: ERP-S049（PR #36）、ERP-S035（PR #34）、ERP-S047（PR #35）、ERP-S025（PR #33）
unfinished:
  - 四項功能的前端畫面
decisions_needed: 見「待本人決定」
```

# ERP-S072 整合庫存異動後端

把四個互相衝突的 PR 合成一個，並改用職位權限。給審查者與接手的人看。

## 四項功能與權限

| 功能 | 來源 | 查詢 | 登記 | 覆核 |
|---|---|---|---|---|
| 出庫預檢 | PR #36 | inventory.view | 只讀，不寫入 | － |
| 退貨 | PR #34 | returns.view | returns.edit | － |
| 報廢 | PR #35 | scraps.view | scraps.edit | － |
| 盤點 | PR #33 | stocktakes.view | stocktakes.edit | stocktakes.approve，且不能是送出人 |

各功能的規則見 [ERP-S049](ERP-S049.md)、[ERP-S035](ERP-S035.md)、[ERP-S047](ERP-S047.md)、[ERP-S025](ERP-S025.md)。

## 整合時的修改

- 14 條路由宣告職位權限；寫入動作在交易內再檢查一次。權限表沒有修改。
- 盤點覆核改看職位，不建立 `stocktake_reviewers`。該表從未進入 develop，不需要移除用的 migration。
- 示範重置納入六張新資料表。
- 新增跨功能測試與職位對照；盤點並行測試的清理步驟補上分批收貨資料。
- 不含出貨單（PR #37）。

## 待本人決定

1. 退供應商時若沒有指定原進貨單，系統無法判斷是否為損壞品，仍會扣可用庫存。建議必選原進貨單。
2. 部分到貨的進貨單要整張收完才能退貨。建議維持。
3. 報廢登記後立即扣庫存，沒有核准。設計稿有核准流程，建議另開工單。
4. 出貨員沒有庫存檢視權限，不能使用出庫預檢。
5. 採購可以登記客戶退貨並加回庫存，因為權限表沒有區分退貨種類。
6. 庫存不足的錯誤代碼不一致（`insufficient_stock`、`return_exceeds_stock`），不影響正確性。

## 測試

環境：自建 PostgreSQL 18.3 容器、`TZ=UTC`、`APP_ENV=local`。

| 檢查 | 結果 |
|---|---|
| `go test -count=1 ./...`（含並行） | 頂層 143 項、子測試 100 項通過，略過 0 |
| `go test -race -count=1 ./...` | 通過 |
| `go vet`、`gofmt` | 通過 |
| 前端 `npm test`、`npm run build` | 通過（前端未修改） |
| 兩項工程規範檢查 | 通過 |
| develop 示範資料升級 | 帳號、職位、商品、庫存、入庫單與流水數量不變；結構與全新安裝相同；升級後重置兩次成功 |

未執行瀏覽器測試，因為沒有畫面變更。
