import {defineConfig,devices} from '@playwright/test';
import {localPort} from './scripts/local-port.mjs';
// error-pages.spec.ts 需要僅開發模式的展示頁，改用 playwright.errors.config.ts 執行。
export default defineConfig({testDir:'e2e',testIgnore:'error-pages.spec.ts',workers:1,timeout:60000,reporter:'list',outputDir:'test-results',use:{launchOptions:{channel:process.env.ERP_E2E_BROWSER_CHANNEL,executablePath:process.env.ERP_E2E_BROWSER_PATH},baseURL:localPort().url,trace:'off',video:'off',screenshot:'off'},projects:[{name:'桌面',use:{...devices['Desktop Chrome']}},{name:'手機',use:{...devices['Pixel 7']}}]});
