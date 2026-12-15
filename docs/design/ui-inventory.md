# FlowERP UI 現況盤點（ERP-S066）

盤點日期：2026-12-15。依本輪工作目錄 HEAD `f7397aa` 的實際程式重寫；`git diff develop -- frontend` 無差異，含 ERP-S022 改版及 ERP-S065 基礎元件。未連外確認遠端版本。行號以本版為準，以下程式位置均相對 Repo 根目錄。

本次僅靜態盤點及既有測試／建置，不代表瀏覽器視覺、鍵盤或人工驗收完成。設計畫板 HTML 屬參考資產，未列為可執行頁面，亦未搬用其內容。

## 盤點摘要

- 數量：業務頁面與狀態 10 組（含展示頁）；自製基礎元件 12 個 ui 元件，另有 OrderTable 與各檢視內原生登入、篩選、分頁、步進器、確認 dialog 等 7 處待遷移位置；文字符號、Emoji 或自繪 SVG 圖示約 25 處（導覽 5 個自繪 SVG、商品插圖 6 種，其餘為文字符號）；品牌 Logo 與資料圖表保留。
- 最該先處理的 5 項：（1）取得套件核准並自帶 Inter／JetBrains Mono；（2）建立 Tailwind 與 `style.css` 的 reset／layer 衝突處理；（3）統一 Lucide 取代全部文字符號與導覽 SVG；（4）UiButton／Input／Dialog／Table 改以 shadcn-vue 為底；（5）收斂 `style.css:892–949` 與 `ui.css` 硬編字級、圓角與間距到 `--ac-*`。
- 遷移順序摘要見文末五批；建單與點收（第 4 批）業務風險最高，須真實流程測試。

## 依賴與入口

`frontend/package.json:12` 的執行依賴僅 Vue 3.5.47；開發工具為 TypeScript、Vite、vue-tsc、Playwright。Tailwind CSS、shadcn-vue／Reka UI、Lucide（指定 `@lucide/vue`）均尚未導入；選型不等於實作完成。套件版本、實際匯出名稱、Vue／Vite 相容性、維護、授權及大小留待後續可連網查證並經本人核准，本輪沒有安裝。

業務路由由 `frontend/src/App.vue:16` 及 `:79` 的 hash 分派；展示入口由 `frontend/src/main.ts:5` 在 DEV 分流，不依賴登入。`/ui-kit` 與 `/inventory/#/ui-kit` 是同一展示用途，正式建置不開啟展示入口。

## 頁面與第 10 條評估

此處「大致符合」只指原始碼中的呈現方式適合流程；不表示已通過成熟元件庫互動、無障礙或實機密度驗收。目前業務頁並未改用 ERP-S065 的 Ui* 元件。

