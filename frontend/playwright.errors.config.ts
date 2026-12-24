import {defineConfig,devices} from '@playwright/test';
import {localPort} from './scripts/local-port.mjs';
const {devPort}=localPort();
export default defineConfig({testDir:'e2e',testMatch:'error-pages.spec.ts',workers:1,reporter:'list',use:{baseURL:`http://127.0.0.1:${devPort}`,trace:'off',video:'off',screenshot:'off'},webServer:{command:'npm run dev',url:`http://127.0.0.1:${devPort}/inventory/`,reuseExistingServer:false},projects:[{name:'桌面',use:{...devices['Desktop Chrome']}},{name:'手機',use:{...devices['Pixel 7'],viewport:{width:390,height:844}}}]});
