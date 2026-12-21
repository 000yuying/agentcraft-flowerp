# FlowERP 前端拆分與設計移植計畫草稿

ERP-S064｜2026-12-14｜提案，尚未生效。本次沒有實作任何拆分或移植。

已確認順序：**先拆模組並確認功能沒壞，再移植設計稿，兩者分開 PR**。下列 PR 代號只是規劃批次，沒有建立分支、工單、Commit 或 PR；後續實作仍須登記實際唯一任務編號。以 [模組草案](frontend-module-guide.md) 與 [畫面清單](flowerp-screen-inventory.md) 作為審查附件。

## 現況與拆分限制

目前不是完全未拆分：已有六個 views、五個 components 與四個 lib；問題集中在 App.vue 同時承擔 hash 路由、登入、示範帳號、主題、抽屜及殼層，workspace.ts 集中所有業務資料、認證與重試暫存，api.ts 混合 HTTP 與多功能型別。各 view 直接依賴 workspace，OrdersView 又自行查詢列表，refresh 同時載入五個端點。

拆分階段保留現有 URL、DOM、CSS 載入順序、文案、storage key、API 請求與驗證行為；不順手重做權限、分批收貨、離線同步或視覺。新設計需要的功能另由原工單及後端前置處理。

補充（人工決定與查證，2026-12-14）：共用殼層採 ERP*.dc.html 的文字側欄，不用 FlowERPHiFi 的圖示窄欄。ReceivingView.vue 建立的 pending.key 沒有傳給 api，但後端 ReceiveReceiptOrder 不接收此鍵，而是依單據狀態與內容比對處理重送；依程式碼判讀不會重複入庫（未以實際請求驗證）。列為多餘欄位，低優先，拆分 PR 不處理。

## 現檔案 → 目標位置

以下路徑均相對 frontend/；分拆條目只移既有責任，不表示一次重寫。暫時轉接檔若必要，要在所屬 PR 結束前移除；不能永遠由新模組反向匯入舊 workspace。

