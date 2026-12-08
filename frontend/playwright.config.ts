import {defineConfig,devices} from '@playwright/test';
import {localPort} from './scripts/local-port.mjs';
export default defineConfig({testDir:'e2e',workers:1,timeout:60000,reporter:'list',outputDir:'test-results',use:{launchOptions:{channel:process.env.ERP_E2E_BROWSER_CHANNEL},baseURL:localPort().url,trace:'off',video:'off',screenshot:'off'},projects:[{name:'桌面',use:{...devices['Desktop Chrome']}},{name:'手機',use:{...devices['Pixel 7']}}]});
