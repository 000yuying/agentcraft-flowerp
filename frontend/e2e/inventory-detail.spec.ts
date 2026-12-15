import {test,expect,type Page} from '@playwright/test';
interface Session {token:string;user:{id:number}}
async function login(page:Page,role:'OPERATOR'|'VIEWER'):Promise<Session>{
 const email=process.env[`ERP_E2E_${role}_EMAIL`],password=process.env[`ERP_E2E_${role}_PASSWORD`];if(!email||!password)throw new Error('請透過 npm run e2e 建立隔離驗收帳號');
 await page.getByLabel('電子郵件',{exact:true}).fill(email);await page.getByLabel('密碼',{exact:true}).fill(password);
 for(let attempt=0;attempt<4;attempt++){
  const response=page.waitForResponse(r=>r.url().endsWith('/api/session')&&r.request().method()==='POST');await page.getByRole('button',{name:'登入',exact:true}).click();const result=await response;
  if(result.status()===429){await page.waitForTimeout(Math.min(15,Number(result.headers()['retry-after']??12)+1)*1000);continue}
  expect(result.status()).toBe(200);const session=await result.json() as Session;await expect(page.getByRole('heading',{name:'庫存總覽',exact:true})).toBeVisible();return session;
 }throw new Error('登入限流尚未解除');
}

test('390px 庫存卡片無水平溢出，庫存與狀態在可視寬度內',async({page})=>{
 await page.setViewportSize({width:390,height:844});
 await page.goto('/inventory');await login(page,'VIEWER');
 await page.evaluate(()=>{location.hash='/inventory'});
 const wrap=page.locator('.inventory-results.table-wrap');
 const first=wrap.locator('tbody tr').first();await expect(first).toBeVisible();
 expect(await wrap.evaluate(el=>el.scrollWidth<=el.clientWidth)).toBeTruthy();
 for(const label of ['庫存','狀態']){
  const cell=first.locator(`[data-label="${label}"]`);await expect(cell).toBeVisible();
  const box=await cell.boundingBox();expect(box).not.toBeNull();
  expect(box!.x).toBeGreaterThanOrEqual(0);expect(box!.x+box!.width).toBeLessThanOrEqual(390);
 }
});

test('查無入庫單顯示找不到訊息並結束載入',async({page})=>{
 await page.goto('/inventory');await login(page,'VIEWER');
 await page.route('**/api/receipt-orders/999999',route=>route.fulfill({status:404,contentType:'application/json',body:JSON.stringify({message:'not_found'})}));
 await page.evaluate(()=>{location.hash='/receipts/999999'});
 await expect(page.getByText('找不到這張入庫單',{exact:true})).toBeVisible();
 await expect(page.getByText('正在取得單據內容…',{exact:true})).toHaveCount(0);
 await expect(page.getByRole('link',{name:'返回入庫單列表',exact:true})).toHaveAttribute('href','#/receipts');
 await expect(page.getByRole('alert')).toBeVisible();
});
