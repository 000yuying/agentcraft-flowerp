# ERP-S065 基礎元件與配色交接

日期：2026-12-15。分支：`feat/ERP-S065-ui-foundation`；起點：`4a8355b`。狀態：已實作，待 Code Review 與畫面驗收。未切換分支、commit、push、merge 或發布。

## 實作範圍與檔案

依 `docs/design/foundation.md` 數值以 Vue 3／TypeScript 重寫。規格本來就是未追蹤檔案，本輪保留原文，未修改；沒有複製設計稿 HTML、行內樣式、範本語法或標記。規格數值已足夠，未額外讀取下載資料夾的原始設計稿；`docs/drafts/` 不存在。

| 檔案 | 改動 |
| --- | --- |
| `frontend/src/tokens.css` | 補齊雙主題色、字級、字重、行高、圓角與對話框／側欄尺寸；沿用既有系統主題與 data-theme |
| `frontend/src/components/ui/UiButton.vue` | 主要／次要，44／52px，disabled／loading，載入期間禁止再次按下，保留原生按鈕鍵盤語意 |
| `frontend/src/components/ui/UiChip.vue` | 44px、選取／未選取／disabled，aria-pressed 與雙向選取事件 |
| `frontend/src/components/ui/UiBadge.vue` | ok／warn／bad／info／mute，圖示加文字 |
| `frontend/src/components/ui/UiInput.vue` | label、雙向值、提示、錯誤關聯、aria-invalid、disabled、44px |
| `frontend/src/components/ui/UiTable.vue` | 原生 caption／欄標題、54px 列、選取列、數字右對齊與等寬字；空資料／載入／錯誤；可聚焦橫向捲動區 |
| `frontend/src/components/ui/UiMetric.vue` | 指標數字 800 等寬、載入／錯誤狀態 |
| `frontend/src/components/ui/UiSidebar.vue` | 220px 碳黑側欄、選取／停用項目、待辦數字、底部人員卡 |
| `frontend/src/components/ui/UiPageHeader.vue` | 麵包屑、標題與操作插槽 |
| `frontend/src/components/ui/UiDialog.vue` | 原生 dialog／showModal、一般／小型、Escape、原生焦點限制、關閉後返回觸發元素 |
| `frontend/src/components/ui/UiMobileBar.vue` | 深色頂列、固定底部操作插槽、安全區內距 |
| `frontend/src/components/ui/UiNotice.vue` | 四種提示色、圖示、alert／status 語意、操作插槽 |
| `frontend/src/components/ui/UiState.vue` | 空狀態／查無結果／載入／離線／404／403／500、下一步操作插槽 |
| `frontend/src/components/ui/ui.css` | 共用樣式，各元件自行匯入；元件色彩只引用 ac tokens |
| `frontend/src/views/UiKitView.vue` | 淺深色並排展示、按鈕與晶片的固定 hover／focus 樣本、輸入錯誤、表格與指標異常狀態、兩尺寸可開啟對話框 |
| `frontend/src/main.ts`、`frontend/vite.config.ts` | 開發入口與開發模式路徑轉址，正式建置移除動態展示頁匯入 |
| `frontend/tests/unit/foundation.test.ts`、`frontend/tests/unit/index.js` | 新增六項 Node 原生單元測試，使用既有 Vue 編譯器與 SSR 真正渲染元件；沒有加套件 |
| `docs/progress.md`、本文件 | 任務登記與交接 |

既有業務頁面沒有替換或重排；後端、API 與業務邏輯未修改。全站既有元件會繼承修正過的共用 tokens，需人工回歸查看分隔線與側欄文字。

## Tokens 新增／修改清單（值取自規格所統計的設計稿）

