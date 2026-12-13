# ERP-S018：商品目錄改用真實商品照片

日期：2026-12-13。分支：feat/ERP-S018-product-photos。

## 目標

本人希望 FlowERP 商品目錄改用真實、有授權的商品照片，比照 PocketPOS（POS-S005）與 MiniMarket（MINI-S006）：Unsplash 免費照片（排除 Unsplash+）、置中裁正方形後以 cwebp 縮為 480×480 WebP（品質 74、移除中繼資料），每張照片的攝影者、照片頁面與授權記在 `docs/photo-credits.md`。

## 本次完成（第一階段：程式）

- `frontend/src/lib/productPhotos.ts`：依商品名稱關鍵字對應照片種類（約 30 種，涵蓋 42 項示範商品），同類商品共用一張；只有列在 `availablePhotos` 的照片才使用。
- `frontend/src/components/ProductImage.vue`：有照片顯示 `public/products/<種類>.webp`，否則或載入失敗時沿用 `ProductArt` 插圖；照片放在 Repo 內，不連外部網址。
- `InventoryView.vue` 商品目錄改用 ProductImage；`style.css` 新增照片裁切樣式。
- `tests/unit/product-photos.test.ts`：名稱對應與沒有照片時的備用行為。

## 商品照片（2026-12-13）

依本人指示由 Codex 逐項搜尋 24 種商品，採用 22 張免費 Unsplash 照片（逐張讀取照片頁面確認為 Unsplash License、非 Unsplash+）；Claude 以縮圖總表逐張檢查無品牌商標、與商品相符。原始 JPEG 保存於 Repo 外，共 51,145,979 位元組。商品目錄使用置中正方形 WebP，共 367,842 位元組。照片 ID、攝影者及授權見[商品照片授權紀錄](../photo-credits.md)。

糖包候選的包裝或杯身有難以辨識的標示，米果候選無法確認是米製餅乾，兩種商品沿用插圖。

## 驗證

- 啟用照片後執行 `npm test`，16 項全數通過。`npm run typecheck` 通過。
- 核對 22 個 WebP 與啟用清單、授權表、原圖逐一對應，尺寸皆為 480×480，無 EXIF、XMP 或 ICC 中繼資料。
- 兩項工程規範引用及內容檢查通過。

## 尚未完成

- 淺色與深色商品目錄的瀏覽器截圖及人工驗收待辦。
- ERP-S016、ERP-S017 的 worktree 有未提交修改且同樣修改 `style.css`，合併時注意衝突；本任務只在商品圖樣式後新增 7 行。
