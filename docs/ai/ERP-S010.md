# ERP-S010：README 改為新手友善版使用說明

日期：2026-12-11。任務編號由本人派工指定；分支 docs/ERP-S010-readme，已合併尚未進 develop 的 ERP-S007（Docker）、ERP-S008（手機建單）、ERP-S009（示範帳號 seed）。開工時工作目錄乾淨。

## 變更

- README 依共用「使用說明（新手友善版）」寫法改寫：開頭功能條列、重要原則、為什麼做這個、畫面（沿用兩張截圖）、第一次啟動（每步附成功訊息）、常見情境（含會被擋下的情況）、限制、技術組成與設計重點、驗證與測試、開發紀錄連結。
- 涵蓋 ERP-S007 容器設定（連結 docs/deployment/docker.md）、ERP-S008 手機建單（品項改上下排列）、ERP-S009 示範帳號（帳號格式 operator@test.com／viewer@test.com，密碼由 FLOWERP_DEMO_PASSWORD 提供，列出拒絕條件）。
- ERP-S006 版 README 保留於 docs/development-log.md 末段（標題下移兩層，內文逐字未改）。
- 未修改程式、設定、測試或套件。

## 以目前程式查證的項目

- 埠號：`backend/localport/default.txt` 與 `backend/.env.example` 皆為 8120；非 production 綁定 127.0.0.1；Vite 開發埠為 APP_PORT＋2，base `/inventory/`。
- 框架訊息（go.laravel.com v0.2.0 原始碼）：`Application key set.`、`%d migrations ran.`／`No pending migrations found.`、``Server running at `http://…`. Press Ctrl+C to stop.``。
- 專案指令訊息（backend/commands）：create-user「帳號已建立；請在入庫畫面登入。」、seed-demo「示範商品已備妥；既有商品庫存未重設。」、seed-accounts 成功與拒絕條件。
- 框架 APP_ENV 未設定時預設 production：無 backend/.env 實測首頁回 400，故 README 強調必須複製設定檔。
- 路由：`/`、`/inventory`、非 production 的 `/docs`、未知網址 404；登入 5 次／分鐘限流（預設依來源 IP）；Token 一小時；後端 operator 角色檢查；品項損壞不入庫、外箱破損入庫；單據最多 50 列。

## 驗證（2026-12-11 實際執行）

- `npm ci --prefix frontend`：成功（node_modules 受 Git 忽略）。
- `npm test --prefix frontend`：11 通過、0 失敗。
- `npm run build --prefix frontend`（含 vue-tsc）：通過，輸出 `✓ built in …`。
- `go vet ./...`：通過。
- `go test ./tests/feature -run 'OpenAPI|Contract'`、`go test ./localport ./commands`：通過。
- `go test ./...`，DATABASE_URL 指向本機 5440 的專用驗收庫 flowerp_e2e：全部通過。
- 暫時埠 8192 實際啟動（建置執行檔於暫存目錄，APP_ENV=local、隨機 APP_KEY 由程序環境提供，未寫入檔案）：輸出 ``Server running at `http://127.0.0.1:8192`. Press Ctrl+C to stop.``；`/`、`/inventory`、`/docs`、`/docs/openapi.json`、`/up` 皆 200，未知網址 404；測完以 timeout 結束並刪除暫存執行檔。未動 8120。
- `node scripts/check-standard.mjs`、`node workspace-packages/engineering-standard/scripts/check.mjs`：通過。
- `git diff --check`：通過。
- README 未被雜湊鎖定（engineering-standard.lock.json 只鎖 docs/engineering.md 與 PR 範本）；無測試讀取 README。
- 未執行：`npm run typecheck` 單獨執行（已含於 build）、E2E、Docker 建置、遠端 CI。

## 待本人決定

- docs/deployment/docker.md 開頭仍寫「尚未實際建置映像或部署」，與文末 2026-12-08 實際驗證紀錄不一致；本輪不在 README 範圍內，未修改。
- docs/progress.md 沒有 ERP-S007 段落（任務紀錄見 docs/ai/ERP-S007.md）；本輪未補寫。

## 交接

未 commit、未推送。建議 commit 訊息：`docs(ERP-S010): README 改為新手友善版使用說明`。
Portal 全域進度在本次可寫範圍外，未更新，交由派工者同步。
