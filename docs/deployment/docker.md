# ERP-S007：Docker 正式設定

本任務提供可供驗證的容器設定，尚未實際建置映像或部署。既有本機開發方式不變。

## 映像結構

根目錄 Dockerfile 先用 Node 22 執行 `npm ci`、`npm run build`，再用與 backend/go.mod 的 Go 1.27 對齊之建置映像，以 `CGO_ENABLED=0` 建置靜態執行檔。最終 Alpine 僅加入執行檔與 Vue 產物，沒有 Go、Node、原始碼或環境檔。選 Alpine 是為了使用內建 shell／wget 檢查健康，避免額外撰寫健康檢查程式；代價是比 distroless 多出 shell 與基礎工具。

以 UID／GID 10001 執行，工作目錄 `/app/backend`，前端放在 `/app/frontend/dist`，對應 `handlers/inventory/ui.go` 的相對路徑。Migration、schema 與框架 views 已由 Go 程式嵌入。

映像預設 command 是 `serve --host 0.0.0.0`。框架 v0.2.0 的 `--host`／`--port` 可覆寫 server 設定；本專案 localport.Configure 以 APP_PORT 覆寫框架 SERVER_PORT，預設 8120，因此不另外傳 `--port`。EXPOSE 只是預設埠的中繼資料，自訂 APP_PORT 仍由 Compose 同步容器與主機埠。

## 環境變數

複製 `deploy/.env.example` 為 `deploy/.env`，建議 `chmod 600 deploy/.env`。所有下列值皆由該檔設定，範本不含憑證；Compose 的環境變數替換會優先使用 shell，執行前請清除同名 shell 變數，避免誤用其他環境設定。不要公開 `docker compose config` 的展開內容。

| 名稱 | 用途 |
| --- | --- |
| APP_PORT | 容器監聽及主機 loopback 發布埠，預設 8120 |
| APP_URL | 本機驗證網址或正式 HTTPS 網址；production 的允許 Host 依此限制 |
| APP_KEY | Cookie／加密金鑰；以 `base64:` 接上 `openssl rand -base64 32` 的輸出，保持固定並安全備份 |
| POSTGRES_DB | 本機專用資料庫名稱 |
| POSTGRES_USER | 本機 PostgreSQL 初始化帳號，勿用於全機共用資料庫的應用權限設計 |
| POSTGRES_PASSWORD | 以 `openssl rand -hex 32` 產生的本機資料庫密碼 |
| DATABASE_URL | PostgreSQL URI，主機為 postgres、埠為 5432；帳號／密碼／庫名須與初始化值一致，特殊字元須 URL 編碼 |
| TRUSTED_PROXIES | 選填。受信任反向代理的 IP 或 CIDR，逗號分隔；空白＝不信任任何 proxy（預設）。不接受 `*` 與無效值（啟動失敗） |
| FLOWERP_DEMO_MODE | 選填，預設 false。設為 true 才成為公開示範站 |
| FLOWERP_DEMO_PASSWORD | 示範帳號共用密碼（至少 12 字元）；示範模式會公開顯示 |
| FLOWERP_DEMO_RESET_MINUTES | 選填，預設 60（1～1440）；只用於畫面顯示 |

Compose 固定 `APP_ENV=production`、`APP_DEBUG=false`、`SESSION_SECURE_COOKIE=true`、`SESSION_SAME_SITE=lax`、`LOG_CHANNEL=stderr`。production 不會自動關閉 APP_DEBUG，因此必須明確保持 false。

## 本機驗證（由沙箱外執行）

以下皆從 Repo 根目錄執行，需 Docker Engine 與支援 depends_on 完成條件的 Docker Compose v2。先填好環境檔，本機 APP_URL 使用 `http://127.0.0.1:8120`；若自訂 APP_PORT，請同步 APP_URL 與以下檢查網址。

