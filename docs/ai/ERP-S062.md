# ERP-S062 錯誤頁前端交接

供派工者、審查者與人工驗收使用。狀態：依獨立驗收意見修正完成，待複審與人工驗收。只含前端；未新增依賴、未改後端。日期：2026-12-23。

## 做了什麼

- 四種錯誤頁（404／500／403／維護）；未知雜湊網址顯示 404，首次工作區讀取 403 顯示 403、5xx 顯示 500。
- 僅開發模式有展示頁 `/inventory/#/error-preview`；正式建置產物不含此入口。
- 驗收意見 1：`refresh()` 開頭清除 `workspace.error`（寫法同 PR #32）。
- 意見 2：重試期間保留錯誤分類，按鈕顯示「重試中…」且不可重複送出，焦點留在按鈕；成功後焦點移到主內容。重試按鈕改用 `aria-disabled`，因為 `disabled` 會讓焦點遺失。
- 意見 3：維護頁加上「重試」與「回到首頁」。正式流程仍不會進入維護頁，503 維持顯示 500 頁。
- 意見 4：瀏覽器測試的「模式」定位改為不要求完全相符。
- 意見 5：電腦版操作緊接說明、頁首品牌字為近白色、維護圖示藍色、手機頁首只有標誌與頁名、代碼標籤樣式、電腦版 404 有單號輸入框（沿用點收入庫頁查詢，導向 `#/receiving/<單號>`）。
- 意見 6、7：讀取 403 用「目前帳號沒有查看這些資料的權限」；移除開發備註式說明。

## 檔案

`frontend/src/components/ErrorPage.vue`、`frontend/src/views/ErrorPreviewView.vue`、`frontend/src/App.vue`、`frontend/src/main.ts`、`frontend/src/workspace.ts`、`frontend/tests/unit/error-pages.test.ts`、`frontend/tests/unit/index.js`、`frontend/e2e/error-pages.spec.ts`、`frontend/playwright.errors.config.ts`、`frontend/playwright.config.ts`（排除需開發模式的錯誤頁測試）、`docs/images/ERP-S062/`（16 張）。

## 實際驗證

| 指令／方式 | 結果 |
| --- | --- |
| `npm test --prefix frontend` | 37 項通過 |
| `npm run typecheck`、`npm run build` | 通過 |
| `node scripts/check-standard.mjs`、規範快照 `check.mjs`、`git diff --check` | 通過 |
| `APP_PORT=5490 npx playwright test --config playwright.errors.config.ts` | 18 案通過（API 為模擬） |
| `APP_PORT=5492 npm run e2e -- --workers=1`（自建 PostgreSQL 18.3 容器） | 24 案：14 通過、10 失敗 |
| 同上，只跑 `receipt ux-batch1`，程式為未含本次修改的 HEAD（b75255f） | 18 案：8 通過、10 失敗，失敗案例與原因相同 |
| 四態 × 兩寬度 × 淺深色文字對比（標題、內文、按鈕、頁首） | 最低 5.41:1 |
| `gitleaks dir` 掃描本次變更與新增檔 | 未發現 |

既有 10 項失敗（桌面與手機各 5）：8 項找不到名稱為「＋ 新增入庫單」的連結（現行畫面的加號是圖示），2 項 `ux-batch1` 在清除日期篩選後找不到 `tbody tr a`（原因未查）。本工單未修改這些測試。

完整既有測試之後只調整了錯誤頁手機版底色；之後重跑單元、型別、建置與本工單瀏覽器測試並重拍截圖，未重跑需資料庫的既有測試。

## 設計稿比對與限制

已將電腦版與手機版截圖和 ERPStatesA、MobileA、MobileC 的淺深色並排比對。仍有差異：

- 圖示沿用 Lucide，不用設計稿的文字符號。
- 設計稿的職位、錯誤代碼與時間、恢復時間與倒數、維護預告、掃碼沒有資料來源，未顯示；手機 404 主按鈕為「輸入單號查詢」。
- 沒有 API 的操作（回報問題、申請權限、維護進度、離線作業）保留停用並標「尚未提供」。
- 電腦版頁首只顯示頁名，沒有麵包屑。
- 正式後端對非雜湊網址（如 `/foo`）仍回無樣式 404，屬後端範圍。
- 未驗：實機手機、螢幕報讀器、焦點框對比、與 PR #32 合併後的執行。

## 與 PR #32 的衝突

未合併。`workspace.ts` 的 `refresh()` 首行寫法一致，但 catch 與狀態欄位仍需人工合併（保留錯誤分類）；`tests/unit/index.js`、`docs/progress.md` 檔尾兩邊保留。`App.vue` 合併後首次讀取 5xx 由整頁錯誤取代「尚未取得資料」卡片，需重跑兩邊瀏覽器測試。

## 待本人決定

1. 503 是否代表維護：建議由後端定義明確的維護訊號後再接線。
2. 停用按鈕是否保留：保留並標示，或移除到有 API 後再加。