| Token | 淺色／深色或固定值 | 設計稿對應 |
| --- | --- | --- |
| 新增 `--ac-bg-secondary` | `#F4F5F6`／`#0F1215` | bg2 |
| 新增 `--ac-selected` | `#FFFBEB`／`#22201A` | sel |
| 新增 `--ac-info-bg` | `#E4EEF8`／`#16283B` | infoBg |
| 新增 `--ac-danger-bg` | `#FBE7E7`／`#3A1E1E` | badBg |
| 新增 `--ac-track` | `#E3E6E9`／`#252B33` | track |
| 新增 `--ac-scrim` | `rgba(17,20,24,.45)`／`rgba(0,0,0,.62)` | scrim |
| 修改 `--ac-border` | 淺色維持 `#E3E6E9`；深色改 `rgba(255,255,255,.07)`（原 `#2A3038`） | line |
| 修改 `--ac-border-strong` | `#C4CAD1`／`rgba(255,255,255,.16)`（原 `#8A939D`／`#6B737D`） | lineStrong；未新增同義 token |
| 修改 `--ac-warning` | `#7A5600`／`#FFD34D`（原 `#8A5A00`／`#E8AC4A`） | warnFg |
| 修改 `--ac-brand-text` | 固定 `#15181C`（原 `#16191D`） | 碳黑 |
| 修改 `--ac-nav-text` | 固定 `#A9B1BA`（原 `#9AA3AD`） | 側欄文字 |
| 修改 `--ac-nav-active-text` | 固定 `#E8EBEE`（原 `#FFFFFF`） | 側欄選取文字 |
| 新增 `--ac-dialog-shadow` | `0 24px 60px rgba(0,0,0,.35)` | 對話框 |
| 新增 `--ac-sidebar-wide` | `220px` | 側欄；既有 `--ac-sidebar:80px` 保留 |
| 新增 `--ac-radius-pill`、`--ac-radius-5`、`--ac-radius-6`、`--ac-radius-36` | `22px`、`5px`、`6px`、`36px` | 膠囊與圓角 |
| 新增 `--ac-fs-13/15/18/22/26/28` | 各對應 px | 字級；其餘字級沿用既有 tokens |
| 新增 `--ac-line-height`、`--ac-line-height-relaxed` | `1.6`、`1.7` | 行高 |
| 新增 `--ac-weight-semibold/bold/heavy` | `600`、`700`、`800` | 字重 |

其他色值沿用：卡片 `--ac-bg`、頁面 `--ac-surface`、文字／次文字、品牌黃、成功／資訊／錯誤前景、欄位底、表頭底、晶片底、成功底 `--ac-ok-bg`、警告底／字 `--ac-diff-bg/text`。後兩組直接使用既有同義 tokens。新增展示容器只在區域上設定同一個 data-theme，並重用相同色值；未新增另一套主題狀態。

## 刻意差異、適用狀態與待決定事項

- **焦點色待本人決定**：淺色沿用 `--ac-focus:#1F6AB0`，刻意偏離設計稿 `#6CB6FF`，確保白底至少 3:1；深色仍為 `#6CB6FF`。深色側欄焦點沿用 `--ac-nav-focus`。
- **名稱保留**：`--ac-bg` 目前實際代表 card（白／深灰）；`--ac-surface` 代表頁面 bg（淺灰／深黑）。未互換，避免既有全站底色顛倒。若日後統一命名，建議另案評估 card／page 語意遷移，本任務不改名。
- disabled 不以整體透明度降低文字對比，改用 chip 底與 muted 字；hover 加 link 色內框，選取底沿用 sel。這些互動細節是為補齊規格狀態所做的實作選擇，待本人畫面確認。
- 表格採規格容許範圍中的 54px；指標卡用 12px 圓角。字型沿用本機清單，未載入字型或圖片。
- 網站原有 Vite base 為 `/inventory/`，開發模式 `/ui-kit` 以 302 導向 `/inventory/#/ui-kit`。僅開發可開，未額外開放示範正式站；符合規格允許的開發模式選項。
- 展示中的手機底列採 sticky，避免固定定位遮住其他展示元件；元件實際使用時是 fixed。對話框以按鈕開啟，兩種尺寸各一，保留真正的 modal 行為。
- 非互動元件（標籤、指標、提示文字、狀態頁、表格內容）沒有無意義的 hover／focus／disabled；操作按鈕與連結沿用鍵盤語意。載入／錯誤用在輸入、資料表／指標、提示與狀態頁；按鈕 loading 會停用，表格讀取中不顯示過期資料列。展示的導覽、頁首、手機列與 modal 操作可實際 hover／Tab；固定狀態樣本目前集中在按鈕、晶片、輸入框。
- 元件表各項均已建立，**沒有尚未建立的元件**。尚未完成：瀏覽器尺寸／焦點行為與畫面驗收、既有頁面共用 token 的視覺回歸。對話框焦點依賴瀏覽器原生 dialog；未以 SSR 結果宣稱鍵盤驗收通過。

## 實際測試輸出與限制

環境 Node `v25.8.2`，未新增套件或修改 lockfile。最終執行 `cd frontend && npm test && npm run typecheck && npm run build`，結束碼 0。

```text
> node --test tests/unit/
ℹ tests 28
ℹ suites 0
ℹ pass 28
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 801.7055

> vue-tsc --noEmit
（沒有錯誤輸出）

> vue-tsc --noEmit && vite build
vite v8.4.1 building client environment for production...
✓ 44 modules transformed.
dist/index.html                   0.39 kB │ gzip:  0.31 kB
dist/assets/index-LKE1BbIX.css   31.77 kB │ gzip:  6.84 kB
dist/assets/index-B3JIxgEA.js   134.02 kB │ gzip: 48.33 kB
✓ built in 177ms
```

