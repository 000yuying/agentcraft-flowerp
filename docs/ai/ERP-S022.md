# ERP-S022：前端改版（工安黃 × 碳黑、點收單一表格）

日期：2026-12-13。分支：`feat/ERP-S022-frontend-redesign`。基準：`origin/develop`。

## 目標

依本人已核准的高保真畫板改版 FlowERP 前端：品牌改為「工安黃 × 碳黑」與新 Logo，點收頁改成表頭與各列共用同一組欄寬的單一表格，加上「全部／有差異／相符」篩選與右側摘要面板。其他頁面套用新 token 與 Logo，版面不大改。

## 依據

- 規格：[docs/design/ERP-S022-frontend-redesign.md](../design/ERP-S022-frontend-redesign.md)
- 設計參考：[docs/design/hifi/](../design/hifi/)（畫板原始檔，唯讀參考）

## 範圍

前端 token、外框、Logo、點收頁、相關測試與文件。不改後端 API、資料庫與 OpenAPI；不部署、不合併。

## 進度

- [x] 規格與設計參考檔（第一個 Commit）
- [x] 前端實作與測試（第二個 Commit）

## 驗證

實際執行的指令與結果記在第二個 Commit 與 PR 測試段；未執行的項目照實列出。

## 限制

- E2E 需要本機 PostgreSQL 驗收資料庫（`DATABASE_URL` 結尾 `_e2e`），未具備時不執行。
- 畫板上的點收備註、原因自由文字、拍照、開始時間在後端沒有欄位，本次不做（規格第 13 節）。
- Portal 全域進度由派工者同步。

## 交接（2026-12-13）

完成內容：

- 深淺色 token（工安黃 × 碳黑）、`BrandLogo.vue` 新 Logo、80px 碳黑導覽、登入標題「FlowERP 倉儲進銷存」。
- 點收頁單一表格（表頭與各列共用 `--receive-columns`）、−／數字／＋ 步進器、差異列淡黃底與左側 4px 標記、快照式「全部／有差異／相符」篩選、常駐摘要面板。
- 防呆 G1～G5：差異必選原因（原因對應到既有 `condition`，不另送欄位）、超收 10% 以上提示、原生 `<dialog>` 摘要確認、送出中停用、已入庫唯讀。
- API 只送既有 `line_id／received_quantity／location_id／condition`，原內容冪等重試與檢視者權限不變。

驗證：

- `npm run typecheck`、`npm test`（22 項通過）、`npm run build` 通過。
- `node scripts/check-standard.mjs`、`node workspace-packages/engineering-standard/scripts/check.mjs` 通過；`git diff --check` 無錯誤。
- 以建置後的 `dist` 搭配模擬 API（Playwright，未連真實後端）在 390／768／1280／1440px、淺深色截圖：無水平捲軸；1280／1440px 表頭與六列五欄左緣 x 座標完全一致、欄寬 88／168／88／168px、表頭 44px、列高 72px；差異未選原因時確認按鈕停用並顯示說明；選原因後開啟確認對話框，焦點在「返回修改」，Esc 關閉後焦點回到確認按鈕。

未完成與限制：

- E2E 原始碼已更新但未執行（需要本機 PostgreSQL 驗收資料庫）。
- 真實後端下的人工驗收、README 截圖更新待辦。
- 「供應商短少／多送」原因只用於前端防呆，後端沒有欄位不會保存；規格 8.4 的後端防呆列為後續。
- Portal 全域進度由派工者同步。