| 頁面／位置 | 用途與主要工作流程 | 呈現與第 10 條評估 |
| --- | --- | --- |
| 登入 `App.vue:53` | 一般帳密或選示範角色 → 帶入 → 登入；顯示／隱藏密碼、複製示範密碼 | 中央表單卡與角色選取卡；用途合理，登入卡有陰影，手機隱藏角色長說明。應保留清楚權限與重置提示，避免再增加裝飾卡。 |
| 共用外框 `App.vue:58` | 導覽、搜尋庫存、建單、登出、切換主題、手機抽屜 | 桌面窄側欄＋頂列、手機抽屜，大致符合效率取向；圖示自繪，抽屜焦點自行管理，尚需鍵盤實測。供應商／報表為停用導覽，非獨立頁面。 |
| 儀表板 `views/DashboardView.vue:10` | 看指標 → 低庫存／待點收 → 單據作業 | 四張指標卡、多區圖表／表格／活動清單；資料分組合理但卡片數多，應評估減少外框與垂直留白，不直接判定全數改表格。 |
| 庫存 `views/InventoryView.vue:11`，`#/inventory` | 搜尋、低庫存勾選 → 比較商品與安全庫存 | 桌面表格，手機精簡列（`style.css:973`），大致符合；保留欄位語意與數量對齊。 |
| 商品 `views/InventoryView.vue:12`，`#/products` | 搜尋／低庫存 → 照片辨識商品 | 外層卡內每品項再用卡片；照片目錄有理由採網格，但巢狀卡與留白可減量，管理密度需實機驗收。 |
| 入庫單 `views/OrdersView.vue:14` | 日期／供應商／狀態篩選、排序 → 分頁 → 明細 | 表單＋表格＋分頁，手機改標籤列；大致符合，應維持每頁 20 筆與總數，避免以大量卡片替換桌面表格。 |
| 建立預計單 `views/CreateOrderView.vue:21` | 供應商／單號 → 增刪品項 → 數量 → 建立／原內容重試 | 分段表單與可編輯表格，手機直向欄位；大致符合。業務驗證、50 列限制、同商品不得重複及重試鎖定須保留。 |
| 單據明細 `views/DetailView.vue:7` | 查表頭、品項、實收／品況／入庫後庫存 → 返回或點收 | 單一區塊＋表格，大致符合；手機橫向捲動需驗證可讀性，404／載入錯誤已有分流。 |
| 點收入庫 `views/ReceivingView.vue:67` | 掃單 → 儲位／實收／原因 → 摘要 → 確認 → 已入庫唯讀或原內容重試 | 格線表格＋寬螢幕側摘要／窄螢幕上下分區、確認 dialog；符合操作流程方向。摘要內多個小數值區塊，應控制留白；不宜拆成互不對齊的大卡片。 |
| 未知網址與共用載入／錯誤 `App.vue:52,77,79,86` | 返回首頁、重新載入、恢復待確認操作 | 簡單狀態卡／提示／骨架，資訊簡潔；尚未共用 UiState／UiNotice。 |
| 元件展示 `views/UiKitView.vue:26` | 比較淺深色、hover／focus／disabled／loading、開關雙尺寸 dialog | 12 個自製元件展示，網格與區段適合檢視元件，不能據此判定業務密度達標。固定樣本 class 不等於實際互動驗收。亦須遷移，不能當成成熟套件已導入。 |

`style.css` 無漸層宣告；一般卡片陰影為 none（`:119`），主要陰影在登入卡（`:672`）與手機抽屜（`:775`）。目前問題不是全站過多陰影；卡片層級、固定留白與字級仍須實機判斷。

## 自製基礎元件與替換方向

下表的元件名稱是指定技術組合內的遷移候選，不是已查證可直接安裝的版本 API。共用外觀包裝可以保留，但應以套件標準互動為底層。低風險也需淺深色與停用狀態回歸。

| 位置 | 現況 → 建議方向 | 難度／風險 |
| --- | --- | --- |
| `components/ui/UiButton.vue:5` | 原生 button＋載入符號 → shadcn-vue Button＋Lucide LoaderCircle | 低；保留 type、disabled、loading、防重複操作。 |
| `components/ui/UiChip.vue:6` | aria-pressed 按鈕 → Toggle／ToggleGroup | 低至中；雙向 selected、鍵盤與群組語意。 |
| `components/ui/UiBadge.vue:6` | 自製狀態標籤 → Badge＋Lucide | 低；保留五型文字與對比。 |
| `components/ui/UiInput.vue:8` | label／input／提示 → Input、Label、表單錯誤包裝 | 中；保留 useId、描述連結、錯誤與 v-model；不預設另加表單驗證依賴。 |
| `components/ui/UiTable.vue:5` | 自製靜態 table／骨架 → Table＋Skeleton | 中；caption、數字欄、選取列、空／錯誤、捲動可達性。進階 Data Table 僅在實際需求成立後評估。 |
| `components/ui/UiDialog.vue:15` | 原生 dialog＋自行同步焦點 → Dialog（Reka UI） | 中；受控 open、Escape、焦點圈限／返回、卸載、雙尺寸與事件重入。 |
| `components/ui/UiNotice.vue:6` | 自製訊息列 → Alert＋Button | 低；保留 bad 的 alert 及其他 status，勿把持續訊息全部改短暫通知。 |
| `components/ui/UiState.vue:8` | 七種狀態與文字符號 → 套件版面／Button／Skeleton＋Lucide | 低至中；無須假設有單一同名套件，保留錯誤碼與重新操作。 |
| `components/ui/UiMetric.vue:5` | 指標容器與骨架 → 輕量組合／Skeleton | 低；保留業務指標封裝，不必為每個數值增加 Card。 |
| `components/ui/UiSidebar.vue:5` | 自製導覽與人員卡 → Sidebar／Sheet 組合 | 中；目前僅展示使用，不能直接取代業務窄側欄；權限、停用項、目前頁與手機焦點需測試。 |
| `components/ui/UiPageHeader.vue:5` | 自製麵包屑／頁首 → Breadcrumb、Button 的共用組合 | 低；保留連結與目前頁語意。 |
| `components/ui/UiMobileBar.vue:5` | 自製頂／底列 → 版面組合＋Button | 中；沒有必要強套單一元件，固定底列、safe-area、鍵盤遮擋、展示 sticky 差異須驗證。 |
| `App.vue:54–77` | 原生登入表單、角色 radio、抽屜、提示、骨架 → Input／Label／RadioGroup／Sheet／Alert／Skeleton | 中至高；登入、角色帶入、401、session、復原操作與導覽焦點會受影響。 |
| `components/OrderTable.vue:13,16` | 自製鍵盤 Tabs、table、badge → Tabs／Table／Badge | 中；compact 隱藏佔位列不可遺失（`style.css:951`），避免切頁位移與輔助工具讀出隱藏列。 |
| `views/OrdersView.vue:15,18` | 原生日期、select、分頁按鈕 → Input／Select／Pagination；Date Picker 為需求確認後候選 | 中；保留日期限制、20 筆分頁、過期回應 generation 保護與 API 查詢參數。 |
| `views/InventoryView.vue:11–14`、`DashboardView.vue:10–13`、`DetailView.vue:7` | 搜尋、checkbox、表格、badge、狀態 → Input／Checkbox／Table／Badge／Alert | 中；庫存篩選、手機欄位語意、導向及載入／錯誤要回歸。 |
| `views/CreateOrderView.vue:21–23` | 原生欄位、select、可增刪表格 → Input／Select／Table／Button／Alert | 高；數值轉型、原生 required、動態列焦點、原內容重試及冪等鍵不可改壞。 |
| `views/ReceivingView.vue:75–94` | 篩選、儲位／原因 select、自製步進器、表格、確認 dialog → ToggleGroup／Select／Number Field（Reka UI 候選）／Table／Dialog | 高；快照篩選、BigInt 差異、數量邊界、損壞不入帳、差異原因、超收提示、鎖定與重試均屬業務關鍵。 |