新增六項測試涵蓋按鈕鎖定與晶片語意、label／錯誤關聯與安全跳脫、表格欄標題與側欄停用、五型標籤與七種狀態渲染、文字配色對比、元件樣式無色碼及 DEV 入口限制。淺深色文字／卡片、次文字、欄位、停用、表頭、選取列、品牌、五型狀態與側欄配對達 4.5:1；卡片焦點至少 3:1。這是指定色值的計算，沒有替代瀏覽器 computed style／完整 WCAG 稽核。

新增測試第一輪曾為 24 過／4 失敗：測試載入器只替換雙引號 Vue import，未處理編譯器產生的單引號 import。修正測試載入器後 28 全過，沒有略過失敗案例。

```text
node scripts/check-standard.mjs
工程規範引用 0.2.1：一致。
node workspace-packages/engineering-standard/scripts/check.mjs
工程規範 0.2.1：內容與格式檢查通過。
正式產物檢查：正式產物：無 UiKit chunk 或展示頁標題
```

另以 Node 讀取 dist/assets，確認不存在 UiKit chunk／展示標題。正式路徑未做 HTTP／瀏覽器實測；僅確認建置移除展示程式。

瀏覽器嘗試：Vite 沙箱內啟動回 `listen EPERM`；沙箱外預設 8122 已占用，改 15165 成功啟動。Chromium 沙箱內啟動失敗，關鍵訊息 `bootstrap_check_in ... Permission denied (1100)`，程序 `SIGTRAP`；沙箱外執行申請回 `Rejected("approval request failed")`。因此未執行完成 390／1440px、44px 量測、晶片鍵盤切換與 dialog 焦點測試，沒有截圖。

**尚未畫面驗收。** 人工驗收請用 `cd frontend && npm run dev`，開啟該埠 `/ui-kit`；預設埠占用時可用 `npm run dev -- --port 15165`。

## 全域交接

Portal workspace-management 位於本工作樹可寫範圍外；本輪唯讀查詢其 state／portfolio，未找到 ERP-S065，未另行配置重複編號或覆寫任務來源。請派工者將既有派工 ERP-S065 的索引連到本文件，摘要為「基礎元件與 tokens 已實作，28 項測試、typecheck、build 與規範檢查通過；尚未畫面驗收，待 Code Review」。全域索引尚未同步，不宣稱完成。

## 初驗修正（2026-12-15）

保留工作樹既有未提交內容，在原分支修改；唯讀參考 FlowERPInventory、ERPPurchase、ERPAudit、ERPStatesA／B，僅取尺寸與視覺層級，未搬入 HTML 或行內樣式。

| 初驗項目 | 本輪做法／未做原因 |
| --- | --- |
| 表格外框與列線 | 捲動容器補 1px `--ac-border` 與 12px 圓角，保留 54px 列與列間分隔線。 |
| 狀態頁間距 | 標題上下 8px；說明至下一步操作明確設 20px，說明行高 1.7，避免被全域 p margin reset 歸零。 |
| 左下人員卡 | 補 12px 內距、10px 圓角、34px 文字頭像、姓名／職位與倉別／工號兩層；新增固定 `--ac-nav-person-bg`，沿用 person 字串並增加選填欄位。展示資料皆為虛構。 |
| 輸入 hover／focus | 固定樣本的共用選擇器限於按鈕／晶片；輸入框樣本與真實互動均只對 input 設框色／焦點輪廓，不再為 label／提示外層加底色或框。真實滑鼠／鍵盤外觀尚未完成瀏覽器確認，原因見下。 |
| 主要按鈕 hover | 移除藍色內框，改亮度 .94；保留獨立 focus-visible 輪廓。 |
| 選取且停用晶片 | 增加明確選擇器，改 chip 灰底／muted 字／灰框，避免選取樣式的優先權蓋掉 disabled。 |
| 提示列操作 | 內容與操作分容器，flex 同列靠右；窄螢幕允許換行以免擠壓。 |
| 對話框 | 標題後 16px、說明後 24px、label 與 input 8px，原生 dialog 與焦點事件保留。 |
| 載入骨架 | 表格以三列、每欄一塊骨架呈現；指標以數字區同高 45px 骨架呈現。保留 aria-busy 與 status 載入文字，骨架對輔助工具隱藏，不顯示舊值。採靜態骨架，不增加動畫。 |
| 淺深色／390px | 全部配色經 ac tokens；展示頁窄螢幕縮小內距，表格 min-width 280px 並保留可聚焦的局部捲動區。未完成實際畫面量測。 |