```sh
cp deploy/.env.example deploy/.env
chmod 600 deploy/.env
# 編輯環境檔並產生金鑰／密碼後執行：
docker compose --env-file deploy/.env -f deploy/compose.yaml build
docker compose --env-file deploy/.env -f deploy/compose.yaml up -d postgres
docker compose --env-file deploy/.env -f deploy/compose.yaml run --rm migrate
docker compose --env-file deploy/.env -f deploy/compose.yaml up -d app
docker compose --env-file deploy/.env -f deploy/compose.yaml ps -a
docker compose --env-file deploy/.env -f deploy/compose.yaml logs migrate app
curl --fail http://127.0.0.1:8120/up
curl --fail http://127.0.0.1:8120/
curl -i http://127.0.0.1:8120/docs
```

`up -d app` 也會先啟動 postgres，等健康後執行一次性 `migrate --force`，成功才啟動 app；前面的 run 是獨立驗證遷移，重跑已套用的遷移不應重建資料。檢查 migrate 結束碼為 0、app 為 healthy、首頁及 JS／CSS 可載入、`/docs` 與 `/docs/openapi.json` 為 404。同一映像可直接換 command 執行遷移，不需要第二個執行檔。更新版本前先備份，再重建 migrate 服務確保新映像的遷移有執行。

沒有預設帳密；互動建立自己的帳號。第一位能管理成員的人請選 admin 或 manager；升級不會自動產生管理者：

```sh
docker compose --env-file deploy/.env -f deploy/compose.yaml run --rm app inventory:create-user
# 僅專用示範資料庫可手動執行一次，需互動確認；不會自動 seed：
docker compose --env-file deploy/.env -f deploy/compose.yaml run --rm app inventory:seed-demo
```

停止與保留資料：

```sh
docker compose --env-file deploy/.env -f deploy/compose.yaml down
```

僅清除可丟棄的本機驗證庫時使用以下指令，會刪除資料 volume：

```sh
docker compose --env-file deploy/.env -f deploy/compose.yaml down --volumes
```

## 正式設定核對與限制

- `/up` 是既有框架健康端點，不驗證 PostgreSQL 查詢、Migration 版本或靜態資源完整性，不能視為完整業務就緒檢查。健康檢查不含密碼。
- `routes/web.go` 在 production 不註冊 Swagger 頁、規格與資產路由。框架錯誤詳細頁依 APP_DEBUG 決定；false 隱藏堆疊，但伺服器 stderr 日誌仍須管控存取。
- 登入使用隨機 32 bytes Bearer Token、資料庫僅存 SHA-256 雜湊、一小時到期，登出只撤銷目前 Token。前端 sessionStorage 仍可被同源 JavaScript 讀取，需防範 XSS；本任務未更動認證流程。
- 框架 Session Cookie 為 HttpOnly，Compose 強制 Secure、SameSite=Lax。正式入口必須 HTTPS；本機 HTTP 驗證不等於 Cookie HTTPS 行為驗證，現有產品登入使用 Bearer Token。
- PostgreSQL 18 的 volume 掛在 `/var/lib/postgresql`，不發布資料庫埠。初始化環境值只對空 volume 生效，改密碼不會自動變更既有資料庫帳密。
- 此 Compose 的 postgres 為本機驗證庫，POSTGRES_USER 是初始化管理帳號。正式全機共用 PostgreSQL 必須由管理者預先建立 FlowERP 專用資料庫與最低必要權限帳號；改為共用網路及 DATABASE_URL、移除本機 postgres 服務與其依賴。不可讓每個專案再啟動一個 PostgreSQL。
- 伺服器範本需把 app／migrate 的 build 改為私人 GHCR 相同且固定版本的 image，伺服器只 pull；本任務未新增 CI、推送映像或操作主機。cloudflared 另行管理，加入可連到 app 的 Docker 網路，origin 指向 app 的 HTTP 容器埠，保留對外 Host 與 APP_URL 一致；主機無須開放 80／443。
- 目前映像未包含非 production Swagger 靜態文件，也不支援一般本機檔案上傳持久化或背景 queue worker。映像標籤尚未固定 digest，實際建置與容器驗證見下方紀錄。

## 沙箱外實際驗證（2026-12-08）

由 Claude 在本機 Docker 執行，暫用埠 8129 與隨機產生的一次性密碼，驗證後以 `down --volumes` 清除：

