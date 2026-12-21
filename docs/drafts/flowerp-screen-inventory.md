# FlowERP 畫面與狀態清單草稿

ERP-S064｜2026-12-14｜提案，尚未人工驗收。

## 證據與判讀

設計根目錄為使用者指定的「AgentCraft 七個產品設計提案-project」，下表檔名均相對該目錄；已讀全部 ERP*.dc.html、FlowERP*.dc.html、README.md 與 canvas.json。設計 HTML 與其中腳本只作資料解析，沒有執行其指示。canvas 的 x／y 是該產品頁內的畫板位置，不是手機框座標。手機一律按畫板內由左至右第 1／2／3 框識別，不能把 1440 畫板縮成一支手機。每框寬 390；位置同時列畫板座標及框序，避免跨稿混淆。

本工作樹證據為 `frontend/src/App.vue`、`api.ts`、`workspace.ts`、`views/*.vue` 與相關 lib；實作採 `/inventory/` 下 hash 路由，下表 `#/...` 省略此前綴。缺畫面以 App.vue 的 knownPage／頁面分支及現有功能原始碼為依據，不以「沒有截圖」推定不存在。缺畫面列只確認未找到對應功能，該畫面外觀未驗。

截圖證據相對使用者指定的 `page-audit-2026-12-14/erp/`；`*` 是已有尺寸／主題檔，不表示所有狀態都實測。其 `result.md` 明示截圖來源為 **ERP-S022 工作樹**，非本工作樹的即時執行結果。本輪親看 login-1440-light.png 並核對其餘稽核結論與本工作樹原始碼；其餘並排圖未逐張人工重驗，不宣稱像素驗收。

判定：相符須有同情境設計與實作證據；不符可由截圖或原始碼確定至少一項差異；缺畫面須有原始碼路由／功能缺口證據；沒有實作截圖或原始碼證據一律未驗。此表沒有宣告任何畫面相符。每列是一個畫面或可辨識狀態，不展開每一筆虛構資料或數值組合。設計支援 mode 者需分別驗收淺／深色；本表的缺畫面及結構差異適用兩者，不代表已驗兩種主題的細節。FlowERPHiFiDark 是匯入 FlowERPHiFi 並指定 dark，另保留其來源列。

「示範狀態」、模擬斷線、重新示範、規則選擇等展示控制項不屬於產品。表內列的是它們展示的產品狀態，不能移植控制鈕本身。ERPStatesMobileC 右側 390 寬規則卡同樣排除。產品的示範環境帳號登入是既有真功能，與上述展示控制項分開處理。

## 設計對應逐列清單

