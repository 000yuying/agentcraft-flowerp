# ERP-S008：手機版建立預計入庫單未送出

日期：2026-12-09。分支 `feat/ERP-S008-mobile-create`，起點 `be1ed1f`。開始時工作目錄乾淨；本輪沒有 commit、合併或發布。

## 現象及判讀

使用者提供 Claude 於乾淨資料庫實跑的結果：桌面 7 項通過，Pixel 7 的四個建立相關流程未發出 POST。本輪依限制未執行瀏覽器或資料庫，沒有修正前後的瀏覽器重現證據，**尚未確認未送出事件的根因，也不能宣稱手機問題已排除**。

靜態追查範圍包含 CreateOrderView.vue、App.vue、style.css、tokens.css、inventory.ts、單元測試與 receipt.spec.ts：

- 建立按鈕位於唯一的 form 內，`@submit.prevent="submit"` 綁定有效；原本未指定 type 的 button 預設就是 submit。本輪明示 type，只改善可讀性，並非已證明的根因。
- submit 只有非 operator 或 busy 時立即返回；新單驗證 supplier_id 及 validateLines。數量 5 與有效商品通過純函式驗證。blocked 只停用品項／單據欄位，提交按鈕僅受 busy 或供應商清單為空影響；pending 仍可原鍵重試。
- 原生 required、min、max、step 在 submit 事件前執行。快照有選項及數字，仍不能直接證明 validity、Vue 狀態或點擊事件正常；需要瀏覽器取證。
- 手機斷點小於 640px 時，通用 `.table-wrap table` 強制最小寬度 720px，遠大於 Pixel 7 的 393 CSS px，商品與數量必須在 overflow-x:auto 區域操作。聚焦數量、返回區域外的提交按鈕涉及橫向及頁面捲動，這是具體的手機操作風險；是否造成此次點擊遺失仍是待驗證假說。表格內部溢位不等於整頁必然溢位。
- 建立頁沒有固定底列或浮動 submit。固定遮罩／側欄只在 menu 開啟時存在，App 的 changed 會關閉 menu；靜態程式無法證明失敗當下有遮擋。

## 本輪修改

1. 產品：僅在建立頁將手機品項表格改為直向欄位，解除該表格 720px 最小寬度；顯示既有商品／數量標籤及目前庫存文字，沿用原配色、間距與斷點。使用同一組 DOM 與 v-model，避免隱藏的重複 required 欄位。
2. E2E：共用 startOrder 在送出前列出原生無效欄位及 validationMessage，並檢查整頁寬度。保留真正按鈕 click 與 POST／冪等斷言，不以 evaluate 直接呼叫 submit 或強制點擊繞過產品。
3. 單元測試：補數量 5 的有效案例、商品未選、NaN、小數、負數及超上限案例。這只驗證資料規則，不能驗證觸控、CSS 版面或原生表單行為。

## 實際驗證

- frontend `npm test`：11 項中 10 通過、1 失敗；新增案例通過。既有 Vite／Playwright 埠號設定測試因共用 node_modules 的 `.vite-temp` 寫入 EPERM 失敗，非斷言失敗。
- frontend `npm run build`：通過，包含 vue-tsc 型別檢查與 Vite 建置；不包含 e2e TypeScript 執行／瀏覽器驗證。
- backend `go test ./...`：setup failed；Go 編譯快取讀取遭 operation not permitted，沒有執行到測試或資料庫連線，不能寫成資料庫測試失敗或略過。
- 上述兩項受權限影響的命令均嘗試提出沙箱外重跑申請；工具回傳 `approval request failed`，未成功啟動，沒有進一步拒絕原因。
- `node scripts/check-standard.mjs`、`node workspace-packages/engineering-standard/scripts/check.mjs`、`git diff --check`：通過。規範檢查僅代表引用一致。

## Claude 接續驗收

於 frontend 先重跑 `npm test`、`npm run build`，並執行使用者指定的 E2E：

```sh
DATABASE_URL=postgres://agentcraft@127.0.0.1:5440/flowerp_e2e?sslmode=disable APP_PORT=8128 ERP_E2E_BROWSER_CHANNEL=chrome node scripts/e2e.mjs
```

於 backend 重跑 `go test ./...`，確認隔離資料庫可用；保留完整結果。E2E 須確認原本四項手機失敗與桌面流程，另人工檢查手機多列新增／刪除、商品長名稱、數量空白／小數／越界、原內容重試，以及表單欄位和送出按鈕均可觸控。

若仍未送出，保留失敗時的 `invalid`、pointerdown／pointerup／click／submit 事件、按鈕 boundingClientRect 與 elementFromPoint、document.activeElement、scrollX／scrollY 及 console/pageerror；比對 DOM 值、原生 validity 與 pending/busy 狀態。先依新增斷言判斷原生驗證及整頁溢位，再定位實際事件遺失點，不把本輪版面調整當作根因證明。

Portal workspace-management 全域索引在本輪可寫範圍外，未同步；交由派工者沿用 ERP-S008 更新：手機版面候選修正已完成，根因與 E2E 待確認、前端 10/11、建置通過、Go setup 受阻、未提交／驗收／發布。不另建立重複任務編號。

建議提交訊息（驗收確認後）：`fix(ERP-S008): 調整手機建立預計入庫單品項排列`。

## Claude 沙箱外驗收（2026-12-09）

- 修正 E2E 診斷選擇器：頁面另有頂部搜尋 form，改為 `form.stack` 避免 strict mode 衝突。
- 乾淨資料庫 `flowerp_e2e` 執行 `node scripts/e2e.mjs`（本機 Chrome）：**桌面＋手機 14 項全數通過**（修正前手機 4 項無法送出）。確認手機 720px 橫向表格造成建立按鈕無法觸發送出，改為直向欄位後修復。
- 前端單元測試 11／11、建置、`go vet` 通過。
