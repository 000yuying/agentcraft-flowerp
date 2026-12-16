# ERP-S066：UI 元件與圖示規範及現況盤點

日期：2026-12-15。任務編號依本人指派登記，僅限文件。

## 範圍與版本

- 沿用既有分支 `feat/ERP-S066-ui-guidelines`，起始 HEAD `369c8fe608a6b1ecd00ea5594ecec6cee3265001`，起始工作目錄乾淨；未切分支。
- 本機 develop 為 `43f32eb0884dde17e794944cb8831ffb668392e9`；`git diff develop -- frontend` 為空，盤點前端即該 develop 實際程式。依本人限制未 fetch，無法宣稱與遠端最新版本一致。
- AGENTS.md 只在原文之後追加精簡版規範（引用共用工程規範 docs/design/ui-components.md、技術組合表、過渡規則、重點摘要）；新增 [UI 盤點](../design/ui-inventory.md)，更新本專案進度。未改程式、依賴、規範快照或鎖檔。
- 不安裝套件、不連外網、不 commit、不 push；未讀取遠端設計畫板，僅記錄本人指定參考原則。

## 驗證

在 frontend 執行 `npm test`（29 項通過、0 失敗）、`npm run typecheck`、`npm run build`（vue-tsc 與 vite build 成功）皆通過；`node scripts/check-standard.mjs`（引用 0.2.1 一致）與 `node workspace-packages/engineering-standard/scripts/check.mjs`（內容與格式通過）皆通過。未做瀏覽器驗收。

## 交接

技術組合已由本人指定，但套件版本、相容性、維護狀態、授權及大小仍待後續取得核准後查證；本次不導入套件。後續遷移批次均為建議，未另配正式任務編號，避免重複登記。
Portal workspace-management 位於本次可寫範圍之外，且本人限定只改本專案文件；未更新全域進度，請派工者依本紀錄同步 ERP-S066 的文件交付與實測結果，不將盤點視為 UI 改版或人工驗收完成。

## 追加修正

- 本人 2026-12-15 追加決定：規範本文只放共用規範，專案不重複。AGENTS.md 段落縮為一句引用加本專案技術選擇，移除重點摘要、技術組合表與過渡規則重述。