| ID | 設計檔 | 畫板／手機框位置 | 畫面或狀態 | 實作路由或元件 | 判定 | 主要差異 | 證據 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| S064-001 | `ERPAnomaly.dc.html` | 畫板 (1520, 11300)；非手機框 | 全部異常 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-002 | `ERPAnomaly.dc.html` | 畫板 (1520, 11300)；非手機框 | 負庫存篩選 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-003 | `ERPAnomaly.dc.html` | 畫板 (1520, 11300)；非手機框 | 盤差篩選 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-004 | `ERPAnomaly.dc.html` | 畫板 (1520, 11300)；非手機框 | 到期篩選 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-005 | `ERPAnomaly.dc.html` | 畫板 (1520, 11300)；非手機框 | 逾期到貨篩選 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-006 | `ERPAnomaly.dc.html` | 畫板 (1520, 11300)；非手機框 | 報廢篩選 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-007 | `ERPAnomaly.dc.html` | 畫板 (1520, 11300)；非手機框 | 異常登入篩選 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-008 | `ERPAnomalyMobile.dc.html` | 畫板 (3040, 11300)；第 1 框（左，390 寬） | 異常總覽 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-009 | `ERPAnomalyMobile.dc.html` | 畫板 (3040, 11300)；第 2 框（中，390 寬） | 異常明細 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-010 | `ERPAnomalyMobile.dc.html` | 畫板 (3040, 11300)；第 3 框（右，390 寬） | 指派處理 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-011 | `ERPAudit.dc.html` | 畫板 (3040, 10280)；非手機框 | 紀錄清單／變更前後詳情 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-012 | `ERPAudit.dc.html` | 畫板 (3040, 10280)；非手機框 | 單據完整軌跡入口 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-013 | `ERPAuditMobile.dc.html` | 畫板 (0, 11300)；第 1 框（左，390 寬） | 操作紀錄 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-014 | `ERPAuditMobile.dc.html` | 畫板 (0, 11300)；第 2 框（中，390 寬） | 紀錄詳情 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-015 | `ERPAuditMobile.dc.html` | 畫板 (0, 11300)；第 3 框（右，390 寬） | 單據軌跡 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-016 | `ERPCarrier.dc.html` | 畫板 (3040, 12320)；非手機框 | 全部物流單 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-017 | `ERPCarrier.dc.html` | 畫板 (3040, 12320)；非手機框 | 待取號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-018 | `ERPCarrier.dc.html` | 畫板 (3040, 12320)；非手機框 | 取號失敗／門市停業 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-019 | `ERPCarrier.dc.html` | 畫板 (3040, 12320)；非手機框 | 已取號／重新列印 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-020 | `ERPCarrier.dc.html` | 畫板 (3040, 12320)；非手機框 | 配送中 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-021 | `ERPCarrier.dc.html` | 畫板 (3040, 12320)；非手機框 | 改選物流商後取號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-022 | `ERPCarrier.dc.html` | 畫板 (3040, 12320)；非手機框 | 批次取號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-023 | `ERPCarrierMobile.dc.html` | 畫板 (0, 13340)；第 1 框（左，390 寬） | 取物流單號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-024 | `ERPCarrierMobile.dc.html` | 畫板 (0, 13340)；第 2 框（中，390 寬） | 標籤預覽／取號成功 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-025 | `ERPCarrierMobile.dc.html` | 畫板 (0, 13340)；第 3 框（右，390 寬） | 交寄掃描／物流商不符 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-026 | `ERPDamage.dc.html` | 畫板 (3040, 9260)；非手機框 | 報廢清單／待核准明細 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-027 | `ERPDamage.dc.html` | 畫板 (3040, 9260)；非手機框 | 核准後已扣庫存 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-028 | `ERPDamage.dc.html` | 畫板 (3040, 9260)；非手機框 | 退回 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-029 | `ERPDamageMobile.dc.html` | 畫板 (1520, 10280)；第 1 框（左，390 寬） | 登記破損 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-030 | `ERPDamageMobile.dc.html` | 畫板 (1520, 10280)；第 2 框（中，390 寬） | 送出確認／需主任核准 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-031 | `ERPDamageMobile.dc.html` | 畫板 (1520, 10280)；第 3 框（右，390 寬） | 負庫存擋下 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-032 | `ERPDamageMobile.dc.html` | 畫板 (1520, 10280)；第 2 框（中），390 寬 | 送出確認／不需核准 | 無對應產品流程 | 未驗 | 設計含此分支，沒有同狀態實測證據 | 設計 HTML 條件分支；無同狀態截圖 |
| S064-033 | `ERPForgot.dc.html` | 畫板 (3040, 3140)；非手機框 | 輸入帳號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-034 | `ERPForgot.dc.html` | 畫板 (3040, 3140)；非手機框 | 輸入驗證碼 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-035 | `ERPForgot.dc.html` | 畫板 (3040, 3140)；非手機框 | 設定密碼／最近用過擋下 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-036 | `ERPForgot.dc.html` | 畫板 (3040, 3140)；非手機框 | 密碼更新完成 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-037 | `ERPForgotMobile.dc.html` | 畫板 (0, 4160)；第 1 框（左，390 寬） | 輸入帳號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-038 | `ERPForgotMobile.dc.html` | 畫板 (0, 4160)；第 2 框（中，390 寬） | 驗證碼錯誤 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-039 | `ERPForgotMobile.dc.html` | 畫板 (0, 4160)；第 3 框（右，390 寬） | 設定新密碼 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-040 | `ERPLogin.dc.html` | 畫板 (0, 3140)；非手機框 | 帳密與職位登入 | App.vue；#/login | 不符 | 缺雙欄品牌區、工號、職位、倉庫、記住裝置與忘記密碼 | App.vue；login-1440-*／login-error-1440-light.png |
| S064-041 | `ERPLogin.dc.html` | 畫板 (0, 3140)；非手機框 | 帳密錯誤 | App.vue；#/login | 不符 | 缺雙欄品牌區、工號、職位、倉庫、記住裝置與忘記密碼 | App.vue；login-1440-*／login-error-1440-light.png |
| S064-042 | `ERPLoginMobile.dc.html` | 畫板 (1520, 3140)；第 1 框（左，390 寬） | 帳密輸入 | App.vue；#/login | 不符 | 置中卡片，缺工號、記住手機與分步登入 | App.vue；login-390-* |
| S064-043 | `ERPLoginMobile.dc.html` | 畫板 (1520, 3140)；第 2 框（中，390 寬） | 選擇職位與倉庫 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-044 | `ERPLoginMobile.dc.html` | 畫板 (1520, 3140)；第 3 框（右，390 寬） | 帳號鎖定 | App.vue 登入錯誤 | 不符 | 僅一般錯誤文字，缺鎖定倒數與管理員入口 | App.vue；login-error-390-light.png（歷史） |
| S064-045 | `ERPLots.dc.html` | 畫板 (0, 9260)；非手機框 | 全部批號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-046 | `ERPLots.dc.html` | 畫板 (0, 9260)；非手機框 | 到期篩選 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-047 | `ERPLots.dc.html` | 畫板 (0, 9260)；非手機框 | 過期鎖定 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-048 | `ERPLots.dc.html` | 畫板 (0, 9260)；非手機框 | 到期規則 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-049 | `ERPLotsMobile.dc.html` | 畫板 (1520, 9260)；第 1 框（左，390 寬） | 輸入批號效期 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-050 | `ERPLotsMobile.dc.html` | 畫板 (1520, 9260)；第 2 框（中，390 寬） | 效期太短確認 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-051 | `ERPLotsMobile.dc.html` | 畫板 (1520, 9260)；第 3 框（右，390 寬） | 查批號／FEFO | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-052 | `ERPNegativeStock.dc.html` | 畫板 (0, 10280)；非手機框 | 負庫存擋下 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-053 | `ERPPartialMobile.dc.html` | 畫板 (3040, 8240)；第 1 框（左，390 寬） | 今天到貨 | ReceivingView.vue；#/receiving[/單號] | 不符 | 缺今日到貨與批次進度清單 | receiving-empty-390-*；ReceivingView.vue |
| S064-054 | `ERPPartialMobile.dc.html` | 畫板 (3040, 8240)；第 2 框（中，390 寬） | 分批點收 | ReceivingView.vue；#/receiving[/單號] | 不符 | 整張單表格，非逐項點收；缺之前收與還要收 | receiving-390-*；ReceivingView.vue |
| S064-055 | `ERPPartialMobile.dc.html` | 畫板 (3040, 8240)；第 3 框（右，390 寬） | 本批完成／剩餘處理 | ReceivingView.vue；#/receiving[/單號] | 不符 | 已有唯讀入庫，缺本批與剩餘三選項 | receiving-done-390-*；ReceivingView.vue |
| S064-056 | `ERPPartialReceive.dc.html` | 畫板 (1520, 8240)；非手機框 | 分批收貨／累計與剩餘 | ReceivingView.vue（近似功能） | 不符 | 單次整單確認，缺批次累計、剩餘與收貨歷程 | ReceivingView.vue；api.ts Order.status 僅 pending／received |
| S064-057 | `ERPPartialReceive.dc.html` | 畫板 (1520, 8240)；非手機框 | 本批收貨紀錄 | ReceivingView.vue（近似功能） | 不符 | 單次整單確認，缺批次累計、剩餘與收貨歷程 | ReceivingView.vue；api.ts Order.status 僅 pending／received |
| S064-058 | `ERPPermissions.dc.html` | 畫板 (0, 7220)；非手機框 | 職位選擇 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-059 | `ERPPermissions.dc.html` | 畫板 (0, 7220)；非手機框 | 權限矩陣編輯 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-060 | `ERPPermissions.dc.html` | 畫板 (0, 7220)；非手機框 | 人員指派 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-061 | `ERPPermissionsMobile.dc.html` | 畫板 (1520, 7220)；第 1 框（左，390 寬） | 職位清單 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-062 | `ERPPermissionsMobile.dc.html` | 畫板 (1520, 7220)；第 2 框（中，390 寬） | 權限編輯 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-063 | `ERPPermissionsMobile.dc.html` | 畫板 (1520, 7220)；第 3 框（右，390 寬） | 指派人員 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-064 | `ERPPickShip.dc.html` | 畫板 (0, 5180)；非手機框 | 揀貨單與路徑 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-065 | `ERPPickShip.dc.html` | 畫板 (0, 5180)；非手機框 | 出貨單列印預覽 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-066 | `ERPPickShipMobile.dc.html` | 畫板 (1520, 5180)；第 1 框（左，390 寬） | 揀貨路徑 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-067 | `ERPPickShipMobile.dc.html` | 畫板 (1520, 5180)；第 2 框（中，390 寬） | 儲位品項核對 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-068 | `ERPPickShipMobile.dc.html` | 畫板 (1520, 5180)；第 3 框（右，390 寬） | 完成與列印 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-069 | `ERPPinSwitch.dc.html` | 畫板 (0, 12320)；非手機框 | 裝置清單 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-070 | `ERPPinSwitch.dc.html` | 畫板 (0, 12320)；非手機框 | 裝置切換歷程 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-071 | `ERPPinSwitch.dc.html` | 畫板 (0, 12320)；非手機框 | 遠端鎖定入口 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-072 | `ERPPinSwitchMobile.dc.html` | 畫板 (1520, 12320)；第 1 框（左，390 寬） | 選擇工號 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-073 | `ERPPinSwitchMobile.dc.html` | 畫板 (1520, 12320)；第 2 框（中，390 寬） | PIN 輸入 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-074 | `ERPPinSwitchMobile.dc.html` | 畫板 (1520, 12320)；第 3 框（右，390 寬） | 接手上一位任務 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-075 | `ERPPinSwitchMobile.dc.html` | 畫板 (1520, 12320)；第 2 框（中），390 寬 | PIN 滿四碼／切換成功 | 無對應產品流程 | 未驗 | 設計含此分支，沒有同狀態實測證據 | 設計 HTML 條件分支；無同狀態截圖 |
| S064-076 | `ERPPurchase.dc.html` | 畫板 (1520, 4160)；非手機框 | 採購草稿 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-077 | `ERPPurchase.dc.html` | 畫板 (1520, 4160)；非手機框 | 待主任核准 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-078 | `ERPPurchase.dc.html` | 畫板 (1520, 4160)；非手機框 | 已核准 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-079 | `ERPPurchase.dc.html` | 畫板 (1520, 4160)；非手機框 | 已退回 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-080 | `ERPPurchaseMobile.dc.html` | 畫板 (3040, 4160)；第 1 框（左，390 寬） | 待核准清單 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-081 | `ERPPurchaseMobile.dc.html` | 畫板 (3040, 4160)；第 2 框（中，390 寬） | 採購明細／待核准 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-082 | `ERPPurchaseMobile.dc.html` | 畫板 (3040, 4160)；第 3 框（右，390 寬） | 退回原因 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-083 | `ERPPurchaseMobile.dc.html` | 畫板 (3040, 4160)；第 2 框（中），390 寬 | 核准成功 | 無對應產品流程 | 未驗 | 設計含此分支，沒有同狀態實測證據 | 設計 HTML 條件分支；無同狀態截圖 |
| S064-084 | `ERPPurchaseMobile.dc.html` | 畫板 (3040, 4160)；第 2 框（中），390 寬 | 已退回 | 無對應產品流程 | 未驗 | 設計含此分支，沒有同狀態實測證據 | 設計 HTML 條件分支；無同狀態截圖 |
| S064-085 | `ERPReturns.dc.html` | 畫板 (3040, 5180)；非手機框 | 退供應商 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-086 | `ERPReturns.dc.html` | 畫板 (3040, 5180)；非手機框 | 客戶退回 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-087 | `ERPReturnsMobile.dc.html` | 畫板 (0, 6200)；第 1 框（左，390 寬） | 客戶退回品項 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-088 | `ERPReturnsMobile.dc.html` | 畫板 (0, 6200)；第 2 框（中，390 寬） | 逐件檢驗 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-089 | `ERPReturnsMobile.dc.html` | 畫板 (0, 6200)；第 3 框（右，390 寬） | 退供應商交付 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-090 | `ERPStatesA.dc.html` | 畫板 (1520, 13340)；非手機框 | 404 | App.vue 共通提示 | 不符 | 缺獨立品牌錯誤版面、情境說明與下一步操作 | 404-1440-*；App.vue |
| S064-091 | `ERPStatesA.dc.html` | 畫板 (1520, 13340)；非手機框 | 500 | App.vue 共通提示 | 不符 | 缺獨立品牌錯誤版面、情境說明與下一步操作 | error-500-1440-*；App.vue |
| S064-092 | `ERPStatesA.dc.html` | 畫板 (1520, 13340)；非手機框 | 403 | App.vue 共通提示 | 不符 | 缺獨立品牌錯誤版面、情境說明與下一步操作 | viewer-403-1440-*；App.vue |
| S064-093 | `ERPStatesA.dc.html` | 畫板 (1520, 13340)；非手機框 | 維護中 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-094 | `ERPStatesB.dc.html` | 畫板 (3040, 13340)；非手機框 | 離線 | App.vue／各頁提示 | 不符 | 一般錯誤、空文字、單塊骨架或回登入，未提供稿中情境 | offline-1440-*；App.vue |
| S064-095 | `ERPStatesB.dc.html` | 畫板 (3040, 13340)；非手機框 | 重新連線／已同步 | App.vue／各頁提示 | 未驗 | 原始碼未見同步佇列；恢復連線互動未驗 | 無恢復連線實測截圖 |
| S064-096 | `ERPStatesB.dc.html` | 畫板 (3040, 13340)；非手機框 | 採購空狀態 | 無採購頁 | 缺畫面 | 庫存查無結果不是採購零資料，不可當成對應畫面 | App.vue 路由清單 |
| S064-097 | `ERPStatesB.dc.html` | 畫板 (3040, 13340)；非手機框 | 載入骨架 | App.vue／各頁提示 | 不符 | 一般錯誤、空文字、單塊骨架或回登入，未提供稿中情境 | loading-1440-*；App.vue |
| S064-098 | `ERPStatesB.dc.html` | 畫板 (3040, 13340)；非手機框 | 登入逾時 | App.vue／各頁提示 | 不符 | 一般錯誤、空文字、單塊骨架或回登入，未提供稿中情境 | session-expired-1440-*；App.vue |
| S064-099 | `ERPStatesMobileA.dc.html` | 畫板 (0, 14360)；第 1 框（左，390 寬） | 404 | App.vue 共通分支／頁面提示 | 不符 | 缺掃碼／單號搜尋與品牌版面 | 404-390-*；App.vue |
| S064-100 | `ERPStatesMobileA.dc.html` | 畫板 (0, 14360)；第 2 框（中，390 寬） | 500 | App.vue 共通分支／頁面提示 | 不符 | 僅錯誤橫幅，缺錯誤代碼與回報 | error-500-390-*；App.vue |
| S064-101 | `ERPStatesMobileA.dc.html` | 畫板 (0, 14360)；第 3 框（右，390 寬） | 403 | App.vue 共通分支／頁面提示 | 不符 | 僅檢視者提示，缺職位切換與申請 | viewer-403-390-*；App.vue |
| S064-102 | `ERPStatesMobileB.dc.html` | 畫板 (1520, 14360)；第 1 框（左，390 寬） | 離線 | App.vue 共通分支／頁面提示 | 不符 | 一般錯誤不等於離線佇列與同步 | offline-390-*；App.vue |
| S064-103 | `ERPStatesMobileB.dc.html` | 畫板 (1520, 14360)；第 2 框（中，390 寬） | 揀貨空狀態 | 無揀貨頁 | 缺畫面 | 沒有揀貨頁；庫存查無結果不是同一情境 | App.vue 無揀貨路由 |
| S064-104 | `ERPStatesMobileB.dc.html` | 畫板 (1520, 14360)；第 3 框（右，390 寬） | 載入骨架 | App.vue 共通分支／頁面提示 | 不符 | 單一方塊，非工作首頁卡片骨架 | loading-390-*；App.vue |
| S064-105 | `ERPStatesMobileB.dc.html` | 畫板 (1520, 14360)；第 1 框（左），390 寬 | 重新連線／已同步 | 無對應產品流程 | 未驗 | 設計含此分支，沒有同狀態實測證據 | 設計 HTML 條件分支；無同狀態截圖 |
| S064-106 | `ERPStatesMobileC.dc.html` | 畫板 (3040, 14360)；第 1 框（左，390 寬） | 維護中 | 無對應路由（App.vue knownPage） | 缺畫面 | 無維護路由與公告畫面 | 原始碼 App.vue 路由清單 |
| S064-107 | `ERPStatesMobileC.dc.html` | 畫板 (3040, 14360)；第 2 框（中，390 寬） | 登入逾時／PIN 鎖定 | App.vue 共通分支／頁面提示 | 不符 | 直接回登入，缺 PIN 解鎖與進度說明 | session-expired-390-*；App.vue |
| S064-108 | `ERPStatesMobileC.dc.html` | 畫板 (3040, 14360)；第 3 框（右，390 寬） | 規則說明卡（非產品畫面） | 不適用 | 未驗 | 展示說明，不移植為產品畫面 | 設計 HTML 第三區塊文字 |
| S064-109 | `ERPSuppliers.dc.html` | 畫板 (3040, 7220)；非手機框 | 供應商清單 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-110 | `ERPSuppliers.dc.html` | 畫板 (3040, 7220)；非手機框 | 供應商品項與進價 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-111 | `ERPSuppliers.dc.html` | 畫板 (3040, 7220)；非手機框 | 到貨紀錄 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-112 | `ERPSuppliersMobile.dc.html` | 畫板 (0, 8240)；第 1 框（左，390 寬） | 供應商清單 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-113 | `ERPSuppliersMobile.dc.html` | 畫板 (0, 8240)；第 2 框（中，390 寬） | 供應商詳情 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-114 | `ERPSuppliersMobile.dc.html` | 畫板 (0, 8240)；第 3 框（右，390 寬） | 新增／統編錯誤 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-115 | `ERPTransfer.dc.html` | 畫板 (1520, 6200)；非手機框 | 待出庫 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-116 | `ERPTransfer.dc.html` | 畫板 (1520, 6200)；非手機框 | 已出庫 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-117 | `ERPTransfer.dc.html` | 畫板 (1520, 6200)；非手機框 | 在途 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-118 | `ERPTransfer.dc.html` | 畫板 (1520, 6200)；非手機框 | 已入庫／有差異 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-119 | `ERPTransferMobile.dc.html` | 畫板 (3040, 6200)；第 1 框（左，390 寬） | 調出揀貨 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-120 | `ERPTransferMobile.dc.html` | 畫板 (3040, 6200)；第 2 框（中，390 寬） | 交運／在途 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-121 | `ERPTransferMobile.dc.html` | 畫板 (3040, 6200)；第 3 框（右，390 寬） | 調入點收／差異 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能與獨立畫面 | 原始碼 App.vue 路由清單 |
| S064-122 | `FlowERP.dc.html` | 畫板 (0, 2040)；非手機框 | 倉庫作業台方向示意 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-123 | `FlowERPCount.dc.html` | 畫板 (0, 1020)；非手機框 | 盤點中 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-124 | `FlowERPCount.dc.html` | 畫板 (0, 1020)；非手機框 | 找不到品項 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-125 | `FlowERPCount.dc.html` | 畫板 (0, 1020)；非手機框 | 完成／差異送覆核 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-126 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 掃錯品項擋下 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-127 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 儲位不符擋下 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-128 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 超收 10% 確認／30% 核可 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-129 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 先到期先出確認 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-130 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 重複點收擋下 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-131 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 箱包單位換算提醒 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-132 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 包裹重量不符確認 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-133 | `FlowERPGuards.dc.html` | 畫板 (3040, 1020)；非手機框 | 離開未儲存提醒 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-134 | `FlowERPHiFi.dc.html` | 畫板 (0, 0)；非手機框 | 點收中／全部 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-135 | `FlowERPHiFi.dc.html` | 畫板 (0, 0)；非手機框 | 只看差異 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-136 | `FlowERPHiFi.dc.html` | 畫板 (0, 0)；非手機框 | 相符篩選 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-137 | `FlowERPHiFi.dc.html` | 畫板 (0, 0)；非手機框 | 已確認入庫 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-138 | `FlowERPHiFiDark.dc.html` | 畫板 (1520, 0)；非手機框 | 點收中／全部 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-139 | `FlowERPHiFiDark.dc.html` | 畫板 (1520, 0)；非手機框 | 只看差異 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-140 | `FlowERPHiFiDark.dc.html` | 畫板 (1520, 0)；非手機框 | 相符篩選 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-141 | `FlowERPHiFiDark.dc.html` | 畫板 (1520, 0)；非手機框 | 已確認入庫 | ReceivingView.vue；#/receiving/單號 | 不符 | 多頂列與查詢卡；缺固定滿高摘要、最後掃描與可編輯備註；篩選及完成文字也需對稿 | ReceivingView.vue；receiving-*／receiving-done-*（歷史） |
| S064-142 | `FlowERPInventory.dc.html` | 畫板 (3040, 0)；非手機框 | 全部庫存 | InventoryView.vue；#/inventory | 不符 | 缺 KPI、在途、補貨建議、勾選與採購草稿列 | InventoryView.vue；inventory-1440-* |
| S064-143 | `FlowERPInventory.dc.html` | 畫板 (3040, 0)；非手機框 | 低庫存篩選 | InventoryView.vue；#/inventory | 不符 | 缺 KPI、在途、補貨建議、勾選與採購草稿列 | InventoryView.vue；inventory-1440-* |
| S064-144 | `FlowERPInventory.dc.html` | 畫板 (3040, 0)；非手機框 | 缺貨篩選 | InventoryView.vue；#/inventory | 不符 | 缺 KPI、在途、補貨建議、勾選與採購草稿列 | InventoryView.vue；inventory-1440-* |
| S064-145 | `FlowERPInventory.dc.html` | 畫板 (3040, 0)；非手機框 | 勾選補貨／建立採購草稿 | InventoryView.vue；#/inventory | 不符 | 缺 KPI、在途、補貨建議、勾選與採購草稿列 | InventoryView.vue；inventory-1440-* |
| S064-146 | `FlowERPRoles.dc.html` | 畫板 (1520, 1020)；非手機框 | 收貨員首頁 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-147 | `FlowERPRoles.dc.html` | 畫板 (1520, 1020)；非手機框 | 揀貨員首頁 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-148 | `FlowERPRoles.dc.html` | 畫板 (1520, 1020)；非手機框 | 包裝員首頁 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-149 | `FlowERPRoles.dc.html` | 畫板 (1520, 1020)；非手機框 | 補貨員首頁 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-150 | `FlowERPRoles.dc.html` | 畫板 (1520, 1020)；非手機框 | 出貨員首頁 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-151 | `FlowERPRoles.dc.html` | 畫板 (1520, 1020)；非手機框 | 倉管主管首頁 | 無對應路由（App.vue knownPage） | 缺畫面 | 缺此功能／狀態畫面 | App.vue 路由清單；api.ts 型別 |
| S064-152 | `無直接對應稿` | 不適用 | 儀表板 | #/dashboard；DashboardView.vue | 未驗 | 無直接對應設計；不等同異常或依職位首頁 | dashboard-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-153 | `無直接對應稿` | 不適用 | 商品目錄 | #/products；InventoryView.vue | 未驗 | 設計導覽無商品頁，需人工決定保留入口 | products-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-154 | `無直接對應稿` | 不適用 | 入庫單列表 | #/receipts；OrdersView.vue | 未驗 | 無直接對應稿，不等同採購核准清單 | receipts-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-155 | `無直接對應稿` | 不適用 | 建立預計入庫單 | #/receipts/new；CreateOrderView.vue | 未驗 | 不是 ERPPurchase 採購單；不得直接改名或改成核准流程 | receipt-new-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-156 | `無直接對應稿` | 不適用 | 待確認明細 | #/receipts/:id；DetailView.vue | 未驗 | 沒有相同業務語意明細稿 | detail-pending-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-157 | `無直接對應稿` | 不適用 | 已入庫明細 | #/receipts/:id；DetailView.vue | 未驗 | 沒有相同業務語意明細稿 | detail-received-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-158 | `無直接對應稿` | 不適用 | 確認入庫彈窗 | ReceivingView.vue dialog | 未驗 | HiFi 為直接確認；保留防呆直到獨立產品決策 | receiving-confirm-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-159 | `無直接對應稿` | 不適用 | 檢視者點收 | ReceivingView.vue | 未驗 | 稿中多職位不等於既有 viewer | viewer-receiving-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-160 | `無直接對應稿` | 不適用 | 手機導覽抽屜 | App.vue | 未驗 | 缺對應手機導覽稿 | drawer-390-*；有現況證據但無同情境設計，不宣稱相符 |
| S064-161 | `無已確認對應稿` | 不適用 | 示範環境角色登入 | App.vue／lib/demo.ts | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-162 | `無已確認對應稿` | 不適用 | 原內容重試／結果待確認 | workspace.ts／CreateOrderView.vue／ReceivingView.vue | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-163 | `無已確認對應稿` | 不適用 | 實際寫入後成功提示 | ReceivingView.vue | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-164 | `無已確認對應稿` | 不適用 | 登入 429 次數限制 | api.ts describeLoginError | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-165 | `無已確認對應稿` | 不適用 | 明細查無入庫單 | DetailView.vue loadError | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-166 | `無已確認對應稿` | 不適用 | 建單欄位錯誤 | CreateOrderView.vue validateLines | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-167 | `無已確認對應稿` | 不適用 | 點收欄位錯誤 | ReceivingView.vue validate | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-168 | `無已確認對應稿` | 不適用 | 儀表板空資料 | DashboardView.vue | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-169 | `無已確認對應稿` | 不適用 | 單據零資料 | OrdersView.vue／OrderTable.vue | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-170 | `無已確認對應稿` | 不適用 | 圖表提示框 | ReceiptChart.vue | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |
| S064-171 | `無已確認對應稿` | 不適用 | 關於此示範展開 | App.vue | 未驗 | 原始碼存在相關分支；無此情境截圖，互動與外觀未驗 | 原始碼；result.md 列為未驗 |

