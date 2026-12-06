import {defineConfig,devices} from '@playwright/test';
export default defineConfig({testDir:'e2e',workers:1,timeout:60000,reporter:'list',outputDir:'test-results',use:{baseURL:'http://127.0.0.1:8016',trace:'off',video:'off',screenshot:'off'},projects:[{name:'桌面',use:{...devices['Desktop Chrome']}},{name:'手機',use:{...devices['Pixel 7']}}]});
