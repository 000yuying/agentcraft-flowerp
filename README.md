# FlowERP 倉儲入庫管理 使用說明

FlowERP 是一個倉儲入庫管理系統，給中小型倉庫的入庫人員與管理者使用；可以在自己的電腦上執行，也已部署成公開示範站（使用虛構資料，每小時重置）。

它可以幫你：

- 先建立「預計入庫單」，記下供應商預計送來哪些商品、各幾件。
- 貨到時用單號（手動輸入或掃描槍）找出單據，逐項核對實際收到的數量與品況。
- 依「實際點收」的結果增加庫存，而不是照預計數量入帳。
- 在儀表板查看低庫存商品、今日入庫量、待點收單據與近 30 天入庫趨勢。
- 讓入庫員負責建單與點收、讓檢視者只能查詢。

> **重要原則：** FlowERP 以「實際收到多少、品況如何」作為入帳依據；商品本身損壞的數量**不會**加入可用庫存。
> 點收確認後就**不能**修改原單；網路不穩重複送出時，系統**不會**重複增加庫存。
> 它目前只處理採購與入庫流程，**不是**完整的 ERP（整合採購、銷售、會計的企業管理系統）；線上只有示範站，沒有正式營運環境。

---

## 為什麼做這個

供應商說好送 100 箱，到貨時卻只有 96 箱，其中 2 箱外箱還壓壞了。
如果照單直接入帳，帳上會多出 4 箱，等到盤點才發現對不起來。
現場網路不穩時，按了「確認入庫」沒反應、再按一次，同一批貨還可能被算兩次。
FlowERP 讓入庫人員逐項填實收數量與品況再入帳，並辨認重複送出的請求，讓帳上庫存跟倉庫裡一致。

---

## 畫面

![營運儀表板](docs/images/dashboard.png)
![點收入庫](docs/images/receiving.png)

---

## 一、第一次啟動要怎麼設定？

開始前，請先確認電腦已經裝好：

| 工具 | 用途 |
| --- | --- |
| Go 1.27.4 | 執行後端程式（網站伺服器與指令） |
| Node.js 22 與 npm | 安裝並建置前端畫面 |
| PostgreSQL | 資料庫，存放商品、單據、庫存與帳號；請建立一個**專用的開發資料庫** |
| Git | 取得與管理程式碼 |
| Docker（選用） | 只有要用容器方式執行時才需要，見本章最後 |

以下指令從 FlowERP 資料夾（Repo 根目錄，也就是專案程式資料夾的最上層）開始執行。

### 1. 建立設定檔

```sh
cp backend/.env.example backend/.env
```

接著打開 `backend/.env`，把 `DATABASE_URL`（資料庫連線網址）改成指向你自己的開發資料庫。
這個指令成功時不會顯示任何訊息。
**請一定要建立這個設定檔：** 它把執行模式設為本機開發（`APP_ENV=local`），少了它，網站會用正式環境的規則運作，在本機打不開頁面。

### 2. 安裝套件並建置前端畫面

```sh
npm ci --prefix frontend
npm run build --prefix frontend
cd backend
go mod download
```

- 安裝套件時看到 `added ... packages`，而且沒有 `npm error`，就代表成功。
- 建置畫面最後看到 `✓ built in ...`，就代表畫面已經產生。
- `go mod download` 成功時不會顯示任何訊息。

### 3. 產生金鑰並建立資料表

以下在 `backend` 資料夾執行：

```sh
go run . key:generate
go run . migrate
```

- 產生金鑰看到 `Application key set.` 就代表成功；金鑰會寫進 `backend/.env`。
- 建立資料表（migrate，依序套用資料表結構更新）看到 `... migrations ran.` 就代表成功；已經建過時會顯示 `No pending migrations found.`。

### 4. 建立你自己的登入帳號

系統沒有預設帳號密碼，請自己建立：

```sh
go run . inventory:create-user
```

依序輸入電子郵件、職位和兩次密碼：

- 職位輸入 `operator`（入庫員，可以建單與點收）或 `viewer`（檢視者，只能查詢）。
- 要能調整其他人的職位，先用同一個指令建立第一位 `admin`（系統管理員）或 `manager`（倉管主任）；系統不會自動把既有帳號變成管理者。其餘職位代碼見 [職位與權限](docs/ai/ERP-S039.md)。
- 目前網頁只支援 `operator` 和 `viewer`，其他職位要等 ERP-S040 前端完成，現在只能透過 API 使用。
- 密碼至少 12 個字元、最多 72 位元組，輸入時畫面不會顯示。

