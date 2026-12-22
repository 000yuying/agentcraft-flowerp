# ERP-S024 前端：庫存總覽與補貨建議

日期：2026-12-21。分支：`feat/ERP-S024-inventory-overview-frontend`。
狀態：前端可支援的部分已實作，待 Code Review；採購草稿及設計稿缺少資料的區塊待人決定。未 commit、push、合併或部署。

## 查證與實作

工作樹開工時乾淨，無 `.codegraph/`，使用既有獨立分支。已讀 AGENTS、README、progress、ERP-S023 任務與實作、OpenAPI、共用架構／分層／模組／TypeScript 及 portfolio 規範。Portal portfolio 已存在 ERP-S024，未重複配置編號。

驗收來源為唯讀 FlowERPInventory.dc.html，並參考 FlowERPHiFi.dc.html、FlowERPHiFiDark.dc.html、FlowERPGuards.dc.html；未修改設計檔，未連外或新增依賴。

- 庫存路由改用 InventoryOverviewView；商品目錄保留原頁與照片。
- 使用 GET /api/inventory-overview，每頁 50 筆，可上一頁／下一頁；全部／需要補貨／庫存足夠直接傳遞省略／true／false 的 low_stock。
- stock、reorder_level、in_transit、suggested_quantity、low_stock 皆使用後端回傳值；不重算低庫存或補貨公式。數量格式及選取總量使用 BigInt，沒有 Number 精度遺失。
- 需要補貨包含現有庫存等於安全存量，亦含零；不表示補貨建議一定大於零。待點收足額時可顯示建議 0。
- 顯示品項、SKU、現有、安全存量、狀態、在途（待點收）、建議補貨及供應商（null 顯示未指定）。不推導供應商分單。
- API 沒有搜尋參數，輸入框明示「本頁」，不把單頁結果說成全商品搜尋。切換篩選、頁次、搜尋或重新整理會清除選取；不保留跨頁過期選項。
- 勾選只顯示已選數量及後端建議量總和。採購草稿按鈕停用，常駐文字說明未提供功能，不發出 POST 或顯示成功。
- 載入、空資料、服務／網路錯誤及重試有可朗讀提示；查詢時清除舊資料，較早回應不覆蓋較新篩選。401 沿用 workspace 清除登入。
- 沿用既有淺深 tokens 與手機卡片，按鈕／checkbox 標籤至少 44px；實際視覺、文字對比及觸控量測仍需瀏覽器驗收。

## 文件落差

- README.md:236 原僅記可用庫存及搜尋，缺安全存量篩選、待點收、建議量與草稿限制；已更新，並註明搜尋限本頁。
- docs/ai/ERP-S023.md:5 仍寫待審及整合受限；同檔 :109–112 已追加派工者整合測試通過。本次使用者另確認後端剛合併。屬 ERP-S023 歷史紀錄，不改寫他單狀態。
- FlowERPInventory.dc.html:29、40、59、83–84、107–111：設計稿公式乘二、低庫存包含在途、固定 KPI 及採購在途文案，與核准規則／現有 API 不一致。依本人定案與 API 呈現公式及 low_stock，不修改唯讀設計稿。未呈現無資料支持的 KPI、倉名、到貨時間及供應商分單承諾。

## 待人決定

1. 採購草稿沒有後端 API、採購權限或供應商分單契約；本次停止該寫入部分。選項：保留停用入口等待採購工單；或由本人另派採購 API 與分單規則後接續。
2. 設計稿倉名、更新時間、分類總數、缺貨影響訂單及採購在途 KPI 無契約支援。選項：核准只顯示現有欄位及篩選後總數；或另派後端統計／倉別 API 後補齊。未自行捏造數據或替代統計。

## 驗證

- `npm test --prefix frontend`：35 項全過（新增 4 項），涵蓋查詢參數、名稱／SKU 搜尋、空結果、回傳值精確加總、正常／空資料／錯誤與過期回應競態。
- `npm run typecheck --prefix frontend`、`npm run build --prefix frontend`：通過。
- 兩項工程規範檢查與 `git diff --check`：通過，僅代表引用／格式一致。
- 新增 frontend/e2e/inventory-overview.spec.ts：桌面／手機，檢查後端回傳、等於邊界、勾選、草稿停用、篩選參數、清除選取、失敗重試。使用攔截測試資料，不取代真實 API 整合。
- `cd frontend && npx playwright test e2e/inventory-overview.spec.ts`：2 項均於 Chromium 啟動失敗，macOS MachPortRendezvous Permission denied，未執行斷言。沙箱外重跑申請回 `approval request failed`，無截圖與瀏覽器驗收證據。
- 嘗試 Vite 啟動，8122 已被占用，未終止既有程序。派工者補跑時需確認 baseURL 指向此工作樹，執行上述 Playwright 與既有 inventory-detail 案例，再補 1440／390 淺深色截圖、4.5:1 與 44px 實測。沒有修改既有測試門檻或判定。
- 未修改後端或部署；未執行 Go／真實後端整合，不宣稱全產品回歸通過。

## 交接與全域進度

Portal workspace-management 位於可寫範圍外，本輪未更新。請派工者同步 ERP-S024 的分支、前端實作／單元測試證據、瀏覽器受阻與採購待決狀態，保留人工驗收未完成；再執行其 progress.mjs 與 --check。本 Repo progress 已更新。

## 派工者驗收（2026-12-21）

35 項單元測試、型別檢查與建置通過；瀏覽器測試桌面與手機通過（API 為攔截資料）。未驗證：未與真實後端整合。