| 現檔案／責任 | 目標位置 | 移動要點 |
| --- | --- | --- |
| src/main.ts | src/main.ts | 啟動入口保留；改匯入 app/App.vue 與明確樣式入口 |
| src/App.vue：路由與頁面組裝 | src/app/App.vue、app/routing/hash-route.ts | 維持 hashchange、已知頁與預設跳轉；先不導入新 router |
| App.vue：側欄、頂列、抽屜、頁尾 | app/layouts/WorkspaceLayout.vue、NavigationDrawer.vue | 複製現有 DOM 與 class；保留 focus trap、Escape、關閉後焦點及 skip link |
| App.vue：主題 | app/providers/theme.ts | 保留 flowerp.theme、系統偏好與 dataset.theme |
| App.vue：登入表單／錯誤／登入登出 | features/auth/ui/LoginPage.vue、model/session.ts、api/session-api.ts | auth 擁有 session 與角色；app 決定導向；不更改 401 與恢復流程 |
| App.vue：示範帳號與重置提示；lib/demo.ts | features/demo/ui/DemoAccounts.vue、DemoNotice.vue、api/demo-api.ts、model/demo.ts | /api/demo 404 不顯示；不抽成 shared 通用業務 |
| src/workspace.ts：restoreSession、session watch、operator | features/auth/model/session.ts | 保留 sessionStorage 的 flowerp.session 與同步 watch；提供唯讀角色能力 |
| workspace.ts：api 包裝與 401 協調 | app/providers/api-client.ts ＋ shared/api/http.ts | app 注入 token 取得與失效回呼，shared 不反向匯入 auth |
| workspace.ts：products、suppliers、locations、orders、counts、dashboard、refresh | 各 features/*/model 狀態＋app/providers/workspace-refresh.ts | inventory 擁有商品、receipt-orders 擁有單據與建單參照資料、dashboard 擁有統計；app 維持五端點載入順序／錯誤語意，最後移除全域可變容器 |
| workspace.ts：Pending、pendingKey、readPending、savePending | features/receipt-orders/model/pending-order.ts；features/receiving/model/pending-receipt.ts | 每個功能管理自身內容，app 注入操作者 id；共同 storage 原語只有真實重複才放 shared/lib；保留 flowerp.pending.* 鍵與損毀處理 |
| src/api.ts：request、ApiError | shared/api/http.ts、api-error.ts | 保留 /api 前綴、10 秒 timeout、Retry-After 與請求標頭；不在此檔存 token |
| api.ts：Session、登入錯誤文案 | features/auth/api/contracts.ts、model/login-error.ts | 文案屬功能，不塞進共用 transport |
| api.ts：Product、Supplier、Location | features/inventory/api/contracts.ts；features/receipt-orders/api/reference-contracts.ts | Supplier／Location 現階段只是建單／點收參照；待未來管理模組成立才另訂資料所有權，不預建空模組 |
| api.ts：Order、OrderLine、Counts | features/receipt-orders/api/contracts.ts | receiving／dashboard 由 app 傳入其需要的資料或轉換，不深層引用其他功能 |
| api.ts：Dashboard | features/dashboard/api/contracts.ts | 保留十進位字串；摘要子型別由其模組定義，不把所有 DTO 放 shared |
| api.ts：describeError | shared/api/error-category.ts ＋各功能 model/error-message.ts | 先抽錯誤分類；產品文字留原文，避免錯誤被轉兩次 |
| views/DashboardView.vue；components/ReceiptChart.vue | features/dashboard/ui/DashboardPage.vue、ReceiptChart.vue | 圖表鍵盤、隱藏資料表與 tooltip 原樣保留 |
| views/InventoryView.vue | features/inventory/ui/InventoryPage.vue、ProductCatalogPage.vue | 先保留內部共用呈現，再分頁包裝；不可因兩個路由複製篩選邏輯 |
| views/OrdersView.vue | features/receipt-orders/ui/OrdersPage.vue；model/order-list.ts；api/orders-api.ts | 保留分頁、generation 防止舊請求覆寫與日期篩選 |
| views/CreateOrderView.vue | features/receipt-orders/ui/CreateOrderPage.vue；model/create-order.ts | 表單／可刪列／上限 50、原內容重試及 sessionStorage 失敗時禁止送出 |
| views/DetailView.vue | features/receipt-orders/ui/OrderDetailPage.vue；model/order-detail.ts | 保留 404／一般錯誤與完成後庫存歷史值 |
| views/ReceivingView.vue | features/receiving/ui/ReceivingPage.vue、ReceivingLines.vue、ReceivingSummary.vue、ReceiveConfirmDialog.vue；model/receiving.ts；api/receiving-api.ts | 按查詢、編輯、驗證、確認、送出、唯讀分責任；整個 PR 只搬遷，原鍵問題另處理 |
| components/OrderTable.vue | features/receipt-orders/ui/OrderTable.vue | dashboard 不直接深層引用；app 以 slot／呈現資料組裝，若保留公開呈現介面需明列單向例外並審查 |
| components/ProductImage.vue、ProductArt.vue；lib/productPhotos.ts | features/inventory/ui/ProductImage.vue、ProductArt.vue；model/product-photos.ts | 商品語意不是 shared；維持 BASE_URL 與照片失敗插圖回退 |
| components/BrandLogo.vue | shared/ui/BrandLogo.vue | 真正跨功能品牌呈現，不承擔登入或角色行為 |
| lib/receiving.ts | features/receiving/model/quantity-rules.ts | 純函式不依賴 Vue、fetch 或 storage |
| lib/inventory.ts | shared/lib/number-format.ts、date-time.ts；features/inventory/model/stock-status.ts；receipt-orders/model/validate-lines.ts；dashboard/model/chart-geometry.ts | 按實際匯出責任拆開；BigInt 格式及日期時區不得改變 |
| src/tokens.css | shared/styles/tokens.css | 只搬位置，值不變；設計值調整留視覺 PR |
| src/style.css、各 view scoped style | app/styles/layout.css、shared/styles/base.css、各功能 ui/*.css／scoped style | 先保留單一入口與原規則次序，逐段確認優先序再移動；不可整批 scoped 化導致選擇器失效 |
| tests/unit/*.test.ts、index.js | 原測試入口保留，逐項調整匯入；新增功能測試可放對應 model 旁 | Node 原生 runner；不導入 Vitest。入口不可漏載測試 |
| e2e/*.spec.ts、scripts/*、public/products/*、index.html、vite／tsconfig／package* | 原位置 | 本輪規劃不要求變更工具鏈、資產 URL 或依賴 |

公開型別若出現 feature 間衝突，由 app 做明確轉換或傳入最小唯讀資料；不為消除 import 警告建立一份新全域 store。失敗時可回復單一拆分 PR，資料庫與 API 不需遷移。

## 小 PR 順序、驗證與風險

所有命令在 Repo 根目錄執行，E2E 例外標示。代號不是已登記的任務編號。

共同靜態／純測試關卡 G：

```sh
npm test --prefix frontend
npm run typecheck --prefix frontend
npm run build --prefix frontend
node scripts/check-standard.mjs
node workspace-packages/engineering-standard/scripts/check.mjs
git diff --check
```

整合關卡 E：先準備獨立本機資料庫及 runner 所需環境，**從 frontend/ 執行 `npm run e2e`**。runner 會 migrate、建立帳號與 seed，資料庫名稱須以 `_erp_s003` 或 `_e2e` 結尾；需已有 Go 模組快取與 Playwright 瀏覽器。不能將環境憑證放進文件或命令歷史。現有桌面／手機專案不等於 390 稿驗收；視覺階段另用 1440 與 390 寬、淺深色、固定資料與字型截圖。

| 批次 | 範圍／前置 | 驗證指令與必要情境 | 風險與退出條件 |
| --- | --- | --- | --- |
| A1 | HTTP、純格式與規則、tokens 搬遷 | G；API 401／429／逾時、數量上下限、照片對應；搬前後相同畫面截圖 | 匯入路徑與 CSS 順序；出現樣式或數字差異就停止，不接受以新設計解釋 |
| A2 | auth、demo、app providers；接 A1 | G＋E；兩角色登入、登出、401、重新登入恢復、非示範環境不洩漏示範帳密 | watcher／循環依賴／憑證生命週期；保留儲存鍵，逐項核對失效流程 |
| A3 | inventory、dashboard 與共享元件；接 A2 | G＋E；庫存搜尋、低庫存、商品照片回退、圖表鍵盤、深淺色 | 跨模組 DTO 與刷新同步、照片 URL；既有查詢結果與顯示不變 |
| A4 | receipt-orders 列表／建單／明細；接 A3 | G＋E；日期／供應商／狀態／分頁、50 列限制、重複商品、明細 404、原內容重試 | generation 競態與 pending 損毀；送出後結果不明不可新建另一筆 |
| A5 | receiving 規則／表格／摘要／dialog；接 A4 | G＋E；掃描查詢、差異原因、10% 提示、損壞不入可用庫存、viewer 禁寫、唯讀、網路中斷與同內容重試 | 最高交易風險；須補缺少的真實重試證據，不用 mock 代替交易驗證 |
| A6 | app 殼層與全域樣式最後分離、移除 workspace 轉接；接 A5 | G＋完整 E；所有既有路由、未知路由、抽屜焦點、theme、skip link；前後截圖 | CSS cascade 與掛載時序；確認無舊 workspace 引用、無新增功能後才完成拆分階段 |
| B1 | 人工確認設計版本後的 tokens／殼層移植；A 全部驗證完成 | G＋E；新增視覺比對案例，逐頁 1440／390、淺／深色；人工檢查導覽與內容不裁切 | 側欄已定為文字版；手機缺導覽稿，先補決策，不自行發明版型 |
| B2 | auth／共通狀態外觀；接 B1，功能依賴另排 | G＋E＋登入、404／500／403／離線／空／骨架／逾時截圖 | 不能顯示尚未實現的「資料已保存／同步成功」保證；後端未就緒的流程保留受阻紀錄 |
| B3 | 庫存與點收視覺，分兩個小 PR；接 B1及對應後端前置 | G＋E＋清單每個適用狀態、手機逐框對比 | 補貨、批次、核准與既有入庫語意不同，需契約就緒才啟用 |
| B4 | 其餘新功能每工單獨立 PR | G＋對應 API 契約／交易測試＋E＋各框截圖；依下表前置 | 不在純視覺 PR 混入資料模型與交易；缺契約時不可用設計假資料當交付 |

架構工具另開規則導入 PR，須有明確違規的反向測試、Vue SFC／TS 相容性證據；未導入前 A 階段用人工 import／循環審查，不宣稱已通過不存在的架構掃描。

## 缺後端資料與契約的畫面

依現有 `docs/api/openapi.json` 與 `frontend/src/api.ts` 判定：目前只有商品、供應商唯讀、儲位唯讀、儀表板、session、單次整單 receipt-orders 與 demo 等契約。以下「缺」是契約／前端可用資料缺口，不宣稱已審完所有後端內部實作。計畫未改後端，實作前仍須另讀 backend/AGENTS.md 與官方技能。

| 畫面／設計群 | 缺口 | 後端／前端既有工單 |
| --- | --- | --- |
| FlowERPInventory | 在途、建議補貨、依供應商建立採購草稿 | S023／S024 |
| FlowERPCount | 盤點單、盲盤、差異、覆核後調整 | S025／S026 |
| FlowERPRoles | 多職位待辦、任務進度與切換 | S027／S028；依賴 S039 |
| FlowERPGuards | 儲區規則、FEFO、單位、30% 核可、重量確認、24 小時草稿；目前僅有部分前端提示 | S029／S030，批號依賴 S045 |
| ERPPurchase | 採購價稅、付款、草稿、核准、PDF 與通知；現有預計入庫單不可替代 | S031／S032 |
| ERPPickShip | 揀貨任務、路徑、掃碼、出貨單與列印狀態 | S033／S034 |
| ERPReturns | 原出貨／收貨關聯、檢驗分流、退供應商、庫存回沖 | S035／S036 |
| ERPTransfer | 多倉、出庫、在途、交運、調入與差異 | S037／S038 |
| ERPPermissions | 多職位矩陣、核准上限與人員指派；目前僅 operator／viewer | S039／S040 |
| ERPSuppliers | 統編、聯絡、付款、進價、準時率、維護；目前只有簡要唯讀清單 | S041／S042 |
| ERPPartialReceive／Mobile | 分批、累計、剩餘、關閉剩餘／後補等狀態 | S043／S044 |
| ERPLots | 批號、效期、收貨最短效期、過期鎖定、FEFO | S045／S046 |
| ERPDamage | 報廢登記、照片、金額門檻、核准、扣帳 | S047／S048 |
| ERPNegativeStock／DamageMobile | 出貨、調撥、報廢各交易的負庫存阻擋與盤點任務 | S049／S050，依賴各扣帳流程 |
| ERPAudit | 可查詢稽核事件、前後值、裝置、匯出、單據軌跡與防竄改保證 | S051／S052 |
| ERPAnomaly | 六類異常、歷史趨勢、負責人與指派處理 | S053／S054；依賴 S051 |
| ERPLogin／Mobile | 工號、多職位、倉庫、30 天裝置記憶、鎖定與管理員通知 | S055／S056；與 S061 協調 |
| ERPPinSwitch／Mobile | PIN、裝置、閒置鎖定、換人、接手、主管解鎖 | S057／S058 |
| ERPCarrier／Mobile | 取號、作廢、標籤、追蹤回寫、批次與交寄；物流商待選 | S059／S060 |
| ERPForgot／Mobile | Email／簡訊驗證碼、期限與次數、密碼歷史、其他裝置失效 | S061 只有前端，後端新任務待登記 |
| ERPStatesA／MobileC | 維護時程、狀態／錯誤回報、權限申請與職位切換 | S062 只有前端，後端責任待補 |
| ERPStatesB／MobileB／MobileC | 離線持久佇列、自動同步、衝突與草稿恢復；桌面閒置 30 分鐘／手持 5 分鐘 | S063／S061／S058；現有 sessionStorage 原內容重試不是離線作業 |

## 待人工決定

共用殼層已定為文字側欄。未提供稿的既有頁面與手機導覽如何處理；角色／裝置／離線安全語意與後端工作範圍；稽核保存與防竄改保證；物流服務商；新檢查工具版本與導入門檻。上述決定不改變「設計為外觀基準」及「先拆後移植、分開 PR」兩項已確認原則。