看到 `帳號已建立；請在入庫畫面登入。` 就代表成功；同一個電子郵件已經存在時會被拒絕，不會覆蓋原本的密碼或權限。
**千萬不要把密碼交給 AI Agent（會自己寫程式的 AI 助手），也不要把 `backend/.env` 推上 Git。**

### 5.（選用）放入示範資料與示範帳號

只在**專用的示範或測試資料庫**這樣做，不要用在需要保留的資料上。

```sh
go run . inventory:seed-demo
```

系統會先問你是否確定，回答確定後看到 `示範商品已備妥；既有商品庫存未重設。` 就代表完成。
它會加入虛構的商品、供應商、儲位與單據，不會清掉原本的庫存。

要建立固定的示範帳號，先在終端機設定環境變數 `FLOWERP_DEMO_PASSWORD`（至少 12 個字元），再執行：

```sh
go run . inventory:seed-accounts
```

看到 9 個職位的示範帳號（`<職位代碼>@test.com`，例如 `operator@test.com（入庫員）`）與 `已備妥；既有職位與密碼已更新。` 就代表成功。
密碼只能用環境變數提供，不接受寫在指令後面；重跑會把這些帳號的職位與密碼更新成目前設定的值，停用中的也會恢復。

**系統會擋下的情況：**

- 沒有設定 `FLOWERP_DEMO_PASSWORD`，或密碼太短。
- 正式環境（`APP_ENV=production`）且沒有開啟公開示範模式；開啟時資料庫名稱必須含 `demo` 分段，見下方「公開示範模式」。
- 資料庫不在本機，而且名稱裡也沒有 `demo`、`test`、`testing`、`e2e` 這類分段（例如 `flowerp_demo`）。

### 6. 啟動網站

在 `backend` 資料夾執行：

```sh
go run . serve --host 127.0.0.1
```

看到 ``Server running at `http://127.0.0.1:8120`. Press Ctrl+C to stop.``，就代表網站已經啟動。
打開瀏覽器連到 <http://127.0.0.1:8120/>，會看到登入頁；登入後進入儀表板。
要關閉網站時，在終端機按 `Ctrl+C`。

### 本機設定

- **只允許本機連線：** 本機開發模式只在 `127.0.0.1`（你自己的電腦）上開啟。
- **換埠號：** 埠號是網址冒號後面的數字，預設是 `8120`。要換的話改 `backend/.env` 的 `APP_PORT`，再重新啟動；在終端機直接指定的環境變數會優先於設定檔。
- **一邊改畫面一邊看結果：** 另開一個終端機，在 `frontend` 資料夾執行 `npm run dev`，打開 <http://127.0.0.1:8122/inventory/>。這個開發畫面的埠號固定是 `APP_PORT` 加 2，資料會轉給 `APP_PORT` 上的後端，所以後端也要同時開著。

### 公開示範模式（選用）

公開示範站讓任何人不用申請帳號就能試用：登入頁直接列出兩組示範帳密，資料定期整批重置。
**只用在專用的示範資料庫**；一般部署不要開啟。

需要設定的環境變數：

| 名稱 | 用途 |
| --- | --- |
| `FLOWERP_DEMO_MODE` | 設為 `true` 才開啟示範模式；預設關閉 |
| `FLOWERP_DEMO_PASSWORD` | 兩個示範帳號共用的密碼，至少 12 個字元；**會公開顯示在登入頁**，不要和任何真實密碼重複 |
| `FLOWERP_DEMO_RESET_MINUTES` | 畫面上顯示的重置間隔（分鐘），預設 60；只用於顯示，實際多久重置一次由主機排程決定 |
| `TRUSTED_PROXIES` | 放在 Cloudflare Tunnel 等反向代理後面時，填代理的 IP 或網段，才能分辨每位訪客的真實 IP；說明見 [Docker 正式設定](docs/deployment/docker.md) |

開啟後：

- 登入頁以「入庫員」「檢視者」角色卡說明實際權限，按「一鍵帶入」填好示範帳密；表單旁提醒資料重置時間，可切換密碼顯示。
- 登入表單旁與登入後各頁最上方顯示「這是示範環境，資料每 N 分鐘重置」。
- 關閉時這些內容完全不出現，`/api/demo` 回 404，任何回應都不含密碼。

重置資料（給排程用，不會詢問確認）：

```sh
go run . inventory:demo-reset
# 容器：docker compose --env-file deploy/.env -f deploy/compose.yaml run --rm app inventory:demo-reset
```

