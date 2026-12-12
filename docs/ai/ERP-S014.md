# ERP-S014 介面改善第一批

用途：記錄登入、點收入庫及入庫單列表的實作與驗收，供 Claude 與本人審查。

狀態：技術驗收通過，待本人人工驗收；分支 feat/ERP-S014-ux-batch1，基於 develop 7fcb185。依賴既有權限、示範模式與點收流程；範圍及驗收依本次使用者指示，不改部署或重置邏輯，不 commit、不 push。

## 實作與設計決定

- 登入頁：僅示範模式顯示入庫員與檢視者角色卡，一鍵帶入 API 提供的帳密；未硬編碼示範密碼。依 `backend/actions/receipt_orders.go` 的 operator 檢查及正式路由，入庫員可建單與點收，檢視者只能查詢。
- 重置提醒移至登入表單前；登入後原有頂端提示保留。密碼可顯示／隱藏，按鈕提供正確 aria-label；登入函式與按鈕皆防重複送出。
- 登入錯誤分為帳密錯誤、429 限流及連線／服務異常。Retry-After 支援秒數與 HTTP 日期；非 JSON 錯誤仍能顯示可理解的訊息，不辨識帳號是否存在。
- 點收三欄從一開始標示必填與 aria-required；檢查時依品項順序檢查實收整數範圍、有效儲位與品況，指出品項及欄位並聚焦首個錯誤；提供 aria-invalid 及錯誤說明關聯。後端點收規則未放寬，原鍵重試流程保留。
- 入庫單列表改由 API 篩選建立日期（含起迄日，依資料庫時區）、供應商與狀態；提供「只看待確認」快速篩選與日期新舊排序。每頁 20 筆，顯示起訖及篩選後總數；變更條件回第一頁。手機以原有配色呈現直向單據欄位，避免表格橫向捲動。
- API 保留 data、counts 並新增 pagination（page、per_page、total）；counts 維持全庫筆數，total 為篩選後筆數。limit 預設 50、上限 100，page 為 1～1,000,000，供應商為正 int64；驗證日期、區間與排序白名單。查詢值全部參數綁定，排序只用固定 asc／desc 並以 id 同向排序，避免 SQL injection 與相同時間造成排序不穩定。
- 未改 Dockerfile、部署設定、示範重置邏輯或配色；`.local/` 已在既有 gitignore，無須再改。

## 變更檔案

| 檔案 | 修改 |
| --- | --- |
| `frontend/src/App.vue` | 角色卡、提醒位置、登入表單體驗 |
| `frontend/src/api.ts` | 錯誤狀態及 Retry-After 處理、登入專用文案 |
| `frontend/src/views/ReceivingView.vue` | 必填提示、逐項驗證、錯誤聚焦 |
| `frontend/src/views/OrdersView.vue` | 後端篩選、排序、分頁與載入狀態 |
| `frontend/src/components/OrderTable.vue` | 可隱藏本機篩選分頁籤，手機直向欄位標籤 |
| `frontend/src/style.css` | 既有色彩 token 的錯誤外框、手機單據與長字換行 |
| `backend/handlers/receiptorders/orders.go` | 查詢參數驗證、篩選、排序、分頁及總數 |
| `backend/tests/feature/receipt_orders_test.go` | 查詢驗證、篩選、日期、排序及超過 100 筆的分頁測試 |
| `docs/api/openapi.json` | 查詢參數與 pagination 回應契約 |
| `frontend/tests/unit/login.test.ts`、`index.js` | 登入錯誤測試與入口登記 |
| `frontend/e2e/ux-batch1.spec.ts` | 五項需求的桌機／手機驗證及六張截圖輸出 |
| `README.md` | 同步操作說明 |
| `docs/ai/ERP-S014.md`、`docs/progress.md` | 任務、驗證及交接 |

## 實際驗證（2026-12-12）

以下均為本工作目錄未提交內容的本機結果，不代表人工驗收或遠端 CI。

| 指令／位置 | 實際結果 |
| --- | --- |
| `npm ci --prefix frontend`／根目錄 | 成功安裝 54 個套件；原工作目錄無前端依賴 |
| `npm test`／frontend | 14 通過、0 失敗，包含新增登入錯誤測試 |
| `npm run build`／frontend | vue-tsc 通過；Vite 36 modules transformed，成功產生 dist |
| `GOCACHE=$PWD/.cache/go-build go vet ./...`／backend | 通過，exit 0；使用工作目錄內快取 |
| `GOCACHE=$PWD/.cache/go-build go test ./tests/feature -run 'OpenAPI\|Contract' -v`／backend | 通過；比對 15 個實際 JSON API 操作，含差異／路由過濾及登入契約 |
| `GOCACHE=$PWD/.cache/go-build go test ./...`／backend，DATABASE_URL 使用本次指定本機專用驗收庫 | **失敗**；非資料庫套件正常，資料庫 feature 在初始化測試庫時遭 `connect: operation not permitted`。新增分頁整合測試亦未能執行，不得視為通過 |
| `npm run e2e`／frontend，DATABASE_URL 使用本次指定本機專用驗收庫 | **失敗**；準備指令 migrate 在 PostgreSQL 連線階段遭 `connect: operation not permitted`，瀏覽器測試尚未開始 |
| `npx --prefix frontend playwright test --config frontend/playwright.config.ts --list`／根目錄 | 載入成功，共 18 項（既有 14＋新增桌機／手機各 2）；僅證明可載入，未實跑 |
| `node scripts/check-standard.mjs`／根目錄 | 工程規範引用 0.2.1 一致 |
| `node workspace-packages/engineering-standard/scripts/check.mjs`／根目錄 | 規範內容及格式通過；不等於全部架構或靜態分析通過 |
| `git diff --check`／根目錄 | 通過 |

