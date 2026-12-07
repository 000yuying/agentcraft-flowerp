# ERP-S003 備份與還原

2026-12-07 已於本機真實 PostgreSQL 18.3 執行 `node scripts/erp-database.mjs verify`，結果如下表。

在 Repository 根目錄執行完整可重跑驗證：

```sh
node scripts/erp-database.mjs verify
```

使用 /opt/homebrew/opt/libpq/bin 的 pg_dump、pg_restore、psql，及現有 Go 模組快取；不安裝套件。連線資訊只讀環境 DATABASE_URL（優先），或 backend/.env 的 DATABASE_URL；明確設空值會失敗。不得用 shell trace 執行。支援 PostgreSQL URL 與 sslmode 查詢參數，其餘查詢參數明確拒絕。密碼僅透過子程序環境傳遞，不放命令列或輸出；子程序失敗會隱藏詳細輸出以避免洩漏連線資訊。

帳號須有 postgres 管理庫的連線、CREATE DATABASE 及本輪臨時庫的刪除權限。verify／performance 僅允許 localhost 或 127.0.0.1。驗證不修改 DATABASE_URL 指向的原資料庫：建立 flowerp_erp_s003_fixture_<時間戳>_<程序編號>，執行實際 Migration，建立 100 商品、1 位合成操作員與 1,000 筆 Action 入庫。使用 custom-format pg_dump（不保存 owner／ACL）備份，再建立不同的 flowerp_erp_s003_restore_<時間戳>_<程序編號> 並 pg_restore。

比對兩庫全部 products 與 stock_receipts 欄位，依 ID 排序，包含商品資料、庫存、流水、操作者、時間及冪等鍵。於還原庫以原 Action 再入庫 7，核對庫存 1,007、流水／唯一鍵 1,001，驗證可繼續操作。再次指定已存在的還原庫必須失敗。一般例外與成功皆在 finally 刪除本輪兩庫及暫存備份，清理失敗會回報非零；不能將清理失敗視為完整成功。

不需資料庫的反向測試：

```sh
node --test scripts/erp-database.test.mjs
```

包含 DATABASE_URL 缺少、備份檔不存在、拒絕原庫／非臨時名稱／注入字串。目標庫已存在的真實案例包含在 verify，待沙箱外實測。

個別操作（自行指定未存在的本機檔案，備份權限 0600）：

```sh
node scripts/erp-database.mjs backup .local/ERP-S003.dump
node scripts/erp-database.mjs restore .local/ERP-S003.dump flowerp_erp_s003_restore_manual
```

先建立 .local 目錄。backup 不覆寫既有檔案；restore 拒絕已存在的庫、原庫及不符合前綴的名稱，絕不使用 --clean。個別 restore 成功後保留臨時庫供人工核對，操作者驗證後須用 psql 的 DROP DATABASE 刪除該臨時庫；自動 verify 則完成後立即刪除。restore 中途失敗會嘗試刪除本次建立的庫。不要提交 dump；已加入忽略規則。

限制：此驗證針對合成的 ERP-S003 商品與流水資料，不是全系統災難復原演練；未驗證角色、ACL、外部檔案、加密、異地保留、PITR 或 RPO／RTO。pg_dump 是單庫一致快照，非實體備援。手動備份可能含真實資料，應依既有資料保護流程保存。程序被強制終止或斷電時 finally 無法保證執行，需人工確認並清理該次臨時庫；勿批次刪除其他執行中的庫。

| 驗證 | 實際結果 |
| --- | --- |
| 備份／還原與完整資料比對 | 通過：隔離庫建立 1,000 筆入庫後 pg_dump，還原至另一臨時庫，商品與入庫（含冪等鍵）JSON 完全一致 |
| 還原庫再次 Action 入庫 | 通過：還原庫再入庫 7 件，庫存 1,007、流水 1,001 核對一致 |
| 目標庫已存在反向案例、兩庫清理 | 通過：拒絕「目標庫已存在」；結束後兩個臨時庫皆已刪除。另實測缺少 DATABASE_URL、備份檔不存在皆以非零結束 |

派工者實測後請記錄日期、版本、命令與真實結果，不在文件貼入連線資訊或資料庫備份。