所有以上位置前綴為 `frontend/src/`。`ReceiptChart.vue:9` 是資料圖表，自製幾何與可讀資料表不應當作普通 Icon 直接換掉；後續可獨立評估圖表套件，須本人核准，不在本輪增加依賴。

## 圖示逐處盤點

未發現另用 Emoji 圖檔；下列 Unicode 符號包括可能以 Emoji 呈現的警告符號，均需改用統一圖示。Lucide 名稱為建議，實際可用匯出待核准版本確認。保留文字標籤及 aria-label，裝飾 Icon 設 aria-hidden。

| 位置（前綴 `frontend/src/`） | 現況 | 建議 Lucide |
| --- | --- | --- |
| `App.vue:24–28,63` | 五個導覽 path 自繪 SVG：儀表板、庫存、單據、點收、商品 | ChartColumn、Warehouse、FileText、ScanLine、Tags |
| `App.vue:54,72` | ☾／☀ | Moon／Sun |
| `App.vue:55` | ✓ 已選擇 | Check |
| `App.vue:61` | 關閉 × | X |
| `App.vue:68` | ☰ | Menu |
| `App.vue:70` | ＋ 新增入庫單 | Plus |
| `App.vue:77` | 重試連結 → | ArrowRight |
| `views/DashboardView.vue:10` | 指標 ↗ | ArrowUpRight |
| `views/DashboardView.vue:11,12,13` | 查看全部／所有單據 → | ArrowRight |
| `views/CreateOrderView.vue:23` | ＋ 新增品項 | Plus |
| `views/ReceivingView.vue:74` | ✓ 已入庫、明細 → | Check／ArrowRight |
| `views/ReceivingView.vue:84` | 數量步進 −／＋ | Minus／Plus |
| `views/ReceivingView.vue:86,91,92` | ✓ 相符／全部相符／已入庫 | Check |
| `views/ReceivingView.vue:92` | 警告 !、資訊 i | CircleAlert／Info |
| `lib/receiving.ts:12` | 原生 option 文字「✓ 相符」 | 改為純文字「相符」；若遷移自訂 Select item，可搭 Check，不能在原生 option 直接塞 SVG。 |
| `views/UiKitView.vue:35` | 返回 ← | ArrowLeft |
| `components/ui/UiButton.vue:5` | 載入 ◌ | LoaderCircle |
| `components/ui/UiChip.vue:6` | 選取 ✓ | Check |
| `components/ui/UiBadge.vue:4,6` | ✓／⚠／×／ⓘ／− | CircleCheck／TriangleAlert／CircleX／Info／Minus |
| `components/ui/UiNotice.vue:4,6` | ✓／⚠／×／ⓘ | CircleCheck／TriangleAlert／CircleX／Info |
| `components/ui/UiState.vue:5,8` | 空 □、搜尋 ⌕、載入 ◌、離線 ⚠、404 ?、403 ⊘、500 ! | PackageOpen／Search／LoaderCircle／WifiOff／FileQuestion／ShieldBan／CircleAlert |
| `components/ProductArt.vue:2–8` | 商品照片失敗／缺照片時自繪 SVG（由 `ProductImage.vue` 使用）：茶、咖啡、包材、清潔、零食、其他 | 為避免自繪符號延續，建議 CupSoda／Coffee／Package／SprayCan／Cookie／PackageOpen；它是商品插圖而非操作 Icon，替換後辨識度與照片失敗備援需確認。 |

