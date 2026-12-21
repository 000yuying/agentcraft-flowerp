import {test,expect} from '@playwright/test';
for(const theme of ['light','dark'])test(`${theme} 列表骨架、空狀態、失敗重試與離線提示`,async({page,context})=>{
 await page.addInitScript(theme=>{
  localStorage.setItem('flowerp.theme',theme);
  sessionStorage.setItem('flowerp.session',JSON.stringify({token:'test-only',expires_at:'2099-01-01T00:00:00Z',user:{id:1,name:'測試',role:'operator'}}));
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
