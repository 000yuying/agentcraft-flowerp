# ERP-S021：Go 伺服器提供商品照片

日期：2026-12-13。分支：feat/ERP-S021-product-photo-route。

## 目標

ERP-S018 加入的 22 張商品照片只在 Vite 開發伺服器看得到。建置後由 Go 伺服器提供畫面時（本機建置模式與公開示範站），`/inventory/products/*.webp` 一律回 404，商品目錄因此全部退回插圖。本任務讓 Go 伺服器提供這些照片，範圍限縮在照片本身。

## 原因

- 前端 `ProductImage.vue` 以 `${BASE_URL}products/<種類>.webp` 載入照片；Vite 的 `base` 是 `/inventory/`，`public/products/` 在建置時原樣複製到 `frontend/dist/products/`。
- Go 伺服器（`backend/routes/web.go`）只註冊 `/inventory`（index.html）與 `/inventory/assets/{asset}`（只收 `.js`、`.css`），沒有任何路由對應 `dist/products/`，所以請求落到 404 頁。
- Dockerfile 已把整個 `frontend/dist` 複製進映像（`COPY --from=frontend /src/frontend/dist /app/frontend/dist`），照片檔本來就在映像內，缺的只是路由。

## 本次完成

- `backend/handlers/inventory/ui.go` 新增 `ProductPhoto`：
  - 檔名必須符合 `^[a-z0-9][a-z0-9-]*\.webp$`（小寫英數與連字號），不含斜線與點點，無法跳出 `dist/products/`；不符合一律 404。
  - 只讀單一檔案（沿用框架 `web.File`，不是目錄伺服器），不提供目錄列表；檔案不存在回 404。
  - 明確回 `Content-Type: image/webp`、`X-Content-Type-Options: nosniff`；照片檔名沒有雜湊值，設 `Cache-Control: public, max-age=86400`，過期後以 `Last-Modified` 重新驗證，替換照片最晚一天生效。既有 `/inventory/assets/*` 沒有另設快取標頭，本任務不改動。
- `backend/routes/web.go` 註冊 `GET /inventory/products/{photo}`。
- `backend/tests/feature/product_photos_test.go`：
  - 照片回 200、`image/webp`、快取與 nosniff 標頭，內容與 `dist/products/chocolate.webp` 逐位元組相同。
  - `/inventory/products/`、`/inventory/products`、不存在的照片、`.png`、大寫檔名、`.webp`、`..%2F` 與 `%2E%2E%2F` 編碼的路徑跳脫、`../index.html`、`%00` 截斷、子目錄共 12 種請求都回 404，且回應不含照片內容、目錄列表、`index.html` 或 `go.mod`。
  - 與既有 `/` 測試相同，需先執行前端 `npm run build`（CI 已在 Go 測試前建置）。

README「商品目錄使用 22 張有授權的 Unsplash 商品照片」與實際相符（22 個 WebP、`availablePhotos` 22 項），未修改。

## 驗證

實際指令與結果記在 [docs/progress.md](../progress.md) 與 PR 測試段。

## 限制與尚未完成

- 公開示範站需本人合併並手動部署後才會顯示照片；本任務未部署。
- `TestReceiptConcurrentConnections` 需另設 `ERP_CONCURRENCY_DATABASE_URL`，本次跳過；E2E 未執行。
- Portal 全域紀錄不在本任務範圍，交由派工者同步。
