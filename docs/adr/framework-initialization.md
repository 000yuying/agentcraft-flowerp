# ERP-S002：主要框架初始化決策

用途：讓接手者了解本次採用方向、如何確認版本，以及哪些驗收尚未完成。日期：2026-12-05。

## 人工指定與歷史關係
依使用者最新指示採 Laravel 官方 Laravel Go，Beta 允許；模組為 go.laravel.com，不使用 Goravel 或 GoFrame。
本決策取代先前「候選框架排序」；舊試作與待選型紀錄保留為歷史，不再代表目前授權。未因 Beta 改用其他框架。

## 實際版本與來源
Laravel Go v0.2.0、Go 1.27.4、PostgreSQL 18.3。官方來源：[安裝與發布文件](https://laravel.com/go/docs/installation)。版本鎖由既有 composer.lock、backend/go.mod／go.sum、Cargo.lock、Gradle 版本目錄或 requirements.lock.txt 追溯，依專案實際檔案為準。

## 本機證據
官方 CLI 0.5.1 產生 backend 骨架；go build、官方 2 項 feature 測試、PostgreSQL 3 項 Migration、/up HTTP 200 通過。
只使用合成資料；PostgreSQL 18.3-alpine 驗證容器限本機 loopback 連線，非正式部署。

## 限制與下一步
Web 資產與容器建置待驗證；原始官方 React／TypeScript 骨架暫保留，產品前端仍優先 Vue 3／TypeScript。/api/version 回傳 0.1.0，與模組鎖定 v0.2.0 不同，不能單憑該端點判讀安裝版本。
Go／Rust 首次官方初始化在連結或產生 archive 時遭遇 No space left on device；清理本輪暫存快取後重跑成功，未以此作為變更框架的理由。此機磁碟剩餘空間偏低，安裝 Android SDK 或建置其他大型產物前需先確認容量。
不合併待審分支、不發布或公開 Repository；CI Workflow 存在不等於目前 Commit 的遠端執行已通過。

## 授權與依賴追溯
Laravel Go 框架為 MIT；官方骨架 LICENSE.md 原文保留，Go 模組以 go.sum 校驗，Go 最低需求為 1.27，本輪實際為 1.27.4。