`components/BrandLogo.vue:4` 為品牌 Logo，依規範例外保留。`components/ReceiptChart.vue:9` 的 SVG 是數據圖表（包含座標、平均線、逐日長條），不是功能圖示，保留並另作圖表品質回歸。使用者姓名首字（`App.vue:71`、`UiSidebar.vue:5`）為身分縮寫；`ReceivingView.vue:79` 的分類首字為分類縮寫，建議改上述分類 Icon 或完整分類文字，避免以單字充當圖示。數值正負號（`lib/receiving.ts:3`）、缺值「—」、日期區間「～」、文字分隔「·」與標點不屬 Icon，勿機械式換掉。

## 字型與設計變數

- `tokens.css:14,45` 宣告 JetBrains Mono、Inter 與系統／中文字型 fallback，但原始碼沒有 `@font-face`，`frontend/public/` 沒有字型檔，`index.html` 無外部字型引用。目前不能宣稱已自帶 Inter／JetBrains Mono；後續須隨專案保存 OFL 字型、授權及所需字重，經核准後導入。不連外部字型服務。
- `tokens.css` 已集中淺深色配色、字型、字級、間距、圓角、陰影與焦點變數；變數定義本身的色碼屬唯一來源，不列成違規。`style.css:1` 已匯入 tokens，前段多數樣式走變數；不能將整站描述為沒有 tokens。
- 硬編色彩：`style.css:901` 的 `color:white`、`:944` 的 `rgb(21 24 28 / .65)` backdrop 應分別對應語意前景與 `--ac-scrim`。`transparent`、`currentColor` 為透明／繼承語意，不需另造色碼 token。
- 點收／外框覆寫 `style.css:892–949` 仍大量繞過尺寸 tokens：`:894` 字級 12px；`:898` padding 24px 28px；`:900` 標題 28px；`:901` 圓角 6px、字級 13px；`:904` 圓角 22px；`:906` 圓角 10px；`:908–926` 字級 12／13／14／15／17／18／20／26px、間距、8px 圓角與 44／56px 控制高度；`:943,948` dialog 圓角 12px、標題 20px。應映射既有 `--ac-fs-*`／`--ac-space-*`／`--ac-radius-*`／觸控與 Icon 尺寸，必要時補有意義 token。
- 硬編陰影幾何：`style.css:610` inset 已用 border-width token，但 `:911` 差異標記 `inset 4px 0 0` 仍固定；登入與抽屜陰影已用 `--ac-shadow-2`，毋須誤列色碼違規。
- 新共用樣式 `components/ui/ui.css:1–36` 多數色彩已用 tokens，但尺寸尚未統一：`:1,3,9,11` 按鈕／晶片／標籤字級 13–16px、圓角 6／8／12px；`:17–20` 輸入、表格、指標圓角 8／12px、字級 13／14／28px；`:21–25` 導覽、頁首、dialog、狀態圓角 8／10／12／14px、字級 12／13／20／22／28px；`:26,35,36` 展示及骨架間距與圓角仍固定。`:4` hover inset 2px、`:6,32` focus 2px 與 offset 2px、`:5` brightness(.94) 都應納入互動 tokens；`:23` dialog 陰影已用 `--ac-dialog-shadow`。
- `App.vue:63` 導覽 SVG 固定 viewBox／stroke-width，`style.css` 的 `.nav-icon` 尺寸與 `ui.css:25` 文字狀態圖示 28px 應改用共同 Icon 尺寸／線寬策略。`BrandLogo.vue:4` 的動態字級與間距屬品牌例外圖形的版面，仍應評估透過共用尺寸 token 管理；`ReceiptChart.vue:9` 與分類圖動態高度是資料幾何，不能將每個座標誤當設計 token 缺失。

