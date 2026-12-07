# ERP-S003：第一條進貨入庫核心流程

目的：以 FlowERP 驗證從需求、架構、實作、測試到人工驗收的第一條完整工程流程。

修改範圍：商品與入庫最小使用情境、後端權威庫存、API 授權、交易與冪等性；Vue 只完成對應流程，不擴張採購／財務全系統。
優先級：P1；角色：Developer。
前置任務：STD-S005、OFF-S005。

驗收條件：先人工確認最小入庫需求；驗證入庫、非法數量、重送、併發及失敗回復，提供 PostgreSQL 整合測試及 PR 證據。
測試案例：正常、非法輸入、失敗回復、授權及來源缺少；依產品風險補充併發／離線案例。

執行、Commit、PR 與人工核准尚未產生者保持空白，不把角色分工當成多位真人審查。

狀態與依賴的規劃來源為 Portal workspace-management/portfolio.json；工程事實以本 Repo Commit、測試與 PR 為準。

本輪只完成最小入庫需求、冪等／併發／回滾驗收案例與設計比較提案，見 ../requirements/ERP-S003-stock-in.md。未修改後端、前端或 Migration；待前置驗收及人工確認需求。

目標接續：最小需求提案補上權限、單次 1～1,000,000 整數上限與永久保留冪等鍵的建議，均尚待本人確認。P0 前置及產品需求尚未核准，沒有開始 API、Migration 或 Vue 實作。

## 先行開發授權
使用者在詢問是否允許依目前提案先實作、人工驗收保留待辦後回覆「繼續處理」，授權先行開發。採目前提案的角色、單次數量上限及冪等保留規則；此授權不等於 Office／規範或產品已通過人工驗收，不授權合併及部署。開始實作純庫存規則，後端交易、API、Vue 與完整驗證繼續進行。

ERP-S003 接續實作：新增商品／入庫紀錄及角色欄位 Migration，與入庫交易 Action：角色查核、同操作者冪等鍵鎖、重送比對、商品列鎖及庫存更新。Action／Migration 編譯及既有純規則測試通過；尚未執行 Migration 或 PostgreSQL 整合測試，API／Vue 未完成。
工具鏈 Go 1.27.4；沿用 /tmp/agentcraft-go-modcache 的官方 v0.2.0 文件。postman status 不受目前 CLI 支援；產品 API 契約仍待建立。新交易與 Migration 尚未提交，下一輪先做真實 PostgreSQL 測試。

## ERP-S003 資料庫及 API 驗證
入庫 Migration、交易 Action、商品與入庫 API 已實作；3 項 PostgreSQL 交易整合與 3 項 HTTP 測試通過，完整 go test ./... 通過。已驗證授權、同內容重送、不同內容衝突、小數／零識別值與寫入失敗回滾；登入／Token 簽發撤銷、真實多連線併發、Vue、E2E 與效能基準仍未完成。
本機 PostgreSQL 5440 僅作隔離測試；未將 Migration 套用到既有開發資料庫。測試重現並修正 ORM 欄位對應；錯誤回應沿用框架格式，庫存使用十進位字串避免前端精度遺失。交易期限為五秒，後續以實際量測評估。API 契約位於 docs/api/openapi.json。

## 2026-12-06 核心流程接續（本輪）

分支 feat/ERP-S003-core-acceptance，起點 ca56414。沿用先前 feat/ERP-S003-stock-in-flow 未提交的登入／Token、Vue 入庫、CLI 帳號建立及 E2E 原始碼，原工作目錄未改寫；本輪補齊契約、獨立四連線測試、可重跑腳本與驗證。沒有重新初始化或更改指定框架。

交付：Vue 商品庫存與入庫表單、operator／viewer 權限、登入／輪替／登出／一小時到期、合成商品初始化；同操作者同鍵的未知結果可保留並重試。API 契約已補 POST／DELETE /api/session；Token 僅雜湊存 DB、前端不將 Token 放入持久儲存。新 Token 會撤銷舊 Token，尚不支援多裝置同時登入。