新增 SSR 回歸測試，確認完整人員資訊、三列載入骨架、status 語意，以及載入時不顯示舊資料。實際執行 `cd frontend && npm test && npm run typecheck && npm run build`，結束碼 0：

```text
ℹ tests 29
ℹ suites 0
ℹ pass 29
ℹ fail 0
ℹ cancelled 0
ℹ skipped 0
ℹ todo 0
ℹ duration_ms 975.903083

> vue-tsc --noEmit
（無錯誤輸出）

> vue-tsc --noEmit && vite build
vite v8.4.1 building client environment for production...
✓ 44 modules transformed.
dist/index.html                   0.39 kB │ gzip:  0.31 kB
dist/assets/index-B0Jtj_up.css   31.80 kB │ gzip:  6.85 kB
dist/assets/index-CaLs2QDJ.js   134.02 kB │ gzip: 48.33 kB
✓ built in 213ms
```

兩項工程規範檢查輸出分別為「工程規範引用 0.2.1：一致。」與「工程規範 0.2.1：內容與格式檢查通過。」；`git diff --check` 無輸出。

未做／限制：Vite 在沙箱外已可啟動；Chromium 沙箱內仍因 `bootstrap_check_in … Permission denied (1100)`／SIGTRAP 啟動失敗，沙箱外執行申請回 `Rejected("approval request failed")`。因此 1440／390px 淺深色截圖、computed style、真實 hover／focus、Tab／dialog 焦點回歸均未完成，不以 SSR 或 CSS 閱讀代稱瀏覽器驗收。待派工者補驗。未修改後端、安裝套件、載入外部字型／圖片、切換分支、commit 或 push。Portal 全域索引仍未同步（工作樹可寫範圍外，且既有交接已記錄未找到 ERP-S065）；請派工者將本段連回原任務，狀態維持待 Code Review／補畫面驗收。

## 圖示與字型修正（2026-12-15）

依本人最新共通規則，保留派工者已更新的 `@lucide/vue` 1.92.0 套件檔，在原工作樹修改，未新增套件、連外、切分支、commit 或 push；後端與 API 未修改。

- 唯讀參考設計畫板 AgentCraft 七個產品設計提案的 FlowERPInventory、ERPPurchase、ERPStatesA／B；依導覽與狀態用途選用 ChartNoAxesCombined、Warehouse、FileText、ScanLine、Tag、PackageOpen、Search、WifiOff、ShieldAlert 等具名元件，沒有搬入畫板 HTML。
- 基礎元件與既有業務頁面的符號圖示、自繪導覽 SVG 改成 Lucide；全部指定 1.8 筆畫、aria-hidden，沿用元件的 currentColor 與 round linecap／linejoin。原生選單選項移除勾號，以「相符」文字呈現。品牌 Logo 與實際資料圖表保留；商品缺圖改用 Lucide 類別圖示。
- Inter 5.3.2、JetBrains Mono 5.3.1 的 latin WOFF2 與授權放在 `frontend/src/assets/fonts/`，CSS 相對路徑交給 Vite 產生雜湊資源；font-display swap、100–900 與 Fontsource latin unicode-range 已設定。中文字使用系統字型，等寬 token 仍以 JetBrains Mono 開頭。Fraunces 不適用本產品，未散布。
- 第三方授權整理於 `docs/third-party-licenses.md`；Lucide 完整授權亦放在字型資源目錄。
- 指標標籤與數字／骨架距離增加至 12px；共用 dialog 開啟後選第一個可輸入欄位，沒有欄位才選主要按鈕，移除關閉按鈕 autofocus。既有點收確認 dialog 沒有欄位，改聚焦確認送出。

驗證：`cd frontend && npm test && npm run typecheck && npm run build` 結束碼 0，31 項測試全數通過，無略過。新增前端符號／自繪圖示掃描、Lucide SSR 筆畫與無障礙屬性、本地字型檔頭／授權／CSS 路徑與設定檢查。最終建置產生兩個 WOFF2 雜湊資源，沒有字型解析警告。兩項工程規範檢查與 `git diff --check` 通過。

本輪未執行瀏覽器視覺與實際鍵盤焦點驗收，不能以 SSR、型別檢查代稱完成。Portal 全域進度仍交派工者同步（既有紀錄所述索引位於可寫範圍外），摘要請更新為「圖示與本地字型修正完成，31 項測試、typecheck、build 與規範檢查通過；待瀏覽器與人工畫面驗收」。
