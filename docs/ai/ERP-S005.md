# ERP-S005：本機埠號設定

日期：2026-12-08。分支：feat/ERP-S005-local-port；起點：ERP-S004 的 c0ba7f1。目的：依已核准 STD-S008，以本機環境檔統一設定主要入口 APP_PORT。

## 修改

- Laravel Go v0.2.0 官方 Configure 擴充點讀取 APP_PORT，作為 serve 預設；官方 --host／--port 明確覆寫仍可用。
- 環境變數優先於 backend/.env；缺檔／未設定時取集中預設。有效範圍 1～65533，保留開發入口的加二空間。
- 執行時預設值集中在 backend/localport/default.txt，Go embed 與 Node 共用；backend/.env.example 明列 8120，測試確保範例一致。實際 .env／.env.local 已忽略，未修改或提交。
- FlowERP 後端提供建置後的主要入口，只使用 APP_PORT，不另設 API_PORT。Vite 開發／預覽使用 APP_PORT + 2，API 代理指向 APP_PORT；僅監聽 127.0.0.1，CORS 只列 localhost／127.0.0.1 與開發埠。
- 非 production 的 APP_URL 由 APP_PORT 推算，避免既有環境檔的舊網址不一致；production 保留正式 APP_URL。SERVER_PORT 不再作為本專案入口。
- E2E 的啟動參數、健康檢查及 Playwright baseURL 共用設定；保留原有隔離資料庫檢查。CI 沒有寫死應用埠號，新增前端 npm test 關卡。
- 更新根目錄與後端 README、CHANGELOG、docs/progress.md；未改業務 HTTP API 契約。

## 實際驗證

Go 指令於 backend 執行，均帶 `GOCACHE=$PWD/.cache/go-build GOPROXY=off GOFLAGS=-mod=mod`，不下載相依。

| 指令 | 結果 |
| --- | --- |
| frontend：npm test | 最終 10 項通過；涵蓋既有 7 項、缺檔預設／檔案設定／環境優先／無效值、真實 Vite 與 Playwright 設定載入、範例一致性。 |
| frontend：npm run typecheck | 通過。 |
| frontend：npm run build | 通過，Vue 型別檢查及 Vite 建置成功。 |
| go vet ./... | 通過。 |
| go build -o <暫存輸出檔> . | 通過，輸出至 Repo 外暫存檔。 |
| go test ./... | 失敗：15 項資料庫 feature 因沙箱拒絕 PostgreSQL 連線（operation not permitted）；其餘套件及埠號測試通過。 |
| go test ./localport ./tests/feature -run 'LocalPort\|EnvironmentOverridesFile\|ProductionURL\|InvalidPort\|HomeAndNotFound\|OpenAPI\|Contract\|Swagger' -v | 通過：預設／自訂／環境檔／程序優先／production URL／無效埠號、首頁與 404、14 操作雙向契約與 Swagger／production 404。 |
| node frontend/node_modules/@playwright/test/cli.js test --list --config frontend/playwright.config.ts | 成功載入 14 項桌面／手機案例；僅列出，未實跑瀏覽器。 |
| node --check frontend/scripts/e2e.mjs | 通過。 |
| node scripts/check-standard.mjs | 通過。 |
| node workspace-packages/engineering-standard/scripts/check.mjs | 通過；僅證明規範一致。 |
| git diff --check | 通過。 |
| git check-ignore backend/.env frontend/.env.local | 兩者皆已忽略。 |

Swagger HTTP 測試有官方骨架 backend/public/build manifest 缺少警告，但檢查通過；產品資產仍由 frontend/dist 提供。

舊埠號掃描（包含追蹤與未追蹤的程式、設定、測試；排除文件、相依鎖檔與第三方 Swagger 資產）：

```sh
git ls-files -co --exclude-standard backend frontend scripts .github spikes | grep -vE '(package-lock.json|go.sum|resources/swagger-ui/)' | xargs grep -nE '(^|[^0-9])(4173|8000|8035|8015|8024|1423|8014|5178|8016|8011|5175|5173)([^0-9]|$)'
```

結果：沒有命中。歷史任務文件及已保存量測資料維持原始證據；文件中的預設網址已更新。

## 限制與交接

- 未執行常駐服務監聽或真實瀏覽器驗收；依派工要求，預設埠與自訂埠啟動、真實資料庫及 E2E 交派工者於沙箱外驗證。可分別使用預設 APP_PORT 與程序環境變數 APP_PORT=9230；後端預期主要入口、APP_URL、Vite 代理與 Playwright 相符，Vite 開發入口為主要入口加二。
- Portal workspace-management 位於可寫範圍外，未更新全域索引；請派工者同步此紀錄、實際提交狀態與沙箱外待驗證項目。
- 未推送、合併、開 PR 或發布；人工驗收仍待辦。

## 提交狀態

已嘗試 `git add` 本次列出的修改，Git 因主 Repository 的 worktree index.lock 位於沙箱可寫範圍外而回報 `Operation not permitted`（exit 128）。依派工指示保留全部修改，不繞過限制，未建立 commit。預定標題：`feat(ERP-S005): 本機埠號改由環境檔設定`，不加 Co-Authored-By。請派工者在可寫 Git metadata 的環境完成本機提交，不推送。
