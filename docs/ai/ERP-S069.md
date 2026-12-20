```yaml
task: ERP-S069
title: Lucide 圖示與自帶字型第三輪收尾（初驗未通過項目修正）
branch: feat/ERP-S069-lucide-fonts
base_sha: 5540ded
pr: 無（未 commit、未 push）
status: 待人工複驗
related: ERP-S065
tests:
  - cd frontend && npm ci && npm test && npm run typecheck && npm run build
  - node scripts/check-standard.mjs
unfinished:
  - 中文字型（思源黑體）等本人核准套件
  - 實際後端與資料庫未啟動，真實頁面以攔截 API 的假資料截圖
blockers: 無
decisions_needed: 應用程式外殼側欄原有圖示，已依設計稿改為純文字，請確認
```

# ERP-S069 圖示與字型收尾

承接 [ERP-S065](ERP-S065.md) 第三輪未提交內容（Lucide 1.92.0 具名匯入、本地 Inter／JetBrains Mono），修正人工初驗四項未通過。

## 修正

| 初驗項目 | 做法 |
| --- | --- |
| 側欄多出圖示、文字錯位 | 設計稿側欄為純文字。移除展示側欄與應用程式外殼側欄的圖示；項目改 `justify-content:flex-start`，文字靠左，待辦數字以 `margin-left:auto` 靠右（等寬字、品牌黃）。 |
| 膠囊與提示列圖示過大 | 全站 Lucide 預設改 16px（`svg.lucide`）；膠囊 14px、提示列 16px、晶片 14px、按鈕 16px、圖示按鈕 20px、狀態頁 24px。 |
| 狀態頁缺圓形底 | 圖示放入 46px 圓形底，依設計稿色調：空資料／查無／404 為灰，載入／離線為資訊藍，403 為警示黃，500 為危險紅，淺深色皆用 `--ac-*` token。 |
| spinner 不轉 | 狀態頁載入與按鈕載入加 `ac-spin` 動畫（1s linear）；`prefers-reduced-motion: reduce` 時停用，仍保留圖示與文字。 |

## 圖示對照

| 位置 | Lucide | 尺寸 |
| --- | --- | --- |
| 側欄項目（展示與外殼） | 無，改純文字 | 無 |
| 狀態標籤 | Check／TriangleAlert／X／Info／Minus | 14px |
| 提示列 | 同上 | 16px |
| 晶片已選取 | Check | 14px |
| 按鈕載入中 | LoaderCircle（旋轉） | 16px |
| 新增、箭頭等行內圖示 | Plus、ArrowRight、ArrowUpRight | 16px |
| 主題切換、選單 | Moon／Sun、Menu | 20px |
| 狀態頁 | PackageOpen、Search、LoaderCircle、WifiOff、FileQuestionMark、ShieldAlert、ServerCrash | 24px（46px 圓底） |

品牌 Logo 與資料圖表保留為 SVG；原始碼掃描無文字符號圖示與 Emoji。

## 驗證（實際執行）

- `npm ci`：0 個弱點。`npm test`：31 項全過。`npm run typecheck`、`npm run build`：通過（含兩個 WOFF2 資產）。`node scripts/check-standard.mjs`：工程規範引用 0.2.1 一致。`git diff --check`：無輸出。
- Playwright（Chromium）：ui-kit 與登入、儀表板、點收入庫（API 以攔截假資料回應，非真實後端）在 1440×1000、390×900 各淺深色截圖並檢視。`document.fonts` 中 Inter、JetBrains Mono 皆 loaded，網路無 4xx／5xx。
- 計算樣式：膠囊圖示 14px、提示列 16px、狀態頁 24px。spinner 兩次取樣 transform 不同（旋轉）；`reducedMotion: reduce` 時為 none。
- 對話框 Esc 關閉，焦點回到開啟按鈕；Tab 焦點框可見。
- 截圖檢視結論：通過。逐像素與設計稿比對未做。

## 未完成

中文字型待核准；真實後端、資料庫端對端未跑；Portal 全域索引由派工者同步。