Go 預設快取原受沙箱阻擋，改用工作目錄內快取後 vet 可執行。Go 全測與 E2E 均依規則申請沙箱外重跑，但工具拒絕申請（`approval request failed`，未提供進一步理由），因此沒有繞過資料庫限制，也沒有宣稱測試通過。

未執行：真實 PostgreSQL 篩選／分頁整合、18 項瀏覽器 E2E、實際手機／桌機視覺與無障礙檢查、遠端 CI、部署及專用 secret 掃描。已人工檢查本輪差異；新測試帳號使用 example.test，密碼於執行期隨機產生，不寫入 Repo。

## Claude 技術驗收補驗（2026-12-12）

Codex 沙箱無法連線 PostgreSQL，以下由 Claude 在本機補跑：

| 指令 | 實際結果 |
| --- | --- |
| `go test ./...`（本機 PostgreSQL 測試庫） | 全部通過。修正一個測試案例：查詢字串中未編碼的 `;` 會被 Go 視為無效參數而整段忽略，改為 `%3B` 並另加 `sort=random`，確認兩者都回 422 |
| `go vet ./...` | 通過 |
| `npm test`、`npm run build` | 14 通過；建置成功 |
| `npm run e2e`（`APP_PORT=8126`，避開本機預覽佔用的 8120） | 18 項全部通過（桌機、手機各 9） |
| 規範檢查 | 一致 |

E2E 測試修正：供應商下拉改用 `selectOption({index:1})`；登入加上遇 429 依 Retry-After 等待後重試（前一個測試會刻意觸發限流）。

六張截圖已產出於 `.local/ERP-S014/`（不進 Repo）。

## 本人回饋後的登入頁調整（2026-12-12）

- 示範模式時登入卡改為桌機左右兩欄（左：介紹與角色，右：表單），寬 860 以下上下排列。
- 角色卡改為單選按鈕（radiogroup），預設中性色，選取時以品牌色外框與「✓ 已選擇」標示；載入後預設選取入庫員並帶入帳密。
- 畫面不再明文顯示示範密碼；帳號清單與「複製示範密碼」收進「改用帳號密碼登入」。
- 重置提醒縮成一行提示，放在表單上方。
- 手機版隱藏卡片內說明，只在下方顯示已選角色的說明，並縮小內距；寬 390、高 844 時登入按鈕在首屏內。
- E2E 改為驗證預設選取、切換角色、畫面不含密碼明文；18 項通過。


尚未產出六張截圖；`.local/ERP-S014/驗證限制.txt` 記錄原因。新 E2E 將視窗明確設為桌機 1440 與手機 390，通過後產出 `login-桌面.png`、`login-手機.png`、`receiving-error-桌面.png`、`receiving-error-手機.png`、`orders-桌面.png`、`orders-手機.png`。

登入截圖使用攔截 `/api/demo` 的虛構角色資料並遮蔽隨機密碼；點收與列表測試使用真實 E2E 後端與專用驗收庫。重跑時於 frontend 設定本次指定的 DATABASE_URL，執行 `npm run e2e`；需先準備可用 PostgreSQL 與 Playwright 瀏覽器。不要只執行 `--list` 就視為驗收完成。

## 待本人決定／交接

- 功能無新增必要產品決策；請 Claude 於可連線本機 PostgreSQL 的環境重跑全測、E2E 與六張截圖，再交本人驗收。未完成前不合併或部署。
- Portal 全域 state.json 位於可寫範圍外；已備妥僅新增 ERP-S014 的同步腳本並申請執行，工具以 `approval request failed` 拒絕，故**未同步**。請派工者登記：五項介面與 API 分頁已實作；前端 14 項、建置、Go vet、15 操作契約及規範檢查通過；資料庫、E2E 與截圖受阻，待 Claude 驗收。不要覆蓋其他任務歷史。
- 沒有 commit、push、合併或發布；所有內容保留供 Claude 審查。

## 建議 Commit 訊息

```text
feat(ERP-S014): 改善登入引導、點收必填提示與入庫單篩選分頁

原因：首次訪客需要清楚的角色說明、可修正的登入與點收錯誤，以及能查閱全部入庫單的列表。

修改：新增示範角色卡、一鍵帶入及表單旁重置提醒，改善密碼切換與登入錯誤；點收錯誤標示並聚焦欄位；新增經驗證的 Go 查詢參數、列表篩選排序與分頁，更新 OpenAPI、手機樣式及操作文件。

測試：前端 14 項測試與建置、Go vet、15 個 API 操作契約及兩項規範檢查通過；Go 資料庫整合與 E2E 因沙箱連線受阻，六張截圖尚未產出，需於驗收環境重跑。
```
