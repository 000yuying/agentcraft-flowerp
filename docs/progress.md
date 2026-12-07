# 專案進度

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
