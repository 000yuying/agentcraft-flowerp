# ERP-S011：公開示範站（每小時重置）與 Tunnel 後的真實訪客 IP

日期：2026-12-12；分支：feat/ERP-S011-public-demo（基於 ERP-S010，含尚未合併的 ERP-S007～S010）。任務編號由本人派工指定。開工時工作目錄乾淨；未 commit、push、合併或部署，未操作任何主機或 Cloudflare。

## 背景

測試主機路徑為 Cloudflare → Cloudflare Tunnel（cloudflared 容器）→ Docker 內部網路 → FlowERP（APP_ENV=production、不發布埠）→ 共用 PostgreSQL。本人決定做成公開示範站：登入頁公開 operator@test.com（入庫員）與 viewer@test.com（檢視者）的帳密，資料每小時重置。

要解決兩件事：一、框架預設不信任 proxy，所有請求看起來都來自 cloudflared，登入每分鐘 5 次變成全站共用；二、示範站需要可排程、可安全重置的指令與前端提示。

## 變更

- **TRUSTED_PROXIES**（`backend/bootstrap/app.go`）：在 `Configure` 讀取逗號分隔 IP／CIDR，經區域變數傳到 `Middleware.Proxies`（框架保證 Configure 先執行；不用套件層級變數，平行測試不互相影響）。未設定＝不信任任何 proxy（維持原狀）；無效值或 `*` 記為環境錯誤，應用程式拒絕啟動。
- **示範設定**（`backend/services/services.go`）：`FLOWERP_DEMO_MODE`（預設 false）、`FLOWERP_DEMO_PASSWORD`、`FLOWERP_DEMO_RESET_MINUTES`（預設 60，1～1440，只用於顯示）；空字串視同未設定。示範帳號清單與密碼規則集中於此，供指令與 API 共用。
- **`inventory:demo-reset`**（`backend/commands/inventory_demo_reset.go`）：非互動。閘門三項皆須成立：示範模式開啟、實際寫入資料庫名稱含獨立 `demo` 段落（沿用既有 URL 嚴格解析：僅允許 sslmode 參數、WriteURL 優先）、密碼合格。通過後先雜湊密碼，再於單一交易內：advisory lock → `LOCK TABLE … IN EXCLUSIVE MODE` → 依外鍵順序刪除業務表、users、api_tokens 與 Session 表 → `SeedDemo` → 建立兩個示範帳號 → 輸出一行結果。任何一步失敗整筆回滾。
- **seed 防護調整**（`backend/commands/inventory_accounts.go`）：原「production 一律拒絕」改為「production 且未開示範模式時拒絕」；production＋示範模式時資料庫名稱必須含 `demo` 段落（不接受本機例外與 test 段落）。未開示範模式時規則與 ERP-S009 相同。`inventory:seed-demo` 原本就沒有環境防護，本輪未變更。
- **GET /api/demo**（`backend/handlers/demo/demo.go`）：示範模式開啟回傳 demo、reset_minutes、兩組帳號（email、role、label）與密碼（密碼不合格時為 null），`Cache-Control: no-store`；關閉時一律 404。
- **寫入每 IP 限流**（`backend/routes/api.go`）：三個需登入的 POST（`/api/receipts`、`/api/receipt-orders`、`/api/receipt-orders/{id}/receive`）在 `auth.Via` 後加上 `ThrottlePerMinute(60).WithBucket("inventory-writes").WithKey("ip:"+r.IP())`；`r.IP()` 是框架依受信任 proxy 解析後的訪客 IP。
- **前端**（`frontend/src/lib/demo.ts`、`App.vue`、`style.css`）：啟動時查詢 `/api/demo`，失敗或 404 一律視為非示範站。示範模式時所有頁面頂端顯示「這是示範環境，資料每 N 分鐘重置；請勿輸入真實資料。」；登入頁列出兩組帳號與共用密碼，按「帶入」填好帳密。沿用既有 notice／warning／info 樣式。
- **OpenAPI**：新增 `/api/demo`，三個 POST 補 429。
- **Compose／範本**：`deploy/compose.yaml` 傳遞四個新變數（預設空或 false），註解補上 demo-reset 呼叫方式；`deploy/.env.example` 補上說明。未改 Dockerfile。
- **文件**：README 新增「公開示範模式」一節並更新 seed 拒絕條件與設計重點；`docs/deployment/docker.md` 補環境變數表與 ERP-S011 一節。

## 框架與 Cloudflare 查證

