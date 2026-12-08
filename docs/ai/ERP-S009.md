# ERP-S009：示範帳號 seed

日期：2026-12-09；分支：feat/ERP-S009-demo-accounts。使用本人指定之唯一任務編號；未提交、合併、發布或人工驗收。

新增 `inventory:seed-accounts`，僅由程序環境變數 `FLOWERP_DEMO_PASSWORD` 讀取密碼，不接受密碼參數。建立 operator@test.com（入庫員）與 viewer@test.com（檢視者），共用提供的密碼並保存框架雜湊；不在程式、文件或輸出保存固定測試密碼。

採重跑更新名稱、角色與密碼，避免既有示範帳號偏離預期；兩帳號在單一 PostgreSQL 交易中 upsert，不改庫存或其他帳號。既有登入 Token 仍依原規則到期，本指令不撤銷 Token。

APP_ENV=production（框架設定或程序環境）一律拒絕；檢查預設命名連線及 WriteURL，僅允許 localhost／loopback，或資料庫名稱以底線／連字號分段包含 demo、test、testing、e2e。拒絕不完整 URL 與 sslmode 以外查詢參數，防止參數改寫目標。不得用於正式資料庫。

## 驗證

- `GOCACHE=$PWD/.cache/go-build GOPROXY=off go test ./commands ./tests/feature -run 'DemoAccounts|DemoDatabase' -count=1`（backend）：防護單元測試、缺漏密碼與 production 拒絕測試通過。重跑更新測試需真實資料庫，未設定 DATABASE_URL 時明確失敗。
- 指定本機 PostgreSQL 5440 重跑，隔離庫 postgres_test_1 連線遭沙箱拒絕；提出沙箱外測試的核准請求亦遭工具拒絕（approval request failed）。沒有帳號寫入成功證據，待可連線環境執行相同測試；測試密碼使用 crypto/rand 動態產生。
- 兩項規範引用檢查、git diff --check 通過。`go vet ./commands ./tests/feature` 通過；篩選 `DemoDatabase|DemoAccountsMissing|DemoAccountsProduction` 的測試重跑通過。未執行完整 Go 測試。

## Portal 全域進度交接

Portal workspace-management 在本工作目錄可寫範圍外；本輪未寫入。state.json 尚無 ERP-S009；請派工者新增該任務索引，摘要為「示範帳號 CLI、環境防護與測試已實作；離線測試通過，真實資料庫重跑測試受沙箱限制，未提交或驗收」。權威任務紀錄為本文件；不可將資料庫測試列為通過。

建議 Commit：`feat(ERP-S009): 新增受環境保護的示範帳號 seed`
