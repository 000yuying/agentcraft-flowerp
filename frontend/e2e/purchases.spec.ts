import {test,expect,type Page} from '@playwright/test';
import {mkdir} from 'node:fs/promises';
const output='../.local/ERP-S032';
type Role='PURCHASER'|'MANAGER'|'VIEWER';

async function login(page:Page,role:Role){
 await page.goto('/');
 await page.getByLabel('電子郵件',{exact:true}).fill(process.env[`ERP_E2E_${role}_EMAIL`]!);
 await page.getByLabel('密碼',{exact:true}).fill(process.env[`ERP_E2E_${role}_PASSWORD`]!);
 // 登入有次數限制；遇到 429 依伺服器指示等待。
 for(let attempt=0;attempt<4;attempt++){
  const response=page.waitForResponse(r=>r.url().endsWith('/api/session')&&r.request().method()==='POST');
  await page.getByRole('button',{name:'登入',exact:true}).click();const result=await response;
  if(result.status()!==429){expect(result.status()).toBe(200);await expect(page.locator('.shell')).toBeVisible();return}
  await page.waitForTimeout((Number(result.headers()['retry-after']??12)+1)*1000);
 }
 throw new Error('登入限流尚未解除');
}
async function check(page:Page,name:string,project:string){
 for(const theme of ['light','dark']){
  await page.evaluate(theme=>{document.documentElement.dataset.theme=theme},theme);
  const problems=await page.evaluate(()=>{
   const found:string[]=[];
   if(document.documentElement.scrollWidth>innerWidth)found.push('頁面超出螢幕寬度');
   for(const element of document.querySelectorAll<HTMLElement>('#main button,#main a,#main input,#main select,#main textarea')){
    const box=element.getBoundingClientRect(),target=element.closest('label')?.getBoundingClientRect()??box;
    if(!box.width)continue;
    if(Math.max(box.height,target.height)<43.5)found.push(`觸控高度不足：${element.textContent||element.getAttribute('aria-label')}`);
    if(box.left<-1||box.right>innerWidth+1)found.push(`超出畫面：${element.textContent||element.getAttribute('aria-label')}`);
   }
   for(const element of document.querySelectorAll<HTMLElement>('.purchase-line>div,.purchase-sum dd,.purchase-head,.purchase-total'))if(element.scrollWidth>element.clientWidth+1&&getComputedStyle(element).display!=='inline')found.push(`文字溢出：${element.textContent}`);
   const actions=document.querySelector('.purchase-actions');
   if(actions&&innerWidth<768){const box=actions.getBoundingClientRect();if(box.bottom>innerHeight+1||box.top<0)found.push('主要按鈕沒有固定在畫面底部')}
   return found;
  });
  expect(problems,`${name} ${theme}`).toEqual([]);
  await page.screenshot({path:`${output}/${name}-${project}-${theme}.png`,fullPage:project!=='390',mask:[page.locator('.identity')]});
 }
 await page.evaluate(()=>{document.documentElement.dataset.theme='light'});
}

