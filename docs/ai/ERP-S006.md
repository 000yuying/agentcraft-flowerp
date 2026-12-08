# ERP-S006：面試作品 README

日期：2026-12-08。沿用工作分支：feat/ERP-S006-readme。交付方式：本機文件差異，待本人審查。

## 範圍與結果

- 任務編號由本人指定為 ERP-S006；本紀錄為本 Repo 的任務交接，不另建立全域任務副本。
- README 依指定順序重寫作品目的、功能、技術棧、六項附程式碼路徑的亮點、截圖預留、啟動、測試、限制與開發方式。
- 原 README 完整複製至 docs/development-log.md，逐位元組比對 HEAD 原文一致；其中相對連結沿用原文，以 Repo 根目錄為基準閱讀。最新啟動方式以根目錄 README 為準。
- 以 backend/.env.example、backend/localport/default.txt、Vite 設定確認後端 8120、前端開發 8122；核對 package scripts、CI、Action、點收介面及 OpenAPI 契約測試。
- 未修改程式、測試、設定，未新增套件或圖片；未建立 commit、推送、合併或部署。

## 驗證

- `node scripts/check-standard.mjs`：通過，引用 0.2.1 一致。
- `node workspace-packages/engineering-standard/scripts/check.mjs`：通過，內容與格式一致。
- `git diff --check`：通過。
- 原文保存、README 技術檔案路徑及私人絕對路徑檢查：通過；截圖為刻意預留，尚無實體圖片。
- 本次只改文件，未重跑產品測試或啟動服務；不新增產品驗收結論。

## 交接

變更檔案：README.md、docs/development-log.md、docs/progress.md、docs/ai/ERP-S006.md。

Portal workspace-management 全域進度位於沙箱可寫範圍外，本輪未更新；請派工者同步 ERP-S006 文件交付、檢查結果與待人工審查狀態。未將任務標為已人工驗收。

建議 commit：`docs(ERP-S006): 將 README 改為面試作品說明並保存開發紀錄`。
