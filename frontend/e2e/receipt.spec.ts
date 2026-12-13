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
async function startOrder(page:Page){
 await page.getByRole('link',{name:'＋ 新增入庫單',exact:true}).click();
 await page.getByLabel('供應商＊').selectOption({label:'山嵐茶品供應'});
 const option=page.getByLabel('第 1 列商品').locator('option').filter({hasText:'DEMO-ERP-041'});await page.getByLabel('第 1 列商品').selectOption((await option.getAttribute('value'))!);
 await page.getByLabel('第 1 列預計數量',{exact:true}).fill('5');
 // 原生驗證失敗時，直接列出欄位原因，避免只等不到 POST。
 const invalid=await page.locator('form.stack').evaluate(form=>Array.from((form as HTMLFormElement).elements)
  .filter((element):element is HTMLInputElement|HTMLSelectElement|HTMLTextAreaElement=>element instanceof HTMLInputElement||element instanceof HTMLSelectElement||element instanceof HTMLTextAreaElement)
  .filter(element=>!element.validity.valid)
  .map(element=>({label:element.labels?.[0]?.textContent,message:element.validationMessage})));
 expect(invalid,'建立預計入庫單的原生表單驗證應通過').toEqual([]);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),'建立頁不應超出螢幕寬度').toBeTruthy();
}
async function createOrder(page:Page){const response=page.waitForResponse(r=>r.url().endsWith('/api/receipt-orders')&&r.request().method()==='POST');await page.getByRole('button',{name:'建立預計入庫單',exact:true}).click();const result=await response;expect(result.status()).toBe(200);const {data}=await result.json();await expect(page.getByRole('heading',{name:data.number,exact:true})).toBeVisible();return data as {id:number;number:string}}
// 使用應用程式內的 hash 導覽。
async function navigate(page:Page,path:string){await page.evaluate(path=>{location.hash=path},path)}
async function receiveWithSession(page:Page,number:string){
 await navigate(page,'/receiving');const input=page.getByLabel('輸入或掃描入庫單號／供應商單號',{exact:true});await input.fill(number);await input.press('Enter');
 const quantity=page.getByLabel('手沖濾紙 100 入實收數量',{exact:true}),reason=page.getByLabel('手沖濾紙 100 入品況',{exact:true}),confirm=page.getByRole('button',{name:/^確認入庫 [\d,]+ 件$/});
 await quantity.fill('6');await expect(confirm).toBeDisabled();await expect(confirm).toHaveAttribute('aria-describedby','receive-guard');await expect(page.getByText('超收 20%',{exact:true}).first()).toBeVisible();await page.locator('#receive-guard').getByRole('button',{name:'手沖濾紙 100 入',exact:true}).click();await expect(reason).toBeFocused();await reason.selectOption('over');await page.getByLabel('手沖濾紙 100 入儲位',{exact:true}).selectOption({label:'A-01 · A 區'});
 await confirm.click();const dialog=page.getByRole('dialog');await expect(dialog).toBeVisible();await expect(dialog).toContainText('超收 20%');await expect(dialog).toContainText('原因 供應商多送');await expect(dialog.getByRole('button',{name:'返回修改'})).toBeFocused();await page.keyboard.press('Escape');await expect(dialog).not.toBeVisible();await expect(confirm).toBeFocused();await confirm.click();await dialog.getByRole('button',{name:'返回修改'}).click();await expect(confirm).toBeFocused();await quantity.fill('5');await page.getByLabel('手沖濾紙 100 入儲位',{exact:true}).selectOption({label:'A-01 · A 區'});await page.getByLabel('手沖濾紙 100 入品況',{exact:true}).selectOption('good');await expect(page.getByRole('table',{name:'點收品項'})).toBeVisible();await page.getByRole('button',{name:/^相符 /}).click();await expect(page.getByLabel('手沖濾紙 100 入實收數量',{exact:true})).toBeVisible();await page.getByRole('button',{name:/^全部 /}).click();await page.getByRole('button',{name:/^確認入庫 [\d,]+ 件$/}).click();await page.getByRole('dialog').getByRole('button',{name:'確認送出',exact:true}).click();await expect(page.getByRole('status').filter({hasText:'入庫完成'})).toBeVisible();await expect(page.getByRole('button',{name:'✓ 已入庫',exact:true})).toBeDisabled();await expect(reason).toHaveCount(0);
}
async function stock(page:Page,token:string){const response=await page.request.get('/api/products',{headers:{Authorization:'Bearer '+token}});expect(response.status()).toBe(200);const {data}=await response.json();return BigInt(data.find((p:{sku:string})=>p.sku==='DEMO-ERP-041').stock)}

