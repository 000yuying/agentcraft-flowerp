> 本文件保留不同工作階段的歷史。正式技術方向已由人工指定；較早「尚未選型」或工具缺少敘述不代表目前狀態。最新證據以對應 ADR、鎖檔及 Portal 工程盤點的時間／SHA 為準。

# 專案進度

## ERP-S031 採購單建立與核准後端（2026-12-21）

新增採購單草稿、修改、送審、核准、退回與查詢 API、OpenAPI 及 migration。後端測試只有兩項因缺前端建置產物失敗。核准人指派、免核准規則、超額上一層、核准後在途量等待本人決定；決定前沒有帳號具核准權限。未 commit、push 或部署；Portal 全域索引待派工者同步。見 [任務紀錄](ai/ERP-S031.md)。

## ERP-S041 供應商管理後端（2026-12-21）

新增供應商查詢、重複提醒、新增、修改／停用與供應品項進價 API、OpenAPI 及 migration。後端測試只有兩項因缺前端建置產物失敗。準時到貨率缺預計到貨日資料而未實作；統編重複、停用限制等待本人決定。未 commit、push 或部署；Portal 全域索引待派工者同步。見 [任務紀錄](ai/ERP-S041.md)。

ERP-S041 審查修正（2026-12-23）：重複提醒查詢移到獨立的 `similarsuppliers` 套件，API 路徑與行為不變；後端完整測試全數通過，略過 0。


## ERP-S025 盤點（平板）後端（2026-12-22）

新增盤點單建立、逐項填數量（含「找不到這項」）、送出覆核、覆核通過／退回與查詢 API、OpenAPI 及 migration（四個新資料表，已納入示範站重置）。盤點中不回傳系統數量（盲盤），送出才快照、覆核通過才調整庫存並寫調整流水。後端測試只有兩項因缺前端建置產物失敗。覆核人指派、找不到品項如何調整、送出後庫存變動的處理等待本人決定；決定前沒有帳號具覆核權限。未 commit、push 或部署；Portal 全域索引待派工者同步。見 [任務紀錄](ai/ERP-S025.md)。

## ERP-S023 庫存總覽與補貨建議（2026-12-19）

已核對既有後端與規範，待本人確認「低於」與既有小於等於的差異，以及 pending 預計入庫量是否作為在途並扣除補貨建議。依工單要求暫停相關實作；公式提案、選項與證據見 [任務紀錄](ai/ERP-S023.md)。目前僅新增文件，沒有 API、OpenAPI 或 migration 變更。兩項工程規範檢查通過；Go 契約測試於 setup 因快取權限失敗，沙箱外重跑申請亦失敗，測試案例未執行。未 commit、push 或部署；Portal 全域索引待派工者同步。

2026-12-20 續作：本人已定案低庫存為 stock <= reorder_level、在途為 pending 預計量總和、補貨為 max(reorder_level − stock − 在途, 0)，狀態改為待 Code Review。新增認證後 GET /api/inventory-overview、低庫存篩選與分頁及 OpenAPI／測試。16 操作契約、無資料庫 HTTP 認證與輸入驗證、Go vet/build、兩項規範檢查通過；完整測試未通過，資料庫整合因連線權限未執行，首頁／照片另缺建置產物且 vue-tsc 未安裝。Portal 更新與沙箱外重跑遭自動核准拒絕，交派工者同步；未 commit、push 或部署。公式、檔案與完整限制見 [任務紀錄](ai/ERP-S023.md)。

任務：ERP-S001；日期：2026-12-05。