實測：完整 `go test ./...` 通過（庫存規則、入庫交易、HTTP、登入到期／輪替／登出／限流）；`go vet ./...` 通過。Vue `npm run build` 型別與正式建置通過。真實 PostgreSQL + Vue 桌面手機 E2E 共 6 項通過，涵蓋正常入庫、回應遺失後原鍵重試及 viewer 禁止入庫。

`GOMODCACHE=<本機模組快取> node scripts/test-concurrency.mjs` 讀 backend/.env 的本機 _erp_s003 設定，建立獨立 agentcraft_erp_s003_concurrency 資料庫，執行實際 Migration 與 race 測試；四個不同 PostgreSQL PID 同時進入交易，相同鍵只一筆、不同鍵正確累加，兩個案例通過。此專用測試不用 RefreshDatabase 外層交易冒充真實多連線。未提供 ERP_CONCURRENCY_DATABASE_URL 時一般 go test 會明確跳過該項，不能據一般測試宣稱併發已驗證。

本輪另以獨立 agentcraft_erp_s003_delivery DB 啟動 8035 /inventory 供本人驗收。帳密放本機忽略目錄 .local/acceptance-credentials.json，權限 0600；截圖 .local/screenshots/desktop.png、mobile.png，E2E 截圖 frontend/test-results/。不可將帳密加入 Commit。正式啟動可由本人使用上述 CLI 建立自己的帳號。

限制：目前未人工驗收、未合併發布；沒有完整採購、財務、多倉、效能基準或備份還原驗收。Postman 1.74.0 不支援 status，init --json 回報 SecItemCopyMatching failed -50，未建立雲端綁定或宣稱 Postman 跑過；HTTP 驗證保留在 tests/feature 及 E2E，契約在 docs/api/openapi.json。

本次續作重新通過完整 Go 測試、vet、Vue 型別／正式建置、規範引用、四連線 race 測試。另修正 Token 失效後仍停留操作頁的問題：現在返回登入並保留原入庫鍵，重新登入可安全完成原操作；加入真實 Token 輪替恢復案例後桌面／手機共 8 項 E2E 通過。首次新增案例受登入限流回傳 429 失敗，驗收程式改依 Retry-After 等待後重跑通過，未放寬服務限流。8035 驗收服務已啟動且 HTTP 200，帳號仍只放受忽略的本機帳密檔。Gitleaks 8.30.1 暫存區掃描及差異檢查通過；node_modules 符號連結已納入忽略規則，未提交依賴或帳密。

## 2026-12-07 效能與備份還原補強

分支 feat/ERP-S003-perf-backup，起點 92c6023。新增獨立 Go Action 量測指令與 Node 資料庫操作腳本，固定合成資料量、保存逐筆 JSON、計算百分位與成功吞吐量，於 1／4／16 並行及冪等重送後核對庫存及唯一流水。工具與實測結果見 [效能基準](../performance/ERP-S003-baseline.md)；沒有設定效能門檻。

新增 custom-format 備份、只允許另一個臨時庫的還原，以及自動建立已知資料、備份、還原、完整商品／流水比對、還原後再次 Action 入庫與清理的驗證；見 [操作文件](../operations/backup-restore.md)。根目錄重跑 `node scripts/erp-database.mjs performance` 與 `node scripts/erp-database.mjs verify`。只使用既有依賴，未下載套件。

實際通過：`node --test scripts/erp-database.test.mjs` 3 項（缺少連線、檔案不存在、還原名稱安全檢查）、Node 語法檢查、兩項規範引用檢查。Go 純統計測試使用 `go test cmd/erp-baseline/summary.go cmd/erp-baseline/summary_test.go` 通過，涵蓋百分位、最大值、吞吐量與原樣本順序。

完整 `go test ./...`、`go vet ./...`、`go build ./...` 均已執行，但編譯期間發生 no space left on device，未通過；降低 test 並行度及單獨編譯量測套件仍受磁碟空間限制。尚未跑到資料庫整合測試階段，不將其描述為已通過或已跳過。所有 Go 指令使用 backend/.cache/go-build 與既有模組快取、GOPROXY=off。派工者需先釋放空間，再重跑完整 Go test／vet／build。

