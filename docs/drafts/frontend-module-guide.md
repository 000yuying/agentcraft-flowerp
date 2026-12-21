# 前端模組規範草案

ERP-S064｜2026-12-14｜**提案，尚未生效**。適用 React 與 Vue 的新功能及逐步重構；不要求改換框架。本專案維持 Vue 3.5.47、TypeScript 6.0.3、Vite 8.4.1。核准前不能把本草案當成既有 CI 關卡。

依據：工程規範快照 0.2.1 的 architecture-principles、layering-rules、module-boundaries、coding-principles、language-guides/typescript、quality-gates 與 architecture-testing。目標是明確責任與可回歸驗證，不增加空殼 Repository 或為每個元件建立抽象。

## 分層與目錄

```text
src/
  main.ts                       # Vue 啟動；React 可用 main.tsx
  app/
    App.vue                     # React 為 App.tsx
    routing/                    # 路由與頁面組裝
    layouts/                    # 殼層、導覽、身分呈現
    providers/                  # 注入工作階段、主題與依賴
    styles/                     # 全站版面；匯入 shared tokens
  features/
    auth/
      index.ts                  # 明確匯出公開介面
      ui/                       # LoginPage.vue 或 LoginPage.tsx
      model/                    # 狀態、使用情境、純規則
      api/                      # 該功能的端點與 DTO 轉換
    receipt-orders/
      index.ts
      ui/
      model/
      api/
    receiving/
      index.ts
      ui/
      model/
      api/
    inventory/                  # 庫存與商品目錄共用商品查詢
    dashboard/
    demo/                       # 示範環境資訊，非產品展示狀態切換器
  shared/
    ui/                         # 無業務語意的 Button、Dialog 等，確有共用才抽
    api/                        # HTTP transport、錯誤與取消
    lib/                        # 有明確名稱的純工具；不建立萬用 utils.ts
    styles/                     # tokens.css、共用基礎樣式
    assets/                     # 品牌圖示等靜態資源
```

依賴為 `app → features → shared`，app 也可直接使用 shared。features 彼此預設不直接引用；跨功能流程由 app 組裝並注入狀態、唯讀資料與回呼。確有必要的契約例外需列出擁有者與理由並經審查，不能把全部業務型別搬入 shared。每個功能內 `ui → model／api`、`api → shared/api`；純規則不能依賴 Vue、React、DOM、fetch 或儲存空間。

## 規則與檢查對照

| 編號 | 規則與責任 | 工具、範圍及現況 |
| --- | --- | --- |
| F01 | 禁止 shared 向上引用、feature 引用 app、循環與任意跨功能深層引用；包含動態 import 與重新匯出 | 提案使用 dependency-cruiser 檢查 TS／TSX 與 Vue SFC 相容性，或經驗證的 AST 檢查器；**尚未安裝或實作**。須以反向引用、循環、別名、動態引用負向案例驗證；目前人工追查 import |
| F02 | 每個功能由 index.ts 公開最小介面；型別、狀態與端點由資料擁有者管理；app 協調跨功能失效與重新載入 | 同 F01 的公開入口規則＋PR 人工檢查資料所有權；尚無自動邊界檢查 |
| F03 | 元件／頁面 PascalCase；Vue `.vue`、React `.tsx`；功能目錄 kebab-case；函式與變數 camelCase；型別 PascalCase；Hook／composable 使用 use 前綴 | 提案 ESLint 命名規則＋檔名檢查；尚未導入。人工審查語意，型別由既有 vue-tsc 檢查；React 專案用其既有 tsc |
| F04 | 元件負責呈現、使用者事件、焦點與可及性；model 負責流程狀態、驗證與純計算；資料存取不散落於 UI | 提案 ESLint 限制 UI 的 fetch／storage 使用及 F01 依賴檢查；目前人工＋Node 純規則測試＋Playwright 操作測試。工具無法單獨判定職責是否合理 |
| F05 | shared/api 管 timeout、序列化、標頭與通用錯誤；feature/api 管路徑、DTO、轉換；auth 擁有憑證，app 注入 transport 所需存取能力 | Node API 測試檢查 401、429、逾時及標頭；提案 ESLint 限制直接 fetch。避免 transport 匯入 auth 造成反向依賴 |
| F06 | 工作階段、待確認寫入由各功能持有；不可任意修改其他功能狀態；保留同操作者、同鍵、同內容重試與登入失效流程 | Node session／API／receiving 測試與 Playwright 重試流程；人工檢查儲存鍵、交易時序、登出清除。瀏覽器暫存不等於離線同步佇列 |
| F07 | 顏色、字體、間距、圓角、層級等以語意 tokens 使用；明暗主題集中定義；先保留既有 --ac-*，視覺 PR 再按選定設計稿調整 | 提案 Stylelint 禁止 tokens 以外原始色碼並建立審查過的 SVG／圖表例外；尚未導入。Playwright 截圖＋人工設計比對；CSS 語法通過不等於外觀相符 |
| F08 | 不複製設計匯出程式的 inline style 與示範資料作為正式架構；展示切換器不進產品；真實產品狀態由資料驅動 | 人工檢查＋Playwright 真實正常／異常情境；示範狀態按鈕不得作為唯一測試入口 |
| F09 | 業務規則用清楚型別及具名常數，不使用 any 掩蓋契約；庫存十進位字串／BigInt 精度不可因拆分遺失 | 既有 vue-tsc、Node 數量與驗證測試；提案 ESLint no-explicit-any；React 改用對應專案型別指令，不能聲稱本 Repo 已驗證 React |
| F10 | 只抽真正共用的語意，不以行數強迫拆元件；功能旁保留測試，端到端測試維持集中 | PR 人工審查改動原因、呼叫關係及測試；Node／Playwright 驗證責任邊界，無自動「合理抽象」判定工具 |
| F11 | 鍵盤焦點、欄位錯誤、44px 觸控與 4.5:1 文字對比須有證據 | Playwright 鍵盤與尺寸量測；提案 axe-core 自動掃描＋人工對比與輔助技術檢查，尚未導入 axe，截圖也不能替代互動驗證 |

工具導入另開 PR，先記錄鎖定版本、相容性、規則與負向案例，再列入 CI；不在本文件任務安裝套件或增加設定。React Hook 與 Vue composable 可有不同生命週期寫法，共用的是責任與依賴方向，不是強求同一份執行期狀態實作。

## FlowERP 的落地關卡

既有命令：`npm test --prefix frontend`、`npm run typecheck --prefix frontend`、`npm run build --prefix frontend`、在 `frontend/` 執行 `npm run e2e`。後者需既有 runner 所要求的獨立測試資料庫與瀏覽器；不可連到需要保留資料的環境。兩項工程規範引用檢查僅核對文件引用，不檢查 JS 模組邊界。

先以拆分 PR 保留路由、外觀、API、storage key 與互動，再以獨立視覺 PR 對照畫面清單。每個 PR 保存當前 SHA 的結果；人工核准前，本提案不覆蓋既有工程規範。