本階段建立獨立 Git 與私人遠端，分支使用 main、develop、feat/*、fix/*、hotfix/*。框架、產品功能、部署尚未驗收。

## Repository 初始化驗收
ERP-S001：本機與私人遠端、main／develop 已建立並核對一致。分支保護受帳號方案限制；產品功能、框架與部署不列為完成。詳細 SHA 與待辦見 docs/ai/ERP-S001.md。

## 第二階段：ERP-S002
Go 1.27.4 可執行，go test ./... 通過庫存試作；未選定 Web 框架或 PostgreSQL 整合。
需求與暫定架構、重跑方式見 [任務紀錄](ai/ERP-S002.md)。尚未完成正式產品或框架核准。

## ERP-S002 主要框架指定後的實作
Laravel Go v0.2.0、Go 1.27.4、PostgreSQL 18.3。官方 CLI 0.5.1 產生 backend 骨架；go build、官方 2 項 feature 測試、PostgreSQL 3 項 Migration、/up HTTP 200 通過。
Web 資產與容器建置待驗證；原始官方 React／TypeScript 骨架暫保留，產品前端仍優先 Vue 3／TypeScript。/api/version 回傳 0.1.0，與模組鎖定 v0.2.0 不同，不能單憑該端點判讀安裝版本。
詳細決策與限制見 [框架初始化 ADR](adr/framework-initialization.md)。先前待選型內容保留作歷史，本次指定已生效。

## STD-S004：共用品質規範引用
新增 0.2.0 待審快照、版本鎖、Agent 閱讀入口與規範一致性 CI。保留原有試作及 Git 歷史，不把引用文件等同產品架構完成；本專案尚未導入的架構／靜態／覆蓋率檢查仍標為未執行。

## STD-S005 跨專案管理盤點
共用規範採 0.2.1 待審快照，Office 顯示版本化目標、M0～M6 與任務依賴。正式後續任務已登記於本 Repo docs/ai；本輪未展開產品業務功能，未合併或部署。實際 Git／版本／此 HEAD 的 CI 以 Portal workspace-management/repository-audit.json 的盤點時間與 SHA 為準，快照不是即時連線。

## ERP-S003 需求細化（未開始產品實作）
最小入庫提案與十個正常／異常驗收情境已整理於 docs/requirements/ERP-S003-stock-in.md；單倉、整數數量、重送、權限、併發與回滾均為待確認需求。STD-S005／OFF-S005 仍待人工驗收；未修改產品程式、Migration 或正式框架。

ERP-S003 目標接續：補齊可審閱的權限、數量上限與重送保留規則建議；等待本人決定，產品程式仍未開始。

ERP-S003 已依使用者授權先行開發，人工驗收保留待辦。新增純入庫數量與庫存規則，涵蓋正常入庫、數量上下限、負庫存及 int64 溢位；8 個測試案例通過。完整 API、交易、冪等、Vue 及效能量測尚未完成。

ERP-S003 接續實作：新增商品／入庫紀錄及角色欄位 Migration，與入庫交易 Action：角色查核、同操作者冪等鍵鎖、重送比對、商品列鎖及庫存更新。Action／Migration 編譯及既有純規則測試通過；尚未執行 Migration 或 PostgreSQL 整合測試，API／Vue 未完成。
工具鏈 Go 1.27.4；沿用 /tmp/agentcraft-go-modcache 的官方 v0.2.0 文件。postman status 不受目前 CLI 支援；產品 API 契約仍待建立。新交易與 Migration 尚未提交，下一輪先做真實 PostgreSQL 測試。

## ERP-S003 資料庫及 API 驗證
入庫 Migration、交易 Action、商品與入庫 API 已實作；3 項 PostgreSQL 交易整合與 3 項 HTTP 測試通過，完整 go test ./... 通過。已驗證授權、同內容重送、不同內容衝突、小數／零識別值與寫入失敗回滾；登入／Token 簽發撤銷、真實多連線併發、Vue、E2E 與效能基準仍未完成。
本機 PostgreSQL 5440 僅作隔離測試；未將 Migration 套用到既有開發資料庫。測試重現並修正 ORM 欄位對應；錯誤回應沿用框架格式，庫存使用十進位字串避免前端精度遺失。交易期限為五秒，後續以實際量測評估。API 契約位於 docs/api/openapi.json。

## ERP-S003 本輪可操作流程
Vue 入庫、operator／viewer 登入、Token 輪替／到期／撤銷、原鍵重試與合成商品 CLI 已整合。完整 Go 測試、vet、Vue 建置、6 項真實桌面手機 E2E 及四連線 race 驗證通過；交付服務 8035 /inventory 供人工驗收，尚未核准或部署。詳細重跑與限制見 docs/ai/ERP-S003.md。

續作補上登入失效後返回登入與保留原鍵重試，8 項桌面／手機 E2E 重跑通過；完整 Go／vet／建置／四連線 race 及暫存區 Gitleaks 檢查通過。8035 本機驗收服務已啟動並確認 HTTP 200，人工驗收仍待本人操作。

## ERP-S003 效能與備份還原補強（2026-12-07）

feat/ERP-S003-perf-backup 新增可重跑的 Action 效能量測、備份／臨時庫還原與完整比對及還原後入庫驗證。效能資料量與輪數固定並保存逐筆 JSON，沒有預填數值或設定通過門檻。文件見 docs/performance/ERP-S003-baseline.md、docs/operations/backup-restore.md。

3 項 Node 反向測試、純 Go 統計測試及兩項規範引用檢查通過。釋放磁碟空間後，完整 go vet、go build、go test ./... 通過。真實 PostgreSQL 18.3 實測 1 輪：1／4／16 並行成功吞吐量 306／417／481 次／秒、0 錯誤、庫存核對一致；單筆 p50 3.14 ms，16 並行 p99 164.48 ms；冪等重送 p50 1.68 ms。備份還原完整比對、還原後入庫，以及目標庫已存在、缺少 DATABASE_URL、備份檔不存在三項反向案例通過。未設效能門檻；未合併、發布或人工驗收。

## ERP-S003 OpenAPI 契約補齊（2026-12-07）

補齊 OpenAPI 3.1 的版本及廣播授權端點、認證、請求／回應與實際錯誤；新增不依賴資料庫的正式路由雙向契約測試，6 個 JSON API 操作一致。契約／差異／篩選測試、gofmt、go vet 與兩項規範檢查通過；未跑資料庫整合測試、未提交或發布。細節見 docs/ai/ERP-S003.md 本日 OpenAPI 小節；Portal 全域索引交由派工者同步，人工驗收仍待辦。

## ERP-S004 儀表板與預計入庫／點收（2026-12-07）

feat/ERP-S004-ui-redesign 已新增供應商、儲位、預計單及逐項實收交易，保留舊 API；Vue 新增儀表板、庫存、單據、掃描點收與商品頁、深淺色 tokens 及手機導覽。可重跑示範資料新增 40 商品、5 供應商、24 儲位、120 單據；原 A／B 不變。OpenAPI 正式路由雙向比對 14 個操作通過；5 項前端純測試、型別／建置、Go vet／build、純函式測試、gofmt 與兩項規範檢查通過。

資料庫整合測試及 12 個桌面／手機 E2E 已撰寫／可載入，但本沙箱未執行。瀏覽器所需版本缺少，既有 Chrome 又於沙箱啟動中止，故沒有截圖與視覺／無障礙驗收證據。儲位容量、儲位格與分儲位庫存未做，不放假數據。尚未提交、推送、開 PR 或部署，待派工者於沙箱外重跑資料庫／E2E 與人工驗收。Portal 全域索引在可寫範圍外，交由派工者依 [ERP-S004 交接](ai/ERP-S004.md) 同步。

## ERP-S004 第二輪（2026-12-07）

保留第一輪修改，首頁改進入 Vue 登入／儀表板，未知網址提供繁中 404；新增僅非 production 啟用的離線 Swagger `/docs` 與原檔 `/docs/openapi.json`。首頁 HTTP／404、Swagger／production 與 14 操作雙向契約測試、Go vet、前端 5 項純測試／建置及規範檢查通過。新增首頁瀏覽器導向測試，共可載入 14 個桌面／手機 E2E，未實跑；資料庫、瀏覽器與人工驗收仍待沙箱外完成。Token 僅存記憶體，整頁載入需重新登入。未提交或部署，Portal 全域索引交派工者同步；完整證據見 docs/ai/ERP-S004.md 第二輪小節。

## ERP-S004 第三輪（2026-12-07）

同帳號改為多個獨立一小時 Token，資料庫僅存雜湊，登出只撤銷目前 Token；新增向前遷移並保留舊效期。前端 sessionStorage 恢復分頁登入、401 清除並提示登入過期，側欄改 100dvh sticky，登入及儀表板移除標語。7 項前端測試、型別／建置、14 操作雙向契約與登入契約、首頁／Swagger／production 404、Go vet 及規範檢查通過。完整 Go 測試的 15 項資料庫 feature 因沙箱拒絕 PostgreSQL 連線而失敗，並非自動略過；遷移、瀏覽器及人工驗收待沙箱外執行。未提交或發布；Portal 全域索引在可寫範圍外，請派工者依 docs/ai/ERP-S004.md 第三輪同步。

## ERP-S005 本機埠號設定（2026-12-08）

依已核准 STD-S008，feat/ERP-S005-local-port 從 c0ba7f1 修改後端 serve 預設、非 production APP_URL、Vite 開發入口／代理、E2E／Playwright，統一讀取 APP_PORT；預設集中管理，程序環境優先，FlowERP 不另設 API_PORT。前端 10 項測試、型別／建置、Go vet／build、新增埠號與離線契約／首頁／Swagger、14 項 E2E 載入及兩項規範檢查通過，舊埠號掃描無命中。完整 Go 測試 15 項資料庫案例因沙箱拒絕連線而失敗；預設／自訂埠實際啟動與瀏覽器驗收交沙箱外執行。未推送、合併或發布；Portal 全域索引在可寫範圍外，交派工者同步。完整指令及證據見 [ERP-S005](ai/ERP-S005.md)。

ERP-S005 提交補充：git add 因 worktree index.lock 在沙箱外而遭拒，尚未提交；修改均保留，預定提交標題 `feat(ERP-S005): 本機埠號改由環境檔設定`。

## ERP-S006 面試作品說明（2026-12-08）

根目錄 README 改為繁體中文作品介紹，核對入庫功能、交易與冪等實作、權限、OpenAPI、啟動埠號及既有測試指令；原 README 逐位元組保留於 docs/development-log.md。預留截圖路徑，未新增圖片、修改程式或設定。兩項規範檢查與 git diff --check 通過；本輪未執行產品測試、建立 commit、合併或部署。任務及交接見 [ERP-S006](ai/ERP-S006.md)。Portal 全域索引位於可寫範圍外，未同步，交由派工者依任務紀錄更新。

## ERP-S008 手機建立預計入庫單（2026-12-09）

`feat/ERP-S008-mobile-create` 修正手機建立預計入庫單無法送出：品項表格原強制 720px 寬，改為手機直向欄位並明示 submit 類型；E2E 新增原生驗證與頁寬檢查。2026-12-09 Claude 以乾淨資料庫實跑 E2E，桌面＋手機 14 項全過；前端單元測試 11 項、建置、go vet 通過。未合併。

## ERP-S009 示範帳號 seed（2026-12-09）

新增 `inventory:seed-accounts`，由 FLOWERP_DEMO_PASSWORD 建立／更新入庫員與檢視者；單一交易恢復角色與密碼，production 拒絕並檢查實際寫入資料庫。防護單元測試、缺漏密碼與正式環境拒絕測試通過；真實 PostgreSQL 重跑測試因沙箱連線遭拒未通過，沙箱外核准請求亦遭工具拒絕。README 已補本機用法；未提交、發布或人工驗收。Portal 可寫範圍外的全域索引待派工者同步，詳見 [任務紀錄](ai/ERP-S009.md)。

沙箱外補驗（2026-12-09）：`go test ./...` 通過；以本機 PostgreSQL 實跑，缺密碼拒絕、重跑冪等、production 拒絕、建立後登入回 200。已提交 80f88e4。

## ERP-S010 README 新手友善版（2026-12-11）

README 改為「使用說明（新手友善版）」，涵蓋尚未進 develop 的 ERP-S007 容器、ERP-S008 手機建單與 ERP-S009 示範帳號；以框架與專案原始碼查證成功訊息、8120 埠號、路由與權限，保留「為什麼做這個」與兩張截圖；ERP-S006 版 README 保留於開發紀錄。前端 11 通過、建置、go vet、契約測試、以專用驗收庫執行的 go test ./...、兩項規範檢查與 git diff --check 通過；暫時埠 8192 實際啟動確認成功訊息後關閉。未修改程式，未 commit 或推送。詳見 [ERP-S010](ai/ERP-S010.md)。

## ERP-S011 公開示範站與真實訪客 IP（2026-12-12）

新增 `TRUSTED_PROXIES`（框架 Middleware.Proxies）讓 Tunnel 後的登入限流依訪客 IP；`FLOWERP_DEMO_MODE` 開啟時提供 `/api/demo`、登入頁示範帳密與全頁重置提示，`inventory:demo-reset` 經三道閘門後於單一交易清空重建；登入後 POST 依真實 IP 每分鐘 60 次。go vet、以本機驗收庫執行的 go test ./...、前端 13 項測試與建置、實機重置（約 1.2 秒）與服務冒煙測試通過；E2E、映像建置與實際 Tunnel 流量未驗證。未 commit 或部署。詳見 [ERP-S011](ai/ERP-S011.md)。

## ERP-S012 示範站文案與部署狀態同步（2026-12-12）

公開示範站已上線（測試主機，經 Cloudflare Tunnel；`TRUSTED_PROXIES` 只信任 cloudflared；每小時整點由主機排程執行 `inventory:demo-reset`）。示範模式下登入頁副標改為引導使用示範帳號、「關於此示範」移除過時的「尚未部署」、兩項零庫存示範商品改為擬真名稱（DEMO-ERP-041／042）；README 的目前狀態改為已有示範站、CI/CD 尚未完成。前端 13 項、typecheck、build、go vet、go test 通過；E2E 因本機缺 Chromium 未執行。

## ERP-S013 自動建置映像與手動部署（2026-12-12）

新增 `.github/workflows/release.yml`：PR 只建置、不推送；合併到 develop／main 後建置 linux/amd64 映像推到 GHCR（標籤為短 SHA 與分支名稱），並確認以非 root 執行。部署只能由本人在 Actions 手動觸發並選擇 dev（限 develop）或 prod（限 main，正式站尚未建立），經 Cloudflare Access Service Token 以 SSH 呼叫主機的固定部署腳本，失敗自動回復。主機與 Cloudflare 的設定見 Infrastructure 部署手冊步驟 15；尚未實際執行。

## ERP-S014 介面改善第一批（2026-12-12）

`feat/ERP-S014-ux-batch1` 已實作示範登入角色卡、一鍵帶入、表單旁重置提醒、密碼顯示切換與登入錯誤分類；點收必填欄位及逐項錯誤聚焦；入庫單日期／供應商／狀態篩選、日期排序、待確認快速篩選與每頁 20 筆分頁，Go API 驗證查詢參數並同步 OpenAPI。前端 14 項測試、含 vue-tsc 的建置、Go vet、15 個 API 操作契約與兩項規範檢查通過。Go 全測及 E2E 的 PostgreSQL 連線被沙箱拒絕，沙箱外申請亦遭工具拒絕；尚無六張截圖，不能視為瀏覽器／整合驗收通過。Portal 全域進度寫入亦遭拒，待派工者同步。未 commit、push 或部署，待 Claude 審查；完整指令、檔案與建議提交訊息見 [ERP-S014](ai/ERP-S014.md)。

## ERP-S018 商品目錄改用真實商品照片（2026-12-13）

第一階段完成照片對應與顯示元件：依商品名稱對應約 30 種照片，沒有照片時沿用插圖；前端 16 項測試與型別檢查通過。照片尚未下載（Unsplash 搜尋待本人允許），目前畫面不變。詳見 [ERP-S018](ai/ERP-S018.md)。

第二階段已下載並啟用 22 種商品照片，WebP 合計 367,842 位元組；糖包與米果沿用插圖。前端 16 項測試及型別檢查通過，畫面待人工驗收。攝影者與來源見[商品照片授權紀錄](photo-credits.md)。

## ERP-S019 README 與頁尾說明同步目前狀態（2026-12-13）

README 改寫過時的部署狀態：合併到 develop／main 後自動建置映像推到 GHCR，示範站部署由本人手動觸發；「私人作品」改為「個人作品」，新增商品照片授權連結，並註明截圖早於 ERP-S017 介面改版。畫面頁尾移除「尚未部署，待人工驗收」，改為虛構示範資料說明。前端測試與建置通過；截圖未重拍，E2E 未執行。詳見 [ERP-S019](ai/ERP-S019.md)。

## ERP-S020 重拍 README 截圖（2026-12-13）

以 origin/develop 程式、本機模式與虛構示範資料重拍 README 的儀表板與點收入庫截圖（1440×900、淺色），README 移除「截圖早於改版」說明。拍攝時發現 Go 伺服器沒有提供 `/inventory/products/*.webp`（回 404），商品目錄只顯示插圖，需另開任務修正。未改產品程式。詳見 [ERP-S020](ai/ERP-S020.md)。

## ERP-S021 Go 伺服器提供商品照片（2026-12-13）

建置後由 Go 伺服器提供畫面時，`/inventory/products/*.webp` 沒有路由而一律 404，商品目錄全部退回插圖（只有 Vite 開發伺服器看得到照片）。新增 `GET /inventory/products/{photo}`：只接受小寫檔名的 WebP、只讀 `frontend/dist/products` 單一檔案、不提供目錄列表，回 `image/webp` 與一天快取。前端 `npm test` 16 項通過、typecheck 與 build 通過；`go vet` 通過，`go test ./...` 在獨立 PostgreSQL 18.3 容器通過（頂層 49 項、子測試 53 項，`TestReceiptConcurrentConnections` 因未設 `ERP_CONCURRENCY_DATABASE_URL` 跳過），含新增 2 項照片測試；兩項工程規範檢查與 `git diff --check` 通過。本機以建置模式（8127 埠、示範資料）用瀏覽器確認商品目錄顯示照片，照片回 200 `image/webp`、目錄與路徑跳脫回 404。本機 `docker build` 成功，映像內 `/app/frontend/dist/products` 有 22 張照片（測試映像已刪除）。示範站需本人合併並部署後才顯示照片。詳見 [ERP-S021](ai/ERP-S021.md)。

## ERP-S022 前端改版（2026-12-13）

依核准畫板改為工安黃 × 碳黑配色與新 Logo，導覽改 80px 碳黑窄欄；點收頁改為表頭與各列共用欄寬的單一表格，加上篩選、步進器、摘要面板與防呆（差異必選原因、超收 10% 提示、確認前摘要、防重複送出、已入庫唯讀）。API 契約與原內容重試不變。前端 typecheck、22 項單元測試、build、兩項工程規範檢查通過；以模擬 API 截圖量測四種寬度淺深色版面。E2E 已更新未執行，人工驗收待辦。詳見 [ERP-S022](ai/ERP-S022.md)。

ERP-S022 缺陷 5／6 修正（2026-12-14）：庫存表於 767px 以下改為具欄位標示的精簡卡片列並補表格角色；入庫明細失敗後結束載入，區分 404／其他錯誤並提供返回連結。
新增 inventory-detail.spec.ts，沿用既有環境變數登入；22 項前端單元測試、typecheck、兩項工程規範檢查通過，E2E 僅確認 4 項案例可載入，未實跑或驗證桌面視覺。
未操作伺服器、commit、push；Portal 全域進度依既有任務交接由派工者同步。

## ERP-S065 基礎元件與配色（2026-12-15）

`feat/ERP-S065-ui-foundation` 依 `docs/design/foundation.md` 建立 Vue／TypeScript 基礎元件（按鈕、晶片、五型標籤、輸入、表格、指標卡、側欄、頁首、雙尺寸 dialog、手機列、提示列與七種狀態頁），補齊淺深色 tokens，並提供開發模式 `/ui-kit`（導向 `/inventory/#/ui-kit`）展示。保留既有 bg／surface 名稱語意、未重排業務頁面。淺色焦點刻意沿用較高對比色，待本人決定；完整檔案與 token 值、差異、適用狀態見 [ERP-S065 交接](ai/ERP-S065.md)。

最終前端 28 項單元測試（原 22＋新增 6）、typecheck、build、兩項工程規範檢查通過；正式產物沒有展示頁 chunk／標題。Chromium 沙箱啟動權限失敗，沙箱外申請亦未成功，**尚未畫面驗收**，44px 實際量測與 dialog 鍵盤焦點待瀏覽器補驗。元件表各項均已建立；待 Code Review 與既有頁面 token 視覺回歸。Portal 全域索引在可寫範圍外，交派工者依任務文件同步。未切換分支、commit、push、merge 或部署。

ERP-S065 初驗修正（2026-12-15）：補表格卡片外框與圓角、狀態與對話框間距、側欄完整人員卡，修正輸入固定樣本作用範圍、主要按鈕 hover 與停用晶片，提示操作靠右，表格／指標改骨架。29 項前端單元測試、typecheck、build、兩項工程規範檢查通過。Chromium 啟動受限且沙箱外申請失敗，1440／390 淺深色與真實 hover／focus、鍵盤回歸尚未驗證；詳見 [初驗修正](ai/ERP-S065.md#初驗修正2026-12-15)。保留未提交內容，未切換分支、commit 或 push；Portal 索引交派工者同步。

## ERP-S066 UI 元件與圖示規範及現況盤點（2026-12-15）

AGENTS.md 新增精簡版「UI 元件與圖示規範」：引用共用工程規範 docs/design/ui-components.md（0.9.0 起）、列出本專案技術組合（Tailwind CSS + shadcn-vue／Reka UI、Lucide、自帶 Inter 與 JetBrains Mono、`--ac-*`）、過渡規則與重點摘要。新增 [UI 盤點](design/ui-inventory.md)，依含 ERP-S022 改版與 ERP-S065 基礎元件的現況程式逐項核對（頁面、自製元件、圖示、字型與設計變數、Tailwind 衝突、五批遷移建議）。只改文件，未改程式、依賴或快照；前端 29 項單元測試、typecheck、build 與兩項工程規範檢查通過。未做瀏覽器驗收；Portal 全域進度由派工者同步。詳見 [ERP-S066](ai/ERP-S066.md)。

## ERP-S067 develop 自動部署到示範站（2026-12-15）

依本人 2026-12-15 決定「develop 自動部署到測試、main 手動部署到正式」，修改 `.github/workflows/release.yml`：合併到 develop 後建置映像並自動部署到 dev（示範／測試站）；prod 仍只能從 main 由本人手動觸發，「dev 只接受 develop、prod 只接受 main」的檢查保留。README 部署說明同步更新。待審 PR。 詳見 [任務紀錄](ai/ERP-S067.md)。

ERP-S065 圖示與字型修正（2026-12-15）：基礎元件及業務頁圖示改用已安裝的 @lucide/vue 1.92.0 具名元件（1.8 筆畫），移除符號與自繪圖示，保留品牌及資料圖表。加入本地 Inter／JetBrains Mono latin 可變字型與授權，增加指標骨架上方間距，修正 dialog 初始焦點順序。31 項前端測試、typecheck、build、兩項工程規範檢查通過；瀏覽器視覺與鍵盤焦點尚未驗收。未連外、新增套件、修改後端／API、切分支、commit 或 push；Portal 索引待派工者同步。詳見 [圖示與字型修正](ai/ERP-S065.md#圖示與字型修正2026-12-15)。

## ERP-S069 Lucide 圖示與字型第三輪收尾（2026-12-16）

承接 ERP-S065，修正初驗四項：側欄依設計稿改純文字並靠左、膠囊與提示列圖示縮為 14／16px、狀態頁補圓形底、載入 spinner 加旋轉動畫並尊重減少動態設定。31 項前端測試、typecheck、build、規範檢查通過；Playwright 於 1440／390 淺深色檢視 ui-kit、登入、儀表板、點收入庫（API 為攔截假資料）。中文字型待核准套件。未 commit、push 或改後端。詳見 [ERP-S069](ai/ERP-S069.md)。

## ERP-S024 庫存總覽與補貨建議（2026-12-21）

`feat/ERP-S024-inventory-overview-frontend` 新庫存頁接 ERP-S023 分頁 API，提供安全存量含等於的篩選、待點收與後端補貨建議、勾選總量；不在前端重算規則。採購寫入沒有 API，按鈕停用且明示不建立；設計稿無資料的 KPI／倉別及採購流程待人決定。README 同步本頁搜尋與功能限制。

35 項單元測試、typecheck、build、兩項規範及差異格式檢查通過。新增桌面／手機 E2E，但 Chromium 啟動被系統拒絕，沙箱外申請亦失敗；未通過瀏覽器、截圖、實際對比／觸控與真實 API 整合驗收。未 commit、push 或部署。Portal 全域索引在可寫範圍外，請派工者同步；完整文件落差、待決與補跑見 [ERP-S024](ai/ERP-S024.md)。

## ERP-S063 前端狀態畫面（2026-12-21）

`feat/ERP-S063-state-screens-frontend` 接上庫存、商品與入庫單空狀態及列／卡片骨架，讀取失敗不再呈現成空結果；新增瀏覽器離線／重連提示，離線停用建單與確認入庫，不假造待同步筆數或自動同步。設計中的離線佇列、採購／揀貨導流欠缺支援，相關部分停止並列待本人決定。

36 項單元測試、typecheck、build、兩項規範檢查通過。新增桌面／手機淺深色 4 項瀏覽器案例可載入，但 Chromium 因 MachPort 權限中止，沙箱外申請遭工具拒絕，瀏覽器未通過；實際對比、44px、版面尺寸及人工驗收待補。只改目前工作樹，未加依賴、改後端／API、commit、push 或修改 Portal。派工者補跑指令、文件落差與待決選項見 [ERP-S063 交接](ai/ERP-S063.md)。

ERP-S063 審查修正（2026-12-23）：初始資料失敗時，只擋儀表板、商品、建立入庫單與點收入庫；庫存總覽、入庫單列表與明細照常使用。換頁後仍會阻擋缺資料的頁面並可重新載入。新增瀏覽器案例通過；完整瀏覽器測試 20 過 10 敗，失敗項目與修正前相同。詳見 [ERP-S063 交接](ai/ERP-S063.md)。

## ERP-S062 錯誤頁前端（2026-12-22～23）

新增 404、500、403、維護四態品牌錯誤頁及僅開發可用展示，接上未知網址與首次工作區讀取 403／5xx。依獨立驗收意見修正：重試成功後清除紅色提示、重試中保留錯誤頁與鍵盤焦點、維護頁可重試與返回、版面對齊設計稿（含電腦版 404 單號輸入框）、讀取 403 專用文案、移除開發備註式文案。

37 項單元測試、typecheck、build、兩項規範檢查、本工單 Playwright 18 案通過；電腦 1440／手機 390 × 淺深色截圖在 docs/images/ERP-S062/。既有 Playwright 24 案為 14 通過、10 失敗，失敗案例在未含本次修改的基準版本同樣失敗。503 是否代表維護、停用按鈕是否保留待本人決定。詳見 [ERP-S062 交接](ai/ERP-S062.md)。狀態為待審與人工驗收，非工單完成。

## ERP-S070 整合（2026-12-23）

- 整合 PR #32、#38：載入、空白、離線與錯誤畫面。

## ERP-S043 部分到貨與分批收貨後端（2026-12-23）

`feat/ERP-S043-partial-receipts` 新增 `GET`／`POST /api/receipt-orders/{id}/batches`：每批是不可修改的紀錄並有自己的冪等鍵，回傳每項預期、本批、累計已收、剩餘與單據進度（未收、部分到貨、已收完）。既有整張點收照常運作並同樣留下一批紀錄；已分批的單據不可再整張點收。已收舊單由 migration 補成第 1 批，不動庫存與流水。庫存總覽的在途改為只算尚未到貨的數量。

PostgreSQL 18.3 臨時容器上 `go test ./...`（`TZ=UTC`，含並行）頂層 64 項、子測試 76 項通過；`go vet`、`gofmt`、兩項規範檢查通過；拿掉 15 項防呆後測試皆會失敗。分批超收一律擋下、不提供剩餘結案與轉新採購單，因缺少主管核可角色與待處理區，待本人決定。未做前端、E2E 與人工驗收；未 commit、push 或部署，Portal 全域進度由派工者同步。詳見 [ERP-S043](ai/ERP-S043.md)。

## ERP-S039 職位與權限後端（2026-12-23）

`feat/ERP-S039-roles-backend` 依設計稿新增 7 個職位並保留既有兩種角色，每個 API 都要宣告權限，每次請求依資料庫現況檢查。新增查詢自己權限、職位表、成員，以及調整職位、停用帳號的 API；不能調整自己，至少保留一位管理者，每次調整留紀錄。升級不改既有帳號，也不自動產生管理者，第一位由部署者用指令建立。採購核准與盤點覆核的權限已定義，等 PR #30、#33 合併後接上。

PostgreSQL 18.3、`TZ=UTC` 下 `go test` 頂層 69 項、子測試 55 項通過且無略過，含並行；`-race`、vet、gofmt 與兩項規範檢查通過；由 develop 版資料實際升級成功。未跑瀏覽器測試與 CI，未 commit。新職位要等 ERP-S040 前端才能使用網頁。待決定事項與各 PR 接法見 [ERP-S039](ai/ERP-S039.md)。

ERP-S039 審查修正（2026-12-23）：登入改在同一交易鎖住帳號、確認啟用後才寫 Token，停用也先鎖同一帳號再撤銷，避免恢復帳號後舊登入又生效。詳見 [ERP-S039](ai/ERP-S039.md)。

## ERP-S071 整合（2026-12-23）

- 整合 PR #30、#31、#39、#40：採購單、供應商、分批收貨與職位權限。

- 狀態：自動測試通過，等待本人驗收。

## ERP-S032 採購單前端（2026-12-25）

`feat/ERP-S032-purchase-orders-frontend` 完成「缺貨 → 採購單 → 主管核准或退回 → 預計入庫單」的畫面。前端改用後端權限決定顯示內容，只查目前職位看得到的資料。順手修正 5 項原本就失敗的瀏覽器測試。自動測試通過，尚未人工驗收。詳見 [ERP-S032](ai/ERP-S032.md)。

## ERP-S049 後端：負庫存擋下（2026-12-22）

`feat/ERP-S049-negative-stock-guard` 盤點所有改動 `products.stock` 的路徑：develop 目前只有入庫（`POST /api/receipts`、`POST /api/receipt-orders/{id}/receive`）與示範資料指令，沒有任何扣庫存的 API；資料庫在建立資料表時就有 `products.stock >= 0` CHECK。本次新增共用扣庫存防線 `actions.IssueStock`（依商品 ID 順序 `for update` 鎖定、任一品項不足整張擋下、不扣任何品項）與唯讀預覽 `POST /api/stock-checks`（回每個品項帳上可用、本次數量、扣完後、`ok／low_stock／insufficient`），OpenAPI 只追加一個路徑與三個 schema。不需新 migration，示範資料重建後最低庫存為 0。

臨時 PostgreSQL 18.3 容器：`go test ./... -count=1` 除前端未建置的 `TestProductPhotosServed`、`TestHomeAndNotFound` 外通過；另建 `_concurrency` 資料庫實跑真實多連線測試（四連線搶 5 個、各扣 2 個，兩成功兩擋下、庫存停在 1），拿掉鎖定時該測試失敗。`go vet`、`gofmt -l`、兩項規範檢查通過。出貨、調撥、報廢等單據 API 尚未存在，接上防線、擋下事件寫入異常儀表板與操作紀錄、409 錯誤格式待後續工單與本人決定。未 commit、push；Portal 待派工者同步。詳見 [ERP-S049](ai/ERP-S049.md)。

## ERP-S035 退貨後端（2026-12-22）

`feat/ERP-S035-returns-backend` 新增退貨單 API：`GET /api/return-orders`、`GET /api/return-orders/{id}`、`POST /api/return-orders`（Idempotency-Key）。退供應商（可關聯原進貨單、累計退貨量不超過原點收數量）與客戶退回（依檢驗結果回儲位／轉退供應商／報廢）在同一交易內處理庫存回沖並留下每項 stock_delta／stock_after。新增 `return_orders`、`return_order_lines`，已納入示範重置。只做後端、OpenAPI 與測試；批號、客戶退回對原出貨單的數量核對、主任核可與處理進度因系統尚無對應資料或角色，列為待決定，見 [ERP-S035](ai/ERP-S035.md)。

ERP-S035 審查修正（2026-12-23）：未入帳的多送退回不再佔用已點收商品的可退數量；已入帳退貨的上限不變。多送數量沒有資料可核對，列為待人決定。詳見 [ERP-S035](ai/ERP-S035.md)。

ERP-S035 審查修正之二（2026-12-23）：原進貨單點收為品項損壞的商品沒有入帳，指定該單退回時不再扣良品庫存，但仍受點收數量限制。沒有指定原單時無法判定，列為待人決定。後端完整測試全數通過，略過 0。詳見 [ERP-S035](ai/ERP-S035.md)。

## ERP-S047 破損與報廢登記（後端）（2026-12-22）

`feat/ERP-S047-scrap-backend` 新增 `stock_scraps` 資料表與 `POST／GET /api/scraps`、`GET /api/scraps/{id}`：operator 登記時同交易扣庫存，冪等鍵重送回原單、庫存不足 409、失敗整筆回滾；列表含原因、商品、日期篩選與合計。OpenAPI 追加、示範重置納入新表。核可門檻（設計稿以成本金額 NT$2,000 判斷，但商品沒有成本欄位、也沒有主任角色）、原因分類、扣庫存時機列為待人決定，暫行為登記即扣、無核准流程。詳見 [ERP-S047](ai/ERP-S047.md)。未 commit、push 或開 PR；Portal 索引由派工者同步。

ERP-S047 審查修正（2026-12-23）：報廢單號超過六位時完整保留，不再截斷而重複。詳見 [ERP-S047](ai/ERP-S047.md)。

## ERP-S072 整合（2026-12-24）

- 整合 PR #33～#36：出庫預檢、退貨、報廢、盤點，並改用職位權限；盤點由倉管主任覆核。
- 後端頂層 143 項、子測試 100 項通過，略過 0；示範資料升級與重置通過。
- 狀態：自動測試通過，等待本人驗收。前端尚未開始。詳見 [ERP-S072](ai/ERP-S072.md)。