看到 `示範資料已重置：商品 42 筆、入庫單 120 筆、示範帳號 9 個，耗時 … 秒。` 就代表完成。
它會在同一個交易（全部成功或全部取消）裡清掉所有商品、供應商、儲位、單據、使用者與登入 Token，再放回示範資料與每個職位各一個示範帳號；資料表結構與 migration 紀錄不動。重置途中失敗會整筆取消，資料維持原狀；重置期間訪客仍能瀏覽舊資料，送出的寫入會稍候。

**系統會擋下的情況（以非零結束碼結束，並說明原因）：**

- 沒有設定 `FLOWERP_DEMO_MODE=true`。
- 資料庫名稱沒有獨立的 `demo` 分段（例如 `flowerp_demo` 可以，`flowerpdemo`、`flowerp_test` 都不行）。
- 沒有設定 `FLOWERP_DEMO_PASSWORD`，或少於 12 個字元。

其他保護：示範站大家共用同一組帳號，所以登入後的建單與點收改成**依訪客 IP** 計算，每個 IP 每分鐘最多 60 次，超過回 429，不會因為一個人狂按而擋到其他訪客。系統沒有修改密碼或建立使用者的 API；示範模式下，調整職位與停用帳號的 API 會拒絕更動這些共用的示範帳號。

### 用 Docker 容器執行（選用）

Docker 是把程式連同執行環境打包成「容器」的工具，方便搬到伺服器上執行。
專案已備好容器設定：容器以正式環境模式執行，只接受本機連線，資料表會在網站啟動前自動建立，但**不會**自動放入示範資料。
完整步驟、環境變數與已驗證的結果，見 [Docker 正式設定](docs/deployment/docker.md)。

---

## 二、日常怎麼操作？（常見情境）

登入後，左側選單有「儀表板」「庫存」「入庫單」「點收入庫」「商品」。
手機上選單會收進左上角的「☰」按鈕。

### 1. 建立預計入庫單

到「入庫單」，按「建立預計入庫單」。
選擇供應商，再逐列選商品、填預計數量，最後送出。

- 這一步**只是記錄預計到貨**，不會增加庫存。
- 每張單最多 50 列，同一個商品不能重複出現。
- 手機上也可以建單：品項會改成上下排列，不用左右滑動。
- **系統會擋下的情況：** 檢視者不能建單；沒選供應商、沒選商品，或數量不是 0～1,000,000 的整數。

### 2. 到貨時點收入庫

到「點收入庫」，輸入入庫單號或供應商單號後按 Enter 查詢。
鍵盤輸入型掃描槍（掃完會自動送出文字的條碼槍）可以直接掃單號。

找到單據後，逐項填寫：

- **實收數量：** 實際收到幾件。
- **儲位：** 放到哪個位置。
- **品況：** 良好、外箱破損，或品項損壞。

三個欄位皆標示為必填；按「檢查入庫摘要」時，缺漏或不合法的內容會指出品項與欄位，並移到第一個錯誤欄位。

畫面會先顯示「確認前摘要」與入庫後的庫存預估，按「確認入庫」後才真的入帳。

- 品況選「品項損壞」的數量**不會**加入可用庫存；「外箱破損」仍會入庫。
- **確認後就不能修改這張單**，請先核對清楚。
- **系統會擋下的情況：** 檢視者不能點收；同一個供應商單號對應到多張單據時，會請你改用入庫單號查詢。

### 3. 網路不穩、不確定有沒有送出成功

建單或點收時，系統會先把這次的內容暫存在瀏覽器分頁裡。
如果送出後沒有收到明確結果，畫面會保留原本的內容，讓你按「以原內容重試建立」或「以原內容重試點收」。

- 用原內容重試時，系統認得是同一筆操作，會直接回傳第一次的結果，**不會**重複入帳。
- 如果同一筆操作被改成不同內容再送，系統會拒絕，避免誤算。
- 還有一張單的點收結果待確認時，要先把那張處理完，才能點收另一張。

### 4. 查詢庫存與單據

- **儀表板：** 低庫存提醒、今日點收統計、待點收單據與近 30 天趨勢。
- **採購單：** 採購或入庫員建立草稿並送出，倉管主任核准或退回（退回要選原因），核准後可直接建立預計入庫單。不能核准自己建立的單；主任的核准上限是含稅 NT$100,000。尚未提供採購單 PDF、傳送給供應商與供應商確認交期。
- **庫存：** 分頁查看可用庫存、安全存量、待點收量與後端建議補貨量；可篩選現有庫存小於等於安全存量的商品。搜尋只比對本頁品名或 SKU。勾選商品可以直接建立採購單，數量會帶入建議補貨量；不同供應商會分成不同採購單。
- **入庫單：** 可依建立日期區間、供應商與狀態篩選，切換日期新舊排序，或按「只看待確認」。每頁 20 筆並顯示篩選後總數，可用上一頁／下一頁查閱；點進去可以看每個品項點收後的庫存紀錄。