沙箱無法連線 PostgreSQL，真實量測由派工者於沙箱外執行：效能 1 輪 0 錯誤（1／4／16 並行 306／417／481 次／秒，單筆 p50 3.14 ms），備份還原比對、還原後入庫與三項反向案例通過，詳見效能基準與備份還原文件。未推送、開 PR、合併或部署。依本輪只修改此 worktree 限制，Portal workspace-management 全域索引未改動，交由派工者同步本段實際結果；人工驗收仍待辦。

提交阻礙：Git worktree 索引寫入遭沙箱拒絕；申請提高權限回傳 approval request failed，尚未暫存或產生本輪 Commit。所有修改仍保留於本 worktree，需派工者完成差異審閱與本機提交。最終差異空白檢查及新增檔案的私人路徑／連線憑證模式檢查未發現問題，.cache 與 dump 忽略規則已核對。

## 2026-12-07 OpenAPI 契約補齊

於 feat/ERP-S003-perf-backup 補齊 OpenAPI 3.1.0 的 GET /api/version、各操作的認證與回應 schema，校正商品查詢不存在的入庫錯誤；補齊登入／登出內部錯誤、請求解析 400／413、登入 429 與入庫 401／403／404／409／422。新增 Web 工作階段認證的 POST /broadcasting/auth 契約：此框架端點實際回傳 JSON，因此即使不在 /api/ 仍納入；入庫 Bearer 登入不建立 Web 工作階段，非 Reverb 連線無法簽署授權。錯誤 schema 依框架 JSON 格式，廣播端點以 Accept: application/json 為準。

新增 backend/tests/feature/openapi_contract_test.go，使用 v0.2.0 正式 laraveltest.New 與 Client.Command("route:list --json") 取得應用程式實際路由；依據框架 command_test.go 的 TestRouteListFiltersAndPrintsJSON、laraveltest/command.go 與 router.go 核對，不解析原始碼，不手寫預期路由清單，也未使用 tests.New／RefreshDatabase。保留所有 /api/ 與 /broadcasting/auth 操作；排除 methods 為空、{fallback...} 及自動 HEAD／OPTIONS。規格僅讀 paths 的八種 HTTP 操作鍵，統一方法大小寫與 {id...}／{id} 後雙向比對；單元測試涵蓋缺少、多出、一致與篩選規則。

README 補上規格位置與重跑指令；engineering-standard.lock.json 僅新增頂層 api.openapi，其他欄位值未變。本 Repo 鎖定的規範快照沒有 docs/quality/api-contract.md，因此依本輪使用者提供的 STD-S006 要點執行，未修改規範快照。

實際驗證（Go 指令均於 backend/，使用 GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod）：

- `gofmt -w tests/feature/openapi_contract_test.go`：完成，無錯誤輸出。
- `go test ./tests/feature -run 'OpenAPI|Contract' -v`：通過；6 個實際 JSON API 操作一致，3 個頂層測試及差異測試的 3 個子案例通過。
- `go vet ./...`：通過，無輸出。
- 根目錄 `node scripts/check-standard.mjs`：輸出「工程規範引用 0.2.1：一致。」。
- 根目錄 `node workspace-packages/engineering-standard/scripts/check.mjs`：輸出「工程規範 0.2.1：內容與格式檢查通過。」。

本輪未執行需 PostgreSQL 的整套測試，未宣稱整合驗收通過；契約測試僅核對版本與操作集合，schema 依 handler 與框架原始碼人工核對，尚未導入完整 OpenAPI schema 驗證器。未下載套件、連網、提交、推送、開 PR、合併或發布。Portal workspace-management 不在本輪可寫範圍，由派工者同步此節及專案進度；產品人工驗收仍待辦。

派工者沙箱外技術驗收：同一組 Go 環境變數下，契約測試、`go vet ./...` 與完整 `go test ./...`（使用本專案 backend/.env 的資料庫設定）均通過。故意失敗驗證：暫時刪除規格的 GET /api/version 並加入假路徑 GET /api/fake/{id}（附 parameters 欄位），契約測試失敗並列出「實作有、規格沒有：[GET /api/version]」與「規格有、實作沒有：[GET /api/fake/{id}]」，parameters 未被誤當方法；還原規格後重跑通過。/up 為框架 HTML 健康檢查頁，不屬 JSON API，依篩選規則排除。
