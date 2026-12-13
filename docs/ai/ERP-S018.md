# ERP-S018：商品目錄改用真實商品照片

日期：2026-12-13。分支：feat/ERP-S018-product-photos。

## 目標

本人希望 FlowERP 商品目錄改用真實、有授權的商品照片，比照 PocketPOS（POS-S005）與 MiniMarket（MINI-S006）：Unsplash 免費照片（排除 Unsplash+）、置中裁正方形後以 cwebp 縮為 480×480 WebP（品質 74、移除中繼資料），每張照片的攝影者、照片頁面與授權記在 `docs/photo-credits.md`。

## 本次完成（第一階段：程式）

- `frontend/src/lib/productPhotos.ts`：依商品名稱關鍵字對應照片種類（約 30 種，涵蓋 42 項示範商品），同類商品共用一張；只有列在 `availablePhotos` 的照片才使用。
- `frontend/src/components/ProductImage.vue`：有照片顯示 `public/products/<種類>.webp`，否則或載入失敗時沿用 `ProductArt` 插圖；照片放在 Repo 內，不連外部網址。
- `InventoryView.vue` 商品目錄改用 ProductImage；`style.css` 新增照片裁切樣式。
- `tests/unit/product-photos.test.ts`：名稱對應與沒有照片時的備用行為。

## 驗證

- `npm test`：16 項通過。
- `npm run typecheck`：通過。

## 尚未完成

- 照片尚未下載：向 Unsplash 搜尋時被自動模式權限擋下，需本人允許或自行提供照片。目前 `availablePhotos` 為空，畫面與原本相同（全部為插圖）。
- 照片到位後：轉檔放入 `frontend/public/products/`、把種類加入 `availablePhotos`、新增 `docs/photo-credits.md`，並截圖確認淺深色畫面。
- ERP-S016、ERP-S017 的 worktree 有未提交修改且同樣修改 `style.css`，合併時注意衝突；本任務只在商品圖樣式後新增 7 行。