檢視者可以看所有查詢畫面，但畫面會提示「此帳號只能檢視」。

### 5. 登入與登出

- 登入後一小時會自動失效，需要重新登入。
- 登入狀態與待確認的重試內容存在這個分頁的暫存空間；關掉分頁就會清掉。
- 同一台電腦每分鐘最多嘗試登入 5 次，超過要稍等再試。

### 6. 查看 API 文件

本機開發模式下，打開 <http://127.0.0.1:8120/docs> 可以看到 Swagger UI（自動產生的 API 說明頁），API 是程式之間溝通的介面。
文件需要的檔案都放在 Repo 內，不需要連外網。
正式環境（包含 Docker 容器）會關閉這個頁面。

---

## 三、目前狀態與限制

- 目前是個人作品，聚焦入庫流程，不是完整的 ERP。
- 已部署公開示範站：經 Cloudflare Tunnel 對外、資料每小時重置、登入頁公開入庫員與檢視者兩組示範帳號（部署步驟見 Infrastructure Repo 的部署手冊）。沒有正式營運環境。
- 儲位只記在點收紀錄上；還沒有「每個儲位各有多少庫存」、儲位容量或儲位格管理。
- 數量只能是整數；點收確認後不能修改原單，畫面也還不能分批點收（後端 API 已提供，見 [ERP-S043](docs/ai/ERP-S043.md)）。
- 掃描只支援會輸入文字的掃描槍，還不能用手機相機掃條碼。
- 選單中的「供應商」「報表」還在規劃中，目前點不開。
- 示範站使用共用 PostgreSQL 與 HTTPS（由 Cloudflare 處理）。合併到 develop 或 main 後，GitHub Actions 會自動建置容器映像並推到 GHCR（GitHub 的容器映像倉庫）；合併到 develop 後會自動部署到示範／測試站（dev）；正式站（prod）只能從 main 由本人在 Actions 手動觸發。設定見 [`release.yml`](.github/workflows/release.yml)。
- 商品目錄使用 22 張有授權的 Unsplash 商品照片，沒有合適照片的商品沿用插圖；來源與授權見[商品照片授權紀錄](docs/photo-credits.md)。
- 上方兩張截圖於 2026-12-13 以本機示範資料重拍（ERP-S020），反映介面改版（ERP-S017）後的淺色畫面。
- 最新進度見 [docs/progress.md](docs/progress.md)。

---

## 四、給開發者：技術組成與設計重點

### 技術組成

| 用途 | 使用技術 |
| --- | --- |
| 後端與指令 | Go、Laravel Go v0.2.0 |
| 資料庫 | PostgreSQL（CI 使用 18.3） |
| 畫面 | Vue 3、TypeScript、Vite、CSS |
| API 規格 | OpenAPI 3.1、Swagger UI（隨 Repo 保存） |
| 容器 | Dockerfile（Node 建置畫面 → Go 編譯 → Alpine 執行，非 root 身分）、Docker Compose |
| 測試 | Go testing、Node.js 內建測試、vue-tsc 型別檢查、Playwright |
| 自動檢查與建置 | GitHub Actions（Go 測試與建置、前端測試與建置、工程規範；合併後建置映像推到 GHCR，develop 自動部署到示範站，正式站手動觸發） |

### 設計重點

