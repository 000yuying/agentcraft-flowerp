# ERP-S001：Repository 初始化

目標：建立 agentcraft-flowerp 的本機與私人遠端、main／develop、協作入口及初始進度。
驗收：本機與遠端 SHA 一致、Private 為 true；分支保護及 CI 依實際結果登記。
目前：初始化進行中，未宣稱功能或部署完成。

## 初始化驗收結果
日期：2026-12-05。私人遠端：https://github.com/000yuying/agentcraft-flowerp；Private 已核對。
main：ddb2edbe3787cd604f5282ee8d5540a486fee034；develop：ddb2edbe3787cd604f5282ee8d5540a486fee034。兩分支已推送且遠端 SHA 一致。
初始 Commit：f8c7db1c2e3bfeca7eeafbc053e983e36769142e；版控基礎 Commit：ddb2edbe3787cd604f5282ee8d5540a486fee034。
分支保護：未啟用：HTTP 403，私人 Repo 需升級帳號方案。CI：尚未設定產品 CI；CD 未啟用。CD 未啟用，產品功能另行驗收。
新功能分支使用 feat/*，修正為 fix/*，緊急修正為 hotfix/*。
