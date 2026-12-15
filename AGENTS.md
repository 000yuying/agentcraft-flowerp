# Agent 協作入口
所有文件、Commit 與 PR 使用繁體中文及臺灣用語。先閱讀 README.md、docs/progress.md 與任務紀錄。
修改前檢查 Git 狀態，保留未提交內容。每個 Agent 使用獨立分支與工作目錄。
分支使用 main、develop、feat/*、fix/*、hotfix/*。main 為穩定版本，develop 為開發整合。
Commit 標題包含實際任務編號；新任務先登記唯一編號。人工確認才能合併與發布。
遠端預設私人，不提交憑證、個資、環境檔、資料庫或私人路徑。提交前檢查差異與敏感資料。
每次交接更新本專案進度及 Portal workspace-management 全域進度，不捏造測試或發布結果。

後端官方框架骨架位於 backend/；修改前讀 backend/AGENTS.md 與 backend/.agents/skills/writing-laravel-go-apps/SKILL.md，再讀鎖定版本附帶的相關文件，不套用 PHP 或其他移植框架 API。官方技能原文保留，人工合併與部署規則仍以本檔為準。

共用架構及品質規範採 workspace-packages/engineering-standard 內的待審版本快照，由 engineering-standard.lock.json 鎖定。設計修改先讀 docs/architecture/architecture-principles.md、layering-rules.md、module-boundaries.md、docs/coding/coding-principles.md 與對應 language-guides（以上路徑相對快照根目錄）。品質關卡見快照 docs/quality/；優先簡單架構、真實測試及可交接性，不建立無用途抽象。
執行 node scripts/check-standard.mjs 與 node workspace-packages/engineering-standard/scripts/check.mjs 核對引用；這只驗證規範一致，不代表本專案已通過全部架構或靜態分析。

跨專案任務、里程碑與資料權威依本 Repo 快照 docs/quality/portfolio-management.md；採 L0／L1／L2 閱讀，先取得本次任務所需資訊，不載入整個工作空間。

## UI 元件與圖示規範

依共用工程規範 docs/design/ui-components.md（0.9.0 起；本專案快照同步前以該 Repo 為準）。技術選型不代表已完成導入。

FlowERP 採用的技術組合（本人決定）：

| 用途 | 指定技術 |
| --- | --- |
| 後端 | Go |
| 前端 | Vue 3 + TypeScript + Vite（`frontend/`） |
| 樣式與元件 | Tailwind CSS + shadcn-vue（底層 Reka UI），主題對應 `--ac-*` |
| 圖示 | Lucide（`@lucide/vue`） |
| 自帶字型 | Inter、JetBrains Mono（OFL），不連外部字型服務 |

過渡規則：導入前既有自刻元件與文字符號圖示列為遷移對象（見 docs/design/ui-inventory.md），新增 UI 不再擴充自刻基礎元件；不得直接搬用設計畫板 HTML。

重點摘要：
- 圖示統一使用 Lucide；禁止自繪 SVG、Emoji 或文字符號當 Icon（品牌 Logo 例外）。
- 色彩、字級、間距、圓角與深淺色以 `--ac-*` 為唯一來源。
- 新增套件須先確認相容性、維護、授權與大小，並經本人核准。
- 管理後台以效率、清晰度與資訊密度為先，避免全面卡片、漸層、大圓角與重陰影。
