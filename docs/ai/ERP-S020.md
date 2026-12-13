# ERP-S020：重拍 README 截圖與作品集預覽素材

日期：2026-12-13。分支：feat/ERP-S020-screenshots。

## 目標

ERP-S017 介面改版與 ERP-S018 商品照片合併後，README 兩張截圖仍是舊版配色與版面。本任務用 origin/develop 的程式在本機重拍，並另外產出 Portal 作品集用的三張截圖與一段預覽影片（Portal 檔案不在本 Repo，由派工者另行處理）。不改產品程式。

## 拍攝環境

- worktree 由 origin/develop（43f32eb）建立；依 README 建置前端、`key:generate`、`migrate`。
- 資料庫：本次自建的 PostgreSQL 18 容器（僅綁 127.0.0.1，資料庫名稱 `flowerp_demo`），拍完已刪除容器與 volume。
- 資料：`inventory:seed-demo --yes` 的虛構商品與 120 張入庫單；`inventory:seed-accounts` 建立 operator@test.com，密碼只用環境變數提供且為一次性值，未寫入任何檔案。
- 執行模式：本機模式（`APP_ENV=local`，未開示範模式，所以畫面沒有示範橫幅）；8120 已被其他程序使用，改用 `APP_PORT=8128`。
- Playwright（frontend devDependencies）以淺色主題、zh-TW 拍攝；只登入、切換頁面、查詢單號與在點收表單選值，沒有按「檢查入庫摘要」或「確認入庫」，未建立或修改資料。

## 本次完成

- `docs/images/dashboard.png`：儀表板，1440×900，淺色。
- `docs/images/receiving.png`：點收入庫，查詢 IN-20261213-0117 後的畫面，1440×900，淺色。
- 兩張 PNG 皆移除中繼資料，約 123KB 與 113KB。
- README「三、目前狀態與限制」：原「截圖拍攝於改版之前」改為註明本次重拍。

## 發現的問題（未在本任務修正）

Go 伺服器只提供 `/inventory/assets/{asset}`（限 .js、.css），沒有提供 `/inventory/products/*.webp`。實測 `curl http://127.0.0.1:8128/inventory/products/chocolate.webp` 回 404，商品目錄因此全部顯示 ProductArt 插圖；容器映像使用同一個 Go 伺服器，示範站應有相同情況（未實際連線示範站確認）。ERP-S018 的照片只在 Vite 開發伺服器下會出現。需另開任務在 `routes/web.go` 與 `handlers/inventory/ui.go` 補上照片路由。README 兩張截圖不含商品目錄，不受影響。

## 驗證

見 PR 測試段；實際指令與結果同步記在 [docs/progress.md](../progress.md)。

## 限制與尚未完成

- 只拍淺色主題；未拍深色與手機版。
- 商品照片路由問題未修正。
- Portal 全域紀錄不在本任務範圍，交由派工者同步。
