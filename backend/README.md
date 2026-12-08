# 後端初始化操作

用途：在功能開發前確認 Laravel 官方 Go 框架可啟動、連線與測試。版本、官方來源及驗收限制見 ../docs/adr/framework-initialization.md。

先準備鎖定的工具鏈，在本目錄執行 `go run . key:generate` 產生不提交的 .env，依 .env.example 設定專用開發資料庫；不要使用正式資料。

Migration：`go run . migrate`。測試：`go test ./...`。

啟動：`go run . serve --host 127.0.0.1`。/up 應回應 HTTP 200；/api/version 為官方骨架的版本端點，已知差異見 ADR。

官方 Agent Skills 位於 .agents/skills，修改前須讀取對應 SKILL.md 與套件附帶文件。以下保留官方骨架原文供追溯，中文操作及狀態以本段與 ADR 為準。

---

<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).

本機埠號依根目錄 README 的 ERP-S005 步驟設定：複製 .env.example → 修改 APP_PORT → `go run . serve`。程序環境變數優先。
