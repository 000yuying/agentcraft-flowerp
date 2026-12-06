import {test,expect,type Page} from '@playwright/test';
async function login(page:Page,role:'OPERATOR'|'VIEWER'){
 const email=process.env[`ERP_E2E_${role}_EMAIL`],password=process.env[`ERP_E2E_${role}_PASSWORD`];
 if(!email||!password)throw new Error('請透過 npm run e2e 建立隔離驗收帳號');
 await page.getByLabel('電子郵件',{exact:true}).fill(email);
 await page.getByLabel('密碼',{exact:true}).fill(password);
 for(let attempt=0;attempt<4;attempt++){
  const response=page.waitForResponse(r=>r.url().endsWith('/api/session')&&r.request().method()==='POST');
  await page.getByRole('button',{name:'登入',exact:true}).click();
  const result=await response;
  if(result.status()===429){await page.waitForTimeout(Math.min(15,Number(result.headers()['retry-after']??12)+1)*1000);continue}
  expect(result.status()).toBe(200);
  await expect(page.getByRole('heading',{name:'商品庫存',exact:true})).toBeVisible();
  await expect(page.locator('.products li')).toHaveCount(2);
  return;
 }
 throw new Error('登入限流尚未解除');
}
const card=(page:Page)=>page.locator('.products li').filter({hasText:'DEMO-ERP-S003-A'});
async function prepare(page:Page){
 const stock=BigInt((await card(page).locator('strong').innerText()).trim());
 const option=page.locator('select option').filter({hasText:'DEMO-ERP-S003-A'});
 await page.getByRole('combobox',{name:'商品',exact:true}).selectOption((await option.getAttribute('value'))!);
 await page.getByLabel('入庫數量',{exact:true}).fill('5');
 return stock;
}
async function signout(page:Page){await page.getByRole('button',{name:'登出',exact:true}).click();await expect(page.getByRole('heading',{name:'登入',exact:true})).toBeVisible()}

test('真實登入、入庫、後端庫存與鍵盤操作',async({page},testInfo)=>{
 await page.goto('/inventory');
 await page.keyboard.press('Tab');await expect(page.getByRole('link',{name:'跳至主要內容'})).toBeFocused();
 await page.keyboard.press('Enter');await expect(page.locator('#main')).toBeFocused();
 await login(page,'OPERATOR');
 const stock=await prepare(page);
 await page.getByRole('button',{name:'確認入庫',exact:true}).click();
 await expect(page.getByRole('heading',{name:'入庫完成',exact:true})).toBeVisible();
 await expect(card(page).locator('strong')).toHaveText(String(stock+5n));
 await expect(page.getByRole('button',{name:'確認入庫',exact:true})).toHaveCount(0);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy();
 await page.screenshot({path:testInfo.outputPath('receipt-success.png'),fullPage:true});
 await signout(page);
 const response=await page.request.get('/api/products');expect(response.status()).toBe(401);
});
test('後端已完成但回應遺失，重新登入後以原鍵重試不重複入庫',async({page})=>{
 await page.goto('/inventory');await login(page,'OPERATOR');const stock=await prepare(page);
 await page.route('**/api/receipts',async route=>{
  const response=await route.fetch();expect(response.status()).toBe(200);
  await route.abort('failed');await page.unroute('**/api/receipts');
 });
 await page.getByRole('button',{name:'確認入庫',exact:true}).click();
 await expect(page.getByRole('button',{name:'重試確認入庫',exact:true})).toBeEnabled();
 await expect(page.getByLabel('入庫數量',{exact:true})).toBeDisabled();
 const pending=await page.evaluate(()=>Object.entries(sessionStorage).find(([key])=>key.startsWith('flowerp.pending.receipt.'))?.[1]);
 expect(pending).toBeTruthy();
 await page.reload();await login(page,'OPERATOR');
 expect(await page.evaluate(()=>Object.entries(sessionStorage).find(([key])=>key.startsWith('flowerp.pending.receipt.'))?.[1])).toBe(pending);
 await page.getByRole('button',{name:'重試確認入庫',exact:true}).click();
 await expect(page.getByRole('heading',{name:'入庫完成',exact:true})).toBeVisible();
 await expect(card(page).locator('strong')).toHaveText(String(stock+5n));
 expect(await page.evaluate(()=>Object.keys(sessionStorage).filter(key=>key.startsWith('flowerp.pending.receipt.')))).toEqual([]);
 await signout(page);
});
test('檢視者只能查詢庫存',async({page},testInfo)=>{
 await page.goto('/inventory');await login(page,'VIEWER');
 await expect(page.getByRole('heading',{name:'檢視模式',exact:true})).toBeVisible();
 await expect(page.getByRole('button',{name:'確認入庫',exact:true})).toHaveCount(0);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy();
 await page.screenshot({path:testInfo.outputPath('viewer.png'),fullPage:true});await signout(page);
});
test('登入被輪替後返回登入，保留原入庫鍵並完成操作',async({page})=>{
 await page.goto('/inventory');await login(page,'OPERATOR');const stock=await prepare(page);
 let rotated=false;
 for(let attempt=0;attempt<4;attempt++){
  const rotation=await page.request.post('/api/session',{data:{email:process.env.ERP_E2E_OPERATOR_EMAIL,password:process.env.ERP_E2E_OPERATOR_PASSWORD}});
  if(rotation.status()===429){await page.waitForTimeout(Math.min(15,Number(rotation.headers()['retry-after']??12)+1)*1000);continue}
  expect(rotation.status()).toBe(200);rotated=true;break;
 }
 expect(rotated).toBeTruthy();
 await page.getByRole('button',{name:'確認入庫',exact:true}).click();
 await expect(page.getByRole('heading',{name:'登入',exact:true})).toBeVisible();
 await expect(page.getByRole('alert')).toContainText('登入已過期');
 const pending=await page.evaluate(()=>Object.entries(sessionStorage).find(([key])=>key.startsWith('flowerp.pending.receipt.'))?.[1]);
 expect(pending).toBeTruthy();
 await login(page,'OPERATOR');
 expect(await page.evaluate(()=>Object.entries(sessionStorage).find(([key])=>key.startsWith('flowerp.pending.receipt.'))?.[1])).toBe(pending);
 await page.getByRole('button',{name:'重試確認入庫',exact:true}).click();
 await expect(page.getByRole('heading',{name:'入庫完成',exact:true})).toBeVisible();
 await expect(card(page).locator('strong')).toHaveText(String(stock+5n));
 await signout(page);
});
