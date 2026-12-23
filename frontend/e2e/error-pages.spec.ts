import {test,expect,type Page} from '@playwright/test';
const narrow=(page:Page)=>page.viewportSize()!.width<768;
const signIn=(page:Page)=>page.addInitScript(()=>sessionStorage.setItem('flowerp.session',JSON.stringify({token:'test-only',expires_at:'2099-01-01T00:00:00Z',user:{id:1,name:'測試人員',role:'viewer'}})));
const ok={data:[],counts:{all:0,pending:0,received:0}};
const dashboard={data:{summary:{product_count:0,low_stock_count:0,today_orders:0,today_quantity:'0',pending_orders:0},daily:[],average:'0',categories:[],low_stock:[],recent_orders:[],activities:[],counts:ok.counts}};
/** 以可切換的狀態碼模擬工作區讀取；hold 讓回應停住，觀察重試中的畫面。 */
async function mockApi(page:Page,state:{status:number;hold?:Promise<void>;requests:number}){
 await page.route('**/api/**',async route=>{
  const path=new URL(route.request().url()).pathname;
  if(path.endsWith('/api/demo'))return route.fulfill({status:404});
  state.requests++;await state.hold;
  if(path.endsWith('/lookup'))return route.fulfill({status:404});
  if(state.status!==200)return route.fulfill({status:state.status});
  await route.fulfill({json:path.endsWith('/dashboard')?dashboard:ok});
 });
}
for(const theme of ['light','dark']){
 test(`錯誤頁四態、操作與版面 ${theme}`,async({page})=>{
  await page.goto('/inventory/#/error-preview');
  await page.getByLabel('模式').selectOption(theme);
  for(const [kind,title] of [['404','找不到這個頁面'],['500','系統出了點問題'],['403','你目前沒有操作權限'],['maintenance','系統維護中']]){
   await page.getByLabel('錯誤情境').selectOption(kind!);
   await expect(page.getByRole('heading',{name:title,exact:true})).toBeVisible();
   expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
   for(const control of await page.locator('.error-actions :is(a,button,input):visible').all()){
    const rect=await control.boundingBox();expect(rect!.height).toBeGreaterThanOrEqual(44);expect(rect!.width).toBeGreaterThanOrEqual(44);
   }
   // 電腦版操作緊接在說明下方，不貼到畫面底部。
   if(!narrow(page)){const text=await page.locator('.error-body p').boundingBox(),actions=await page.locator('.error-actions').boundingBox();expect(actions!.y-(text!.y+text!.height)).toBeLessThan(40)}
   if(kind==='500'){await page.getByRole('button',{name:'重試',exact:true}).click();await expect(page.getByRole('status')).toContainText('重試事件：1');await expect(page.getByRole('button',{name:'回報問題（尚未提供）'})).toBeDisabled()}
   if(kind==='maintenance'){await page.getByRole('button',{name:'重試',exact:true}).click();await expect(page.getByRole('status')).toContainText('重試事件：2');await expect(page.getByRole('link',{name:'回到首頁',exact:true})).toBeVisible();await expect(page.getByRole('button',{name:'繼續離線作業（尚未提供）'})).toBeDisabled()}
  }
 });
 test(`未知網址與返回 ${theme}`,async({page})=>{
  await page.addInitScript(value=>localStorage.setItem('flowerp.theme',value),theme);
  await page.goto('/inventory/#/missing-page');
  await expect(page.getByRole('heading',{name:'找不到這個頁面',exact:true})).toBeVisible();
  await page.getByRole('link',{name:narrow(page)?'回到首頁':'回到總覽',exact:true}).click();
  await expect(page.getByRole('button',{name:'登入',exact:true})).toBeVisible();
 });
}
test('404 單號查詢沿用點收入庫的查詢',async({page})=>{
 await signIn(page);
 await mockApi(page,{status:200,requests:0});
 await page.goto('/inventory/#/missing-page');
 if(narrow(page)){await page.getByRole('link',{name:'輸入單號查詢'}).click();await expect(page).toHaveURL(/#\/receiving$/);return}
 const lookup=page.waitForRequest(request=>request.url().includes('/receipt-orders/lookup?code=IN-1'));
 await page.getByLabel('入庫單號或供應商單號').fill(' IN-1 ');
 await page.keyboard.press('Enter');
 await lookup;
 await expect(page).toHaveURL(/#\/receiving\/IN-1$/);
});
for(const status of [500,503])test(`首次讀取 ${status}：重試中保留錯誤頁與焦點，成功後沒有錯誤提示`,async({page})=>{
 await signIn(page);
 const state:{status:number;hold?:Promise<void>;requests:number}={status,requests:0};
 await mockApi(page,state);
 await page.goto('/inventory/#/dashboard');
 const errorPage=page.locator('[data-error="500"]');
 await expect(errorPage).toBeVisible();
 let release=()=>{};
 state.hold=new Promise<void>(resolve=>{release=resolve});
 const retry=page.locator('.error-actions button').first();
 await retry.focus();await page.keyboard.press('Enter');
 await expect(retry).toHaveText('重試中…');
 await expect(errorPage).toBeVisible();
 await expect(retry).toBeFocused();
 const during=state.requests;await page.keyboard.press('Enter');expect(state.requests).toBe(during);
 release();
 await expect(retry).toHaveText('重試');
 await expect(retry).toBeFocused();
 state.status=200;state.hold=undefined;
 await page.keyboard.press('Enter');
 await expect(errorPage).toHaveCount(0);
 await expect(page.locator('#main')).toBeFocused();
 await expect(page.getByRole('alert')).toHaveCount(0);
});
for(const [status,message] of [[403,'目前帳號沒有查看這些資料的權限'],[500,'連線或服務異常']] as const)test(`首次讀取 ${status} 返回首頁保留登入與提示`,async({page})=>{
 await signIn(page);
 await mockApi(page,{status,requests:0});
 await page.goto('/inventory/#/dashboard');
 await expect(page.locator(`[data-error="${status}"]`)).toBeVisible();
 expect(await page.evaluate(()=>!!sessionStorage.getItem('flowerp.session'))).toBe(true);
 await page.getByRole('link',{name:'回到首頁',exact:true}).click();
 await expect(page.getByRole('alert')).toContainText(message);
 await expect(page.getByRole('button',{name:'重新載入',exact:true})).toBeVisible();
});