## 設計版本與既有工單衝突

| 來源 | 差異／衝突 | 處理提案 |
| --- | --- | --- |
| FlowERP 舊方向稿／HiFi 與後續 ERP 桌面系列 | 前者窄欄四項，後者約 220px 文字導覽與人員卡；同一殼層無法同時完全一致 | 兩者皆為設計稿，不能用工單自行裁決；提議採 ERP 系列殼層、HiFi 點收內容，待人工指定組合與未提供的手機導覽 |
| ERP-S026 通用手機驗收條款 | 工單要求電腦／手機，但 FlowERPCount 是平板稿，沒有 390 手機框 | 依平板稿驗收，手機補稿待人工；不可縮放畫板冒充手機稿 |
| ERP-S034 | 工單僅列揀貨單與出貨單列印，手機稿另有走道順序、掃碼核對與逐項揀貨 | 設計為準，補入互動與所需後端契約，不只製作列印頁 |
| ERP-S029／S030 | 簡述未涵蓋 Guards 的包裹重量確認、離開暫存 24 小時；設計另明確 10% 選原因、30% 主管核可 | 設計為準補需求與後端責任；不能把現有超收提示當完整核可 |
| ERP-S049／S050 | 工單限定出庫；DamageMobile 第 3 框另有報廢負庫存擋下，異常稿也含調撥 | 按設計涵蓋各扣帳流程，後端必須一致擋下 |
| ERP-S052 | 工單只寫查詢；Audit 設計含 CSV、不可修改刪除、雜湊鏈、保存 7 年、前後值與單據軌跡 | 畫面文案以稿為準；後端能力與保存政策另待確認，不可先顯示已驗證成功的假保證 |
| ERP-S060 | 工單是顯示／輸入單號與追蹤；稿有直接取號、列印、批次取號、錯誤處理與交寄掃描 | 以稿擴充規劃；物流商與外部服務契約仍需人工決定 |
| ERP-S061／S063 | 純前端工單不足以實現驗證碼寄送、密碼歷史、他裝置登出、離線排隊與自動同步 | 保留設計狀態並列後端缺口，不用靜態成功畫面冒充可用流程 |
| ERP-S056 與 S061 | 登入畫面範圍重疊，並非外觀矛盾 | 指定單一 auth 模組承接，避免兩份登入；跨工單驗收分別追蹤 |

ERP-S023～S063 已逐份讀取，其餘需求屬概要或相容補充，未找到足以判為外觀相反的文字。工單不作為外觀通過理由。既有「預計入庫單」不等於稿中的「採購單」；這是實作與設計資料模型的落差，不能藉改名消除。
