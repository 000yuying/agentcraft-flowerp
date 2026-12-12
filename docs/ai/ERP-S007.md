# ERP-S007：正式環境容器化

日期：2026-12-08。分支 feat/ERP-S007-docker，接在 feat/ERP-S006-readme 之後。依 Infrastructure INFRA-S006 部署規劃（Vultr＋Docker＋共用 PostgreSQL 18＋Cloudflare Tunnel）的階段 1。

## 產出

- `Dockerfile`：Node 22 建置前端 → Go 1.27 靜態編譯 → Alpine 執行映像，非 root（uid 10001），`serve --host 0.0.0.0`，以 `/up` 健康檢查。
- `.dockerignore`：排除 Git、node_modules、環境檔、測試產物、本機資料。
- `deploy/compose.yaml`、`deploy/.env.example`：本機驗證用 PostgreSQL 18（volume 掛 `/var/lib/postgresql`、不發布埠）、一次性 migrate、app 只綁 127.0.0.1；所有祕密由 `deploy/.env` 提供且已列入 .gitignore。
- `docs/deployment/docker.md`：映像結構、環境變數、驗證步驟、正式環境限制與實際驗證紀錄；README 加入連結。

## 協作紀錄

Codex 完成主要檔案後因用量上限中斷（未執行既有測試）；Claude 在沙箱外完成建置與容器驗證、補上紀錄與連結。未修改產品程式碼與 CI。

## 驗證

見 docs/deployment/docker.md「沙箱外實際驗證」。尚未做：伺服器共用 PostgreSQL 版本的 compose（改用 GHCR 映像、移除本機 postgres）、CI 建置推送、HTTPS 下 Cookie 行為。