- 框架 `web/proxy.go`：直接連線者不在清單內時刪除所有 X-Forwarded-*；受信任時把所有 X-Forwarded-For 標頭依序合併，由右往左取第一個不受信任位址，全部受信任時取最左。`*` 只信任直接連線者。`middleware/throttle.go`：已登入者依 user ID 計數，`By`（WithKey）優先於 user。
- Cloudflare 官方 HTTP 標頭文件：原本無 X-Forwarded-For 時值等於 CF-Connecting-IP；原本已有時把連線到 Cloudflare 的 IP 附加在最後。
- cloudflared master 分支 `proxy/proxy.go`、`ingress/origin_proxy.go`、`connection/header.go` 未設定 X-Forwarded-For，推論原樣轉送。**未以實際流量驗證，也未核對主機上的 cloudflared 版本。**
- 結論：應用程式收到 `X-Forwarded-For: <訪客自帶值…>, <訪客真實 IP>`，取最右側非受信任位址即真實 IP，偽造左側無效。建議 `TRUSTED_PROXIES` 填 cloudflared 所在 Docker 網路子網段（或固定的 cloudflared 容器 IP）。

## 使用者管理功能檢查

搜尋 `routes/web.go`、`routes/api.go`、handlers 與 actions：沒有修改密碼、建立或停用使用者的網頁或 API。帳號只能由 CLI（inventory:create-user、seed-accounts、demo-reset）建立，因此不需要額外擋示範帳號。

## 驗證（2026-12-12 實際執行）

- `go vet ./...`（backend）：通過。
- `go test ./... -count=1`（backend，`DATABASE_URL` 指向本機 5440 專用驗收庫 flowerp_e2e）：全部套件 ok。新增 demo-reset 測試另建框架測試副本 flowerp_e2e_demo_test_1（名稱需含 demo 段落）。前端 dist 未建置時 `TestHomeAndNotFound` 會失敗，建置後重跑通過。
- 新增測試：受信任 peer 的 X-Forwarded-For 被採用且兩個訪客分別計數、偽造左側位址無效；未設定或不在清單的 peer 送來的標頭被忽略；/api/demo 關閉 404 且不含密碼、開啟回傳帳號與自訂間隔、密碼不合格為 null；共用帳號下兩個訪客 IP 的寫入各自 60 次；demo-reset 清除訪客資料、重跑兩次結果一致、帳號可登入；三種閘門拒絕；TRUSTED_PROXIES 與示範設定解析。
- 反向檢查：暫時把 `m.Proxies` 改為 nil，`TestTrustedProxyForwardedForCountsEachVisitor` 以 429 失敗，確認測試能抓到回歸；已還原。
- 實機指令（暫用庫 flowerp_s011_demo，APP_ENV=production，隨機 APP_KEY 與密碼僅存在程序環境）：migrate 7 個；未開示範模式 demo-reset 與 seed-accounts 皆以 exit 1 拒絕並說明原因；開啟後 demo-reset 連跑兩次成功，耗時 1.2／1.3 秒，結果 users 3、products 42、receipt_orders 120、api_tokens 0、migrations 7。測完刪除暫用庫。
- 實機服務（暫用埠 8193、APP_ENV=local、TRUSTED_PROXIES=127.0.0.1）：/api/demo 回帳號與密碼；同一 X-Forwarded-For 第 6 次登入 429、另一個 X-Forwarded-For 仍 422；示範帳號登入 200；首頁 200；關閉示範模式後 /api/demo 404 且不含密碼。已關閉服務。
- `npm test --prefix frontend`：13 通過、0 失敗。`npm run typecheck`、`npm run build`：通過。
- `docker compose … config --quiet`（以暫存假值環境檔）：通過；未建置映像。
- 兩項規範檢查與 `git diff --check`：見下方交接。
- 未執行：E2E（Playwright）、Docker 映像建置、遠端 CI、實際 Cloudflare Tunnel 流量。

## 待本人決定

1. TRUSTED_PROXIES 實際值：web_net 子網段或固定 cloudflared IP（同網路其他容器可偽造標頭）。
2. 本實作拒絕 `TRUSTED_PROXIES=*`；若希望允許框架的「只信任直接連線者」模式，需調整。
3. 寫入每 IP 每分鐘 60 次為固定常數；是否要可設定或調整數值。
4. `inventory:seed-demo` 原本沒有任何環境防護（正式庫也可執行，只需互動確認或 --yes），本輪依「未開示範模式時防護不變」未加；是否另開任務補上。
5. 示範密碼會公開在登入頁與 /api/demo，任何人都能以入庫員身分建單／點收；資料靠每小時重置恢復。
6. README「目前狀態與限制」仍寫尚未部署，與已部署測試主機的現況不符，本輪未改。

## Portal 全域進度交接

Portal workspace-management 在本工作目錄可寫範圍外，本輪未寫入；請派工者新增 ERP-S011 索引，摘要：「TRUSTED_PROXIES、示範模式、inventory:demo-reset、/api/demo、寫入每 IP 限流與前端提示已實作；Go 全測（本機驗收庫）、前端測試建置與實機指令驗證通過；未 commit、未部署」。

建議 Commit：`feat(ERP-S011): 公開示範模式與 Tunnel 後的真實訪客 IP`