| 要解決的問題 | 做法 | 相關檔案 |
| --- | --- | --- |
| 網路不穩時重複送出，庫存被算兩次 | 建單與點收都帶 Idempotency-Key（冪等鍵，同一筆操作的識別碼）；同一人用同鍵送相同內容就回傳原結果，內容不同就拒絕 | [`receipts.go`](backend/actions/receipts.go)、[`receipt_orders.go`](backend/actions/receipt_orders.go) |
| 兩個人同時點收，互相覆蓋 | 庫存更新與入庫紀錄放在同一個交易（全部成功或全部取消）；用 `FOR UPDATE` 鎖住商品與單據 | [`receipts.go`](backend/actions/receipts.go)、[`receipt_orders.go`](backend/actions/receipt_orders.go) |
| 照單入帳會讓帳面和現場不同 | 分開記錄預計量、實收量、儲位與品況；品項損壞不增加庫存 | [`receipt_orders.go`](backend/actions/receipt_orders.go) |
| 送出後結果不明，使用者不知道能不能重送 | 送出前把內容依操作者存在 sessionStorage（分頁暫存空間），結果不明時保留原內容供重試 | [`workspace.ts`](frontend/src/workspace.ts)、[`CreateOrderView.vue`](frontend/src/views/CreateOrderView.vue)、[`ReceivingView.vue`](frontend/src/views/ReceivingView.vue) |
| 只靠隱藏按鈕擋不住沒有權限的人 | 每個 API 都宣告需要的權限，每次請求依資料庫目前的職位檢查；漏宣告時測試會失敗 | [`permissions.go`](backend/support/permissions/permissions.go)、[`api.go`](backend/routes/api.go) |
| API 文件和實際程式不一致 | 測試雙向比對 OpenAPI 規格與正式路由的路徑與方法 | [`openapi.json`](docs/api/openapi.json)、[`openapi_contract_test.go`](backend/tests/feature/openapi_contract_test.go) |
| 示範帳號被誤建到正式資料庫 | 密碼只從環境變數讀取；正式環境（未開示範模式）、非本機且名稱不像示範／測試的資料庫一律拒絕 | [`inventory_accounts.go`](backend/commands/inventory_accounts.go) |
| 放在 Tunnel 後面時所有訪客看起來是同一個 IP，一人連錯就讓大家都不能登入 | `TRUSTED_PROXIES` 只信任指定代理送來的 X-Forwarded-For；登入後寫入另依真實 IP 限流 | [`app.go`](backend/bootstrap/app.go)、[`api.go`](backend/routes/api.go) |
| 公開示範站被改壞或塞滿資料 | `inventory:demo-reset` 三道閘門通過才執行，單一交易清空並重建 | [`inventory_demo_reset.go`](backend/commands/inventory_demo_reset.go) |
| 手機上建單按了沒反應 | 小螢幕把品項表格改成上下排列，不再需要橫向捲動 | [`CreateOrderView.vue`](frontend/src/views/CreateOrderView.vue) |

---

## 五、驗證與測試

| 指令（執行位置） | 檢查什麼 |
| --- | --- |
| `npm test --prefix frontend`（根目錄） | 前端資料規則與埠號設定 |
| `npm run typecheck --prefix frontend`（根目錄） | 前端 TypeScript 型別 |
| `npm run build --prefix frontend`（根目錄） | 前端能否成功建置（含型別檢查） |
| `go vet ./...`（`backend`） | Go 程式常見錯誤（靜態檢查） |
| `go test ./tests/feature -run 'OpenAPI\|Contract' -v`（`backend`） | 只核對 API 規格與路由，不需要資料庫 |
| `go test ./...`（`backend`） | 全部後端測試，需要資料庫（見下方） |
| `node scripts/check-standard.mjs`（根目錄） | 共用工程規範引用是否為正確版本 |
| `node workspace-packages/engineering-standard/scripts/check.mjs`（根目錄） | 共用工程規範內容與格式 |

### 需要資料庫的後端測試

`go test ./...` 需要一個可以連線、而且已經建好資料表的**專用測試資料庫**。
請用 `DATABASE_URL` 指向它；**不要指向正式或需要保留的資料**，測試會寫入資料。

### 瀏覽器端對端測試（E2E）

E2E 是用真的瀏覽器從登入走到點收的完整測試，在 `frontend` 資料夾執行 `npm run e2e`。
前置條件：

- 已建置前端，並備好 Playwright 瀏覽器與 Go 套件；腳本不會自己下載。
- `DATABASE_URL` 必須是本機的獨立驗收資料庫，名稱以 `_erp_s003` 或 `_e2e` 結尾，否則腳本會拒絕執行。腳本會建立資料表並新增驗收資料。
- 先關閉占用 `APP_PORT` 的服務。
- 想用電腦上已安裝的 Chrome，可以執行 `ERP_E2E_BROWSER_CHANNEL=chrome npm run e2e`。

以上是重跑方式；各次實際結果記錄在 [docs/progress.md](docs/progress.md) 與 [docs/ai/](docs/ai/)。

---

## 六、開發方式與詳細紀錄

本專案由 AI Agent 協作開發，每次修改都經過本人檢查程式與測試結果後才合併。

- 各階段的操作與驗收細節，以及前一版 README：[開發操作紀錄](docs/development-log.md)
- 每項任務的交接紀錄：[docs/ai/](docs/ai/)
- 容器設定與驗證：[Docker 正式設定](docs/deployment/docker.md)
