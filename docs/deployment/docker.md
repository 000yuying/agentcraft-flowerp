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

沒有預設帳密；互動建立自己的 operator／viewer 帳號：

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