test('缺貨商品採購、主管退回與核准、建立入庫單',async({browser},info)=>{
 test.setTimeout(180000);await mkdir(output,{recursive:true});
 const mobile=info.project.name==='手機',viewport=mobile?{width:390,height:844}:{width:1440,height:900},project=mobile?'390':'1440';
 const buyer=await(await browser.newContext({viewport})).newPage(),manager=await(await browser.newContext({viewport})).newPage();

 await login(buyer,'PURCHASER');
 await expect(buyer.getByRole('link',{name:'儀表板',exact:true})).toHaveCount(0);
 await buyer.goto('/#/inventory?low=1');
 await buyer.getByLabel('選取 紙杯 12 盎司',{exact:true}).check();await buyer.getByLabel('選取 中焙咖啡豆',{exact:true}).check();
 await expect(buyer.getByRole('link',{name:/：採購 1 項/})).toHaveCount(2);
 await buyer.getByRole('link',{name:'日常包材供應：採購 1 項'}).click();
 await expect(buyer.getByLabel('供應商＊').locator('option:checked')).toHaveText('日常包材供應');
 await expect(buyer.getByLabel('第 1 列單價')).not.toHaveValue('');
 const price=Number(await buyer.getByLabel('第 1 列單價').inputValue());
 await buyer.getByRole('button',{name:'加入品項'}).click();await buyer.getByRole('button',{name:'送出核准'}).click();
 await expect(buyer.getByRole('alert')).toContainText('第 2 列：請選擇商品');await expect(buyer.getByRole('button',{name:'重新載入'})).toHaveCount(0);
 await buyer.getByLabel('第 2 列商品').selectOption({label:'紙吸管'});await expect(buyer.getByLabel('第 2 列單價')).not.toHaveValue('');
 await buyer.getByLabel('第 1 列數量').fill('200');await buyer.getByLabel('第 1 列單價').fill('');
 await buyer.getByRole('button',{name:'儲存草稿'}).click();await expect(buyer.getByText('草稿已儲存。')).toBeVisible();
 await expect(buyer).toHaveURL(/#\/purchases\/\d+$/);
 await buyer.getByRole('button',{name:'送出核准'}).click();await expect(buyer.getByRole('alert')).toContainText('送出核准前要填單價');
 await buyer.getByLabel('第 1 列單價').fill(String(price));await expect(buyer.getByText('總額超過 NT$30,000')).toBeVisible();
 await check(buyer,'edit',project);
 await buyer.getByRole('button',{name:'送出核准'}).click();await expect(buyer.getByText('已送出，等待主管核准。')).toBeVisible();
 await expect(buyer.getByRole('button',{name:'核准',exact:true})).toHaveCount(0);
 const url=buyer.url(),number=(await buyer.locator('.purchase-number').textContent())!;

 await login(manager,'MANAGER');await manager.goto('/#/purchases');
 await expect(manager.getByRole('button',{name:/待我核准/})).toHaveAttribute('aria-pressed','true');
 await check(manager,'list',project);
 await manager.getByRole('link',{name:new RegExp(number)}).click();
 await expect(manager.getByRole('button',{name:'核准',exact:true})).toBeVisible();await check(manager,'approve',project);
 await manager.getByRole('button',{name:'退回',exact:true}).click();
 const reject=manager.getByRole('dialog',{name:/退回 PO-/});await expect(reject.getByRole('button',{name:'確認退回'})).toBeDisabled();
 await reject.getByRole('button',{name:'數量太多'}).click();await reject.getByLabel('補充說明').fill('請改成 100 件');
 await manager.screenshot({path:`${output}/reject-${project}-light.png`,mask:[manager.locator('.identity')]});
 await reject.getByRole('button',{name:'確認退回'}).click();await expect(manager.getByText('退回原因：數量太多')).toBeVisible();

 await buyer.reload();await expect(buyer.getByText('請改成 100 件')).toBeVisible();
 await buyer.getByLabel('第 1 列數量').fill('100');await buyer.getByRole('button',{name:'修改完，重新送出'}).click();await expect(buyer.getByText('已送出，等待主管核准。')).toBeVisible();

 await manager.goto('/#/purchases');await manager.getByRole('link',{name:new RegExp(number)}).click();
 await manager.getByRole('button',{name:'核准',exact:true}).click();await manager.getByRole('button',{name:'確認核准'}).click();
 await expect(manager.getByText('已核准。')).toBeVisible();
 await buyer.goto(url);await buyer.reload();await expect(buyer.getByText('已核准，等入庫人員建立入庫單。')).toBeVisible();
 await manager.getByRole('button',{name:'建立預計入庫單'}).click();
 const link=manager.getByRole('link',{name:/查看入庫單 IN-/});await expect(link).toBeVisible();await check(manager,'done',project);
 await manager.reload();await expect(link).toBeVisible();await expect(manager.getByRole('button',{name:'建立預計入庫單'})).toHaveCount(0);
 // 兩張入庫單用了同一個採購單號時，採購單仍要打得開，也不能再重複建立。
 await manager.route('**/receipt-orders/lookup*',route=>route.fulfill({status:409,contentType:'application/json',body:'{"message":"ambiguous"}'}));
 await manager.reload();await expect(manager.getByText('有好幾張入庫單都用了這個採購單號')).toBeVisible();await expect(manager.getByRole('button',{name:'建立預計入庫單'})).toHaveCount(0);
 await manager.unroute('**/receipt-orders/lookup*');await manager.reload();
 await link.click();await expect(manager.getByRole('heading',{name:/^IN-/})).toBeVisible();await expect(manager.getByText(number,{exact:true})).toBeVisible();
 await manager.context().close();await buyer.context().close();
});

test('主管不能核准自己建立的採購單，檢視者不能建立',async({browser},info)=>{
 test.setTimeout(120000);const viewport=info.project.name==='手機'?{width:390,height:844}:{width:1440,height:900};
 const manager=await(await browser.newContext({viewport})).newPage(),viewer=await(await browser.newContext({viewport})).newPage();
 await login(manager,'MANAGER');await manager.goto('/#/purchases/new');
 await manager.getByLabel('供應商＊').selectOption({label:'日常包材供應'});await manager.getByLabel('第 1 列商品').selectOption({label:'紙吸管'});
 const price=manager.getByLabel('第 1 列單價'),supplier=manager.getByLabel('供應商＊');await expect(price).not.toHaveValue('');const original=await price.inputValue();
 // 換供應商不可沿用前一家帶入的進價；自己填的單價則保留。
 const other=(await supplier.locator('option:not([disabled])').allTextContents()).find(name=>name!=='日常包材供應')!;
 await supplier.selectOption({label:other});await expect(price).toHaveValue('');await price.fill('77');
 await supplier.selectOption({label:'日常包材供應'});await expect(price).toHaveValue('77');
 await price.fill('');await supplier.selectOption({label:other});await supplier.selectOption({label:'日常包材供應'});await expect(price).toHaveValue(original);
 // 新單送出失敗時按「重新載入」，要回到剛建立的草稿。
 await manager.route('**/submission',route=>route.abort());await manager.getByRole('button',{name:'送出核准'}).click();
 await manager.getByRole('button',{name:'重新載入'}).click();await expect(manager.locator('.purchase-number')).toHaveText(/^PO-/);await expect(price).toHaveValue(original);
 // 重新開啟已存的草稿再換供應商，一樣不可沿用前一家的進價。
 await manager.reload();await expect(price).toHaveValue(original);await supplier.selectOption({label:other});await expect(price).toHaveValue('');
 await supplier.selectOption({label:'日常包材供應'});await expect(price).toHaveValue(original);
 await manager.unroute('**/submission');await manager.getByRole('button',{name:'送出核准'}).click();
 await expect(manager.getByText('這張是你建立的，要由其他主管核准。')).toBeVisible();await expect(manager.getByRole('button',{name:'核准',exact:true})).toHaveCount(0);
 await login(viewer,'VIEWER');await viewer.goto('/#/purchases');await expect(viewer.getByRole('link',{name:/PO-/}).first()).toBeVisible();await expect(viewer.getByRole('link',{name:'建立採購單'})).toHaveCount(0);
 await viewer.goto('/#/purchases/new');await expect(viewer.getByText('目前職位不能建立採購單')).toBeVisible();
 await manager.context().close();await viewer.context().close();
});