test('登入、儀表板、預計單、掃描點收與庫存增加',async({page},info)=>{
 await page.goto('/inventory');await page.keyboard.press('Tab');await expect(page.getByRole('link',{name:'跳至主要內容'})).toBeFocused();await page.keyboard.press('Enter');await expect(page.locator('#main')).toBeFocused();
 const session=await login(page,'OPERATOR');const before=await stock(page,session.token);await startOrder(page);const order=await createOrder(page);await receiveWithSession(page,order.number);expect(await stock(page,session.token)).toBe(before+5n);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy();await page.screenshot({path:info.outputPath('receiving-success.png'),fullPage:true});
 await page.getByRole('button',{name:'登出',exact:true}).click();await expect(page.getByRole('heading',{name:'FlowERP 倉儲進銷存',exact:true})).toBeVisible();expect((await page.request.get('/api/products')).status()).toBe(401);
});
test('建立回應遺失後同操作者原鍵重試不重複建立',async({page})=>{
 await page.goto('/inventory');const session=await login(page,'OPERATOR');await startOrder(page);let firstID=0,firstKey='';
 await page.route('**/api/receipt-orders',async route=>{if(route.request().method()!=='POST'){await route.continue();return}firstKey=route.request().headers()['idempotency-key']!;const response=await route.fetch();expect(response.status()).toBe(200);firstID=(await response.json()).data.id;await route.abort('failed');await page.unroute('**/api/receipt-orders')});
 await page.getByRole('button',{name:'建立預計入庫單',exact:true}).click();await expect(page.getByRole('button',{name:'以原內容重試建立',exact:true})).toBeEnabled();
 const saved=await page.evaluate(()=>Object.entries(sessionStorage).find(([key])=>key.startsWith('flowerp.pending.order.'))?.[1]);expect(saved).toBeTruthy();
 await navigate(page,'/dashboard');await page.reload();await expect(page.getByRole('heading',{name:'庫存總覽',exact:true})).toBeVisible();await page.getByRole('link',{name:'＋ 新增入庫單',exact:true}).click();await expect(page.getByLabel('第 1 列預計數量',{exact:true})).toBeDisabled();
 const response=page.waitForResponse(r=>r.url().endsWith('/api/receipt-orders')&&r.request().method()==='POST');await page.getByRole('button',{name:'以原內容重試建立',exact:true}).click();const retry=await response;expect(retry.request().headers()['idempotency-key']).toBe(firstKey);expect((await retry.json()).data.id).toBe(firstID);expect(await page.evaluate(()=>Object.keys(sessionStorage).filter(k=>k.startsWith('flowerp.pending.order.')))).toEqual([]);
 // 重新整理後原 Token 仍可使用。
 expect((await page.request.get('/api/products',{headers:{Authorization:'Bearer '+session.token}})).status()).toBe(200);
});
test('點收回應遺失後原內容重試不重複加庫存',async({page})=>{
 await page.goto('/inventory');const session=await login(page,'OPERATOR');const before=await stock(page,session.token);await startOrder(page);const order=await createOrder(page);await navigate(page,'/receiving/'+order.number);
 await page.getByLabel('手沖濾紙 100 入儲位',{exact:true}).selectOption({label:'A-01 · A 區'});
 await page.route(`**/api/receipt-orders/${order.id}/receive`,async route=>{const response=await route.fetch();expect(response.status()).toBe(200);await route.abort('failed');await page.unroute(`**/api/receipt-orders/${order.id}/receive`)});
 await page.getByRole('button',{name:/^確認入庫 [\d,]+ 件$/}).click();await page.getByRole('dialog').getByRole('button',{name:'確認送出',exact:true}).click();await expect(page.getByRole('button',{name:'以原內容重試點收',exact:true})).toBeEnabled();
 await expect(page.getByRole('dialog')).not.toBeVisible();await expect(page.locator('#receive-guard')).toHaveCount(0);await page.getByRole('button',{name:'以原內容重試點收',exact:true}).click();await expect(page.getByRole('status').filter({hasText:'入庫完成'})).toBeVisible();expect(await stock(page,session.token)).toBe(before+5n);
});
test('檢視者沒有新增與確認操作，直接網址與 API 皆受限',async({page},info)=>{
 await page.goto('/inventory');const session=await login(page,'VIEWER');await expect(page.getByRole('link',{name:'＋ 新增入庫單',exact:true})).toHaveCount(0);await navigate(page,'/receipts/new');await expect(page.getByRole('heading',{name:'此帳號只能檢視',exact:true})).toBeVisible();
 const response=await page.request.post('/api/receipt-orders',{headers:{Authorization:'Bearer '+session.token,'Idempotency-Key':'viewer-e2e-order-key'},data:{supplier_id:1,lines:[{product_id:1,expected_quantity:5}]}});expect(response.status()).toBe(403);
 const received=await page.request.post('/api/receipt-orders/1/receive',{headers:{Authorization:'Bearer '+session.token},data:{lines:[]}});expect(received.status()).toBe(403);expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy();await page.screenshot({path:info.outputPath('viewer.png'),fullPage:true});
});
test('主題切換與手機導覽抽屜可用鍵盤關閉',async({page})=>{
 await page.goto('/inventory');await login(page,'VIEWER');await page.getByRole('button',{name:'切換深淺色模式',exact:true}).click();expect(await page.evaluate(()=>localStorage.getItem('flowerp.theme'))).toBeTruthy();const menu=page.getByRole('button',{name:'開啟導覽選單',exact:true});if(await menu.isVisible()){await menu.click();await expect(menu).toHaveAttribute('aria-expanded','true');await page.keyboard.press('Escape');await expect(menu).toHaveAttribute('aria-expanded','false');await expect(menu).toBeFocused()}
});
test('Token 失效後寫入返回登入，同帳號保留原鍵重試',async({page})=>{
 await page.goto('/inventory');await login(page,'OPERATOR');await startOrder(page);
 await page.route('**/api/receipt-orders',async route=>{if(route.request().method()==='POST'){await route.fulfill({status:401,contentType:'application/json',body:JSON.stringify({message:'unauthenticated'})});await page.unroute('**/api/receipt-orders')}else await route.continue()});
 await page.getByRole('button',{name:'建立預計入庫單',exact:true}).click();await expect(page.getByRole('heading',{name:'FlowERP 倉儲進銷存',exact:true})).toBeVisible();await expect(page.getByRole('alert')).toContainText('登入已過期，請重新登入');expect(await page.evaluate(()=>sessionStorage.getItem('flowerp.session'))).toBeNull();
 const original=await page.evaluate(()=>Object.entries(sessionStorage).find(([key])=>key.startsWith('flowerp.pending.order.'))?.[1]);expect(original).toBeTruthy();
 // 登入前改至預設頁，讓共同登入 helper 確認儀表板，重試資料不受導覽影響。
 await navigate(page,'/dashboard');await login(page,'OPERATOR');await page.getByRole('link',{name:'＋ 新增入庫單',exact:true}).click();expect(await page.evaluate(()=>Object.entries(sessionStorage).find(([key])=>key.startsWith('flowerp.pending.order.'))?.[1])).toBe(original);
 await page.getByRole('button',{name:'以原內容重試建立',exact:true}).click();await expect(page.getByRole('link',{name:'前往點收',exact:true})).toBeVisible();
});

 test('根網址依登入狀態導向，未知網址顯示繁中 404',async({page})=>{
 await page.goto('/');await expect(page).toHaveURL(/#\/login$/);await expect(page.getByRole('heading',{name:'FlowERP 倉儲進銷存',exact:true})).toBeVisible();
 await login(page,'OPERATOR');await expect(page).toHaveURL(/#\/dashboard$/);
 await navigate(page,'/');await expect(page).toHaveURL(/#\/dashboard$/);await expect(page.getByRole('heading',{name:'庫存總覽',exact:true})).toBeVisible();
 const response=await page.goto('/unknown-page');expect(response?.status()).toBe(404);await expect(page.getByRole('heading',{name:'404 找不到頁面'})).toBeVisible();await page.getByRole('link',{name:'回首頁',exact:true}).click();await expect(page.getByRole('heading',{name:'庫存總覽',exact:true})).toBeVisible();
 });
