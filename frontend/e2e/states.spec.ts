import {test,expect} from '@playwright/test';
for(const theme of ['light','dark'])test(`${theme} 列表骨架、空狀態、失敗重試與離線提示`,async({page,context})=>{
 await page.addInitScript(theme=>{
  localStorage.setItem('flowerp.theme',theme);
  sessionStorage.setItem('flowerp.session',JSON.stringify({token:'test-only',expires_at:'2099-01-01T00:00:00Z',user:{id:1,name:'測試',role:'operator',role_name:'入庫員'},permissions:['inventory.view','suppliers.view','receipts.view','receipts.edit','dashboard.view']}));
 },theme);
 let failure=false;
 let release:()=>void=()=>{};
 const gate=new Promise<void>(resolve=>release=resolve);
 await page.route('**/api/**',async route=>{
  const path=new URL(route.request().url()).pathname;
  if(path==='/api/demo')return route.fulfill({status:404});
  if(path==='/api/receipt-orders'&&failure)return route.fulfill({status:500});
  if(path==='/api/inventory-overview'){
   await gate;
   return failure?route.fulfill({status:500}):route.fulfill({json:{data:[],pagination:{page:1,per_page:50,total:0}}});
  }
  return route.fulfill({json:{data:[],counts:{all:0,pending:0,received:0},pagination:{total:0}}});
 });
 await page.goto('/inventory/#/inventory');
 await expect(page.getByRole('status').filter({hasText:'庫存載入中'})).toBeVisible();
 await expect(page.getByText('目前沒有符合條件的商品',{exact:true})).toHaveCount(0);
 release();await expect(page.getByRole('heading',{name:'目前沒有符合條件的商品'})).toBeVisible();
 failure=true;await page.getByRole('button',{name:'更新庫存'}).click();
 await expect(page.getByRole('alert')).toContainText('無法載入庫存總覽');
 await expect(page.getByRole('heading',{name:'目前沒有符合條件的商品'})).toHaveCount(0);
 failure=false;await page.getByRole('button',{name:'重試',exact:true}).click();
 await expect(page.getByRole('heading',{name:'目前沒有符合條件的商品'})).toBeVisible();
 await page.evaluate(()=>location.hash='/products');
 await expect(page.getByRole('heading',{name:'目前沒有符合條件的商品'})).toBeVisible();
 await page.evaluate(()=>location.hash='/receipts');
 await expect(page.getByRole('heading',{name:'目前沒有入庫單'})).toBeVisible();
 failure=true;await page.getByRole('button',{name:'套用篩選'}).click();
 await expect(page.getByRole('button',{name:'重試載入單據'})).toBeVisible();
 await expect(page.getByRole('heading',{name:'目前沒有入庫單'})).toHaveCount(0);
 failure=false;await page.getByRole('button',{name:'重試載入單據'}).click();
 await expect(page.getByRole('heading',{name:'目前沒有入庫單'})).toBeVisible();
 await context.setOffline(true);await expect(page.getByText('目前離線',{exact:true})).toBeVisible();
 await page.evaluate(()=>location.hash='/receipts/new');
 await expect(page.getByRole('button',{name:'建立預計入庫單',exact:true})).toBeDisabled();
 await context.setOffline(false);await expect(page.getByText('瀏覽器已重新連線',{exact:true})).toBeVisible();
 await expect(page.getByText('伺服器是否可用仍需查詢確認；資料尚未自動更新，也未自動重送任何操作。')).toBeVisible();
 const close=page.getByRole('button',{name:'關閉連線提示'});
 const box=await close.boundingBox();expect(box?.height).toBeGreaterThanOrEqual(44);expect(box?.width).toBeGreaterThanOrEqual(44);
 await close.click();
 await expect(page.getByText('瀏覽器已重新連線',{exact:true})).toHaveCount(0);
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
});

test('初始資料失敗只擋依賴它的頁面，重新載入後恢復',async({page})=>{
 await page.addInitScript(()=>{
  sessionStorage.setItem('flowerp.session',JSON.stringify({token:'test-only',expires_at:'2099-01-01T00:00:00Z',user:{id:1,name:'測試',role:'operator',role_name:'入庫員'},permissions:['inventory.view','suppliers.view','receipts.view','receipts.edit','dashboard.view']}));
 });
 let failure=true,expired=false;
 const order={id:7,number:'RO-TEST-7',supplier_id:1,supplier_name:'測試供應商',supplier_reference:'',note:'',status:'received',created_at:'2026-12-21T00:00:00Z',received_at:null,line_count:0,expected_quantity:'0',received_quantity:'0',lines:[]};
 const dashboard={summary:{product_count:0,low_stock_count:0,today_orders:0,today_quantity:'0',pending_orders:0},daily:[],average:'0',categories:[],low_stock:[],recent_orders:[],activities:[],counts:{all:0,pending:0,received:0}};
 await page.route('**/api/**',route=>{
  const path=new URL(route.request().url()).pathname;
  if(path==='/api/demo')return route.fulfill({status:404});
  if(expired)return route.fulfill({status:401});
  if(path==='/api/dashboard')return failure?route.fulfill({status:500}):route.fulfill({json:{data:dashboard}});
  if(path==='/api/receipt-orders/7')return route.fulfill({json:{data:order}});
  if(path==='/api/receipt-orders')return route.fulfill({json:{data:[order],counts:{all:1,pending:0,received:1},pagination:{total:1}}});
  return route.fulfill({json:{data:[],pagination:{page:1,per_page:50,total:0}}});
 });
 const blocked=page.getByText(/^尚未取得資料，請/);
 await page.goto('/inventory/#/inventory');
 await expect(page.getByRole('heading',{name:'目前沒有符合條件的商品'})).toBeVisible();
 await expect(page.getByRole('alert')).toContainText('連線或服務異常');
 await page.evaluate(()=>location.hash='/receipts');
 await expect(page.getByText('RO-TEST-7').first()).toBeVisible();
 await page.evaluate(()=>location.hash='/receipts/7');
 await expect(page.getByRole('heading',{name:'RO-TEST-7'})).toBeVisible();
 for(const path of ['/dashboard','/products','/receipts/new','/receiving']){
  await page.evaluate(path=>location.hash=path,path);
  await expect(blocked).toBeVisible();
  await expect(page.getByRole('button',{name:'重新載入',exact:true})).toHaveCount(1);
 }
 // 在需要初始資料的頁面重試仍遇到伺服器錯誤時，改顯示整頁錯誤（ERP-S062）。
 await page.getByRole('button',{name:'重新載入',exact:true}).click();
 await expect(page.locator('[data-error="500"]')).toBeVisible();
 failure=false;await page.getByRole('button',{name:'重試',exact:true}).click();
 await expect(page.locator('[data-error="500"]')).toHaveCount(0);
 await expect(blocked).toHaveCount(0);
 await expect(page.getByRole('heading',{name:'點收入庫'}).first()).toBeVisible();
 expired=true;await page.evaluate(()=>location.hash='/receipts');
 await expect(page.getByRole('alert')).toContainText('登入已過期，請重新登入');
});