## Tailwind 導入的既有 CSS 衝突

| 衝突點與實際位置 | 建議做法與驗證 |
| --- | --- |
| `style.css:2–81` 全域 reset、button／a 最小高度、標題／表單樣式；Tailwind Preflight 也重設同類元素 | 先確認核准版本的 reset 與 layer 次序，再決定單一 reset；避免同時保留兩套互相覆蓋。驗證一般連結、按鈕、表單、table 及 dialog。 |
| `.primary`、`.row`、`.stack`、`.sidebar`、`.card` 與 `ui.css` 的 `.ac-button.primary` 等並存；`:892` 後又覆寫舊樣式 | 先遷移共用元件邊界並控制舊樣式作用範圍，移除已無使用的規則須獨立核對；避免靠全面 `!important` 或載入順序碰巧取勝。 |
| shadcn 預設語意變數與目前 `--ac-bg`／`--ac-surface` 名稱、淺深色 `[data-theme]` 及 `.ac-theme[data-theme]` | Tailwind 主題／套件語意 alias 必須引用 `--ac-*`，保留 bg／surface 既有語意，不增加第二套色彩權威；展示區與 teleport 到 body 的 Dialog 主題要實測。 |
| 固定斷點 480／639／767／860／1023／1359 等（`style.css`）、表格手機化、摘要 sticky、抽屜、底列 | 不直接套預設斷點取代現行流程。先建立各寬度基準，測長品名、橫向捲動、欄寬、手機鍵盤與固定底列遮擋。 |
| 自訂原生數字外觀、disabled、aria-invalid 與焦點樣式（`style.css:917–927`） | 與套件控制狀態逐項對照，避免步進器雙重按鈕、錯誤框覆蓋 focus 或停用色失真。 |
| 字型尚未打包、工具 class 中的固定值 | 自帶字型先完成，再核對換行與密度；不以任意值 utility 大量重現舊硬編，工具 class 應映射 tokens。 |

## 分批遷移工單建議

以下只是待派工批次，未另登記任務編號；新增依賴均須本人先核准。

| 順序 | 範圍與先決條件 | 特別測試與業務影響 |
| --- | --- | --- |
| 1 | 核對套件版本／授權／大小／相容性、取得核准；建立現況桌面／手機淺深色基準，補自帶字型、tokens 與 Tailwind layer 設計 | 全站文字換行、對比、密度、reset 回歸；會影響所有業務畫面。 |
| 2 | 導入統一 Lucide、遷移 UiButton／Badge／Chip／Input／Notice／State／Skeleton；同步 ui-kit | 標籤、鍵盤、focus、disabled、loading、圖示名稱與尺寸。基礎元件不能只有展示通過，仍需業務接入驗證。 |
| 3 | Dialog、Table、頁首、側欄、手機列；先在 ui-kit 驗證，再接外框／登入與查詢頁 | Escape、Tab、焦點返回、主題 teleport、抽屜、safe-area、登入／權限／401、搜尋／日期／排序／20 筆分頁／手機表格；會影響既有查詢與工作入口。 |
| 4 | 建單與點收遷移；前提為表單／Select／數量控制／Dialog 行為已確認 | 必須真實流程測試：50 列、重複商品、數量界線、掃描 Enter、全部套用儲位、差異原因、超收 >10%、BigInt、損壞排除庫存、唯讀角色、確認後鎖定、網路結果不明與原內容重試／冪等不重複入帳。最高業務風險。 |
| 5 | 儀表板／商品視覺整理、照片失敗備援、移除經確認無用的舊 CSS | 指標與表格導向、圖表鍵盤／資料表、圖片載入失敗、低庫存與活動；以效率與資訊層級評估減卡片，保留業務功能。完成跨頁淺深色／桌機手機人工驗收。 |

每批至少跑既有前端單元測試、typecheck、build 與工程規範檢查；影響登入、建單、點收及分頁的批次還需真實 API／瀏覽器回歸。靜態測試通過不等於焦點、觸控尺寸或人工驗收通過。
