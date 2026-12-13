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
- [ ] 前端實作與測試（第二個 Commit）

## 驗證

實際執行的指令與結果記在第二個 Commit 與 PR 測試段；未執行的項目照實列出。

## 限制

- E2E 需要本機 PostgreSQL 驗收資料庫（`DATABASE_URL` 結尾 `_e2e`），未具備時不執行。
- 畫板上的點收備註、原因自由文字、拍照、開始時間在後端沒有欄位，本次不做（規格第 12 節）。
- Portal 全域進度由派工者同步。
