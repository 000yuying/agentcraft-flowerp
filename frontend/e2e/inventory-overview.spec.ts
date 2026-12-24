import {test,expect} from '@playwright/test';
test('庫存回傳值、篩選、勾選與查詢失敗重試',async({page})=>{
 await page.addInitScript(()=>sessionStorage.setItem('flowerp.session',JSON.stringify({token:'test-only',expires_at:'2099-01-01T00:00:00Z',user:{id:1,name:'測試',role:'operator',role_name:'入庫員'},permissions:['inventory.view','purchase_orders.edit']})));
 let fail=false;
 await page.route('**/api/**',async route=>{
  const path=new URL(route.request().url()).pathname;
  if(path==='/api/inventory-overview'){
   if(fail)return route.fulfill({status:500,body:'error'});
   return route.fulfill({json:{data:[{id:1,name:'測試咖啡',sku:'TEST-1',stock:'20',reorder_level:'20',in_transit:'8',suggested_quantity:'0',low_stock:true,supplier_id:null,supplier_name:null}],pagination:{page:1,per_page:50,total:1}}});
  }
  if(path==='/api/demo')return route.fulfill({status:404});
  return route.fulfill({json:{data:[],counts:{all:0,pending:0,received:0}}});
 });
 await page.goto('/inventory/#/inventory');
 await expect(page.getByText('測試咖啡',{exact:true})).toBeVisible();
 await expect(page.getByText('低於或等於安全量',{exact:true})).toBeVisible();
 await page.getByRole('checkbox',{name:'選取 測試咖啡'}).check();
 await expect(page.getByText('已選 1 項 · 共 0 件')).toBeVisible();
 await expect(page.getByRole('link',{name:'建立採購單'})).toHaveAttribute('href','#/purchases/new?supplier=0&items=1:1');
 const request=page.waitForRequest(r=>r.url().includes('low_stock=true'));
 await page.getByRole('button',{name:'需要補貨',exact:true}).click();await request;
 await expect(page.getByRole('checkbox',{name:'選取 測試咖啡'})).not.toBeChecked();
 fail=true;await page.getByRole('button',{name:'更新庫存'}).click();
 await expect(page.getByRole('alert')).toContainText('無法載入庫存總覽');
 await expect(page.getByText('測試咖啡',{exact:true})).toHaveCount(0);
 fail=false;await page.getByRole('button',{name:'重試',exact:true}).click();await expect(page.getByText('測試咖啡',{exact:true})).toBeVisible();
});