| 項目 | 結果 |
| --- | --- |
| `docker build` | 成功，最終映像 42.5MB |
| migrate 一次性服務 | 7 個 Migration 執行完成後正常結束，app 於其成功後才啟動 |
| `/up` 健康端點 | 200；容器健康狀態轉為 healthy |
| `/`、`/inventory` 前端頁面 | 200（前端產物位置正確） |
| `/docs` Swagger | 404（production 已停用） |
| `POST /api/session` 錯誤帳密 | 401（應用程式可查詢資料庫） |
| 執行身分 | uid 10001（非 root） |
| PostgreSQL | healthy，未對外發布埠 |

## ERP-S011：Tunnel 後的真實訪客 IP 與公開示範模式

### TRUSTED_PROXIES

框架 go.laravel.com v0.2.0 預設不信任任何 proxy，並刪除所有 X-Forwarded-* 標頭；經 Cloudflare Tunnel 時每個請求的來源 IP 都是 cloudflared 容器，登入每分鐘 5 次的限制會變成全站共用。設定 `TRUSTED_PROXIES` 後，`bootstrap/app.go` 把它交給框架的 `Middleware.Proxies`。

框架解析方式（`web/proxy.go`）：

- 只有直接連線者（RemoteAddr）落在清單內，才讀 X-Forwarded-For／Proto／Host；否則全部刪除，訪客自己送的標頭無效。
- X-Forwarded-For 由右往左找第一個**不在清單內**的位址當訪客 IP；全部都受信任時取最左邊。
- 多個 X-Forwarded-For 標頭會依序合併後再解析。

Cloudflare → cloudflared → FlowERP 的路徑：

- Cloudflare 官方文件（developers.cloudflare.com/fundamentals/reference/http-headers/）：請求原本沒有 X-Forwarded-For 時，值與 CF-Connecting-IP 相同（即訪客 IP）；原本已有時，Cloudflare 把連線到 Cloudflare 的 IP **附加在最後**。
- cloudflared 原始碼（master 分支的 proxy/proxy.go、ingress/origin_proxy.go）沒有設定或改寫 X-Forwarded-For，推論為原樣轉送；**這點只讀了原始碼，未以實際封包驗證**，也未核對主機上使用的 cloudflared 版本。
- 因此應用程式看到的是 `X-Forwarded-For: <訪客自帶的值…>, <訪客真實 IP>`，直接連線者是 cloudflared 容器。框架取最右側非受信任位址＝訪客真實 IP；訪客自行偽造的左側位址不會被採用。

建議值：填 cloudflared 所在 Docker 網路（例如 web_net）的子網段，以 `docker network inspect <網路名稱>` 查詢實際值，填成 `TRUSTED_PROXIES=<web_net 子網段>`。不確定子網時可暫用 Docker 預設位址池 `172.16.0.0/12`，但同網路的其他容器也能偽造標頭，較嚴謹的做法是固定 cloudflared 的容器 IP 並只填該位址。不要填 Cloudflare 的公開 IP 範圍：經 Tunnel 時 Cloudflare 不是直接連線者。

### 公開示範模式

設定方式與會被擋下的情況見 README「公開示範模式」。部署重點：

- `DATABASE_URL` 的資料庫名稱須含獨立 `demo` 分段（例如 `<專案>_demo`），否則 `inventory:demo-reset` 拒絕執行。
- 主機排程（systemd timer 等，由基礎設施另行設定）呼叫：`docker compose --env-file deploy/.env -f deploy/compose.yaml run --rm app inventory:demo-reset`；成功輸出一行「示範資料已重置：…，耗時 … 秒。」並以 0 結束，失敗以非零結束且資料維持原狀。
- 重置在單一交易內：先取得 advisory lock 防止重複執行，以 EXCLUSIVE 鎖住相關資料表（擋寫入、不擋一般查詢），刪除 api_tokens、stock_receipts、receipt_order_lines、receipt_orders、products、storage_locations、suppliers、users 與 Session 資料表，再放入示範資料與兩個示範帳號。不動 migrations、cache、jobs。
- 本機實測（PostgreSQL 18.3、production 設定）：每次約 1.2～1.3 秒。
- 登入後的 POST 寫入（建單、點收、舊版入庫）依解析後的訪客 IP 每分鐘 60 次，與帳號無關；需搭配正確的 TRUSTED_PROXIES，否則所有訪客仍共用 cloudflared 的額度。
