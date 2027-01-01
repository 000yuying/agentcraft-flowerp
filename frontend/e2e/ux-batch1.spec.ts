import {test,expect} from '@playwright/test';
import {mkdir} from 'node:fs/promises';
import {randomBytes} from 'node:crypto';
const output='../.local/ERP-S014';
test.beforeEach(async({page},info)=>{await page.setViewportSize({width:info.project.name==='手機'?390:1440,height:1000});await mkdir(output,{recursive:true})});
test('示範角色卡、密碼切換、重置提醒及登入錯誤',async({page},info)=>{
 const password=randomBytes(16).toString('hex');
 await page.route('**/api/demo',route=>route.fulfill({json:{demo:true,reset_minutes:60,password,accounts:[{email:'operator@example.test',role:'operator',label:'入庫員'},{email:'viewer@example.test',role:'viewer',label:'檢視者'}]}}));
 await page.goto('/');await expect(page.getByRole('heading',{name:'FlowERP 倉儲進銷存',exact:true})).toBeVisible();await expect(page.getByRole('radio',{name:/入庫員/})).toHaveAttribute('aria-checked','true');await expect(page.getByLabel('電子郵件',{exact:true})).toHaveValue('operator@example.test');await expect(page.locator('body')).not.toContainText(password);await page.getByRole('radio',{name:/檢視者/}).click();await expect(page.getByRole('radio',{name:/檢視者/})).toHaveAttribute('aria-checked','true');await expect(page.getByRole('radio',{name:/入庫員/})).toHaveAttribute('aria-checked','false');await expect(page.getByLabel('電子郵件',{exact:true})).toHaveValue('viewer@example.test');await expect(page.getByLabel('密碼',{exact:true})).toHaveValue(password);
 await page.getByRole('button',{name:'顯示密碼'}).click();await expect(page.getByLabel('密碼',{exact:true})).toHaveAttribute('type','text');await page.getByRole('button',{name:'隱藏密碼'}).click();
 await expect(page.locator('form').locator('..')).toContainText('每 60 分鐘重置');expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy();
 // 截圖保留角色及提醒，遮蔽每次隨機產生的示範密碼。
 await page.screenshot({path:`${output}/login-${info.project.name}.png`,fullPage:true,mask:[page.getByLabel('密碼',{exact:true})]});
 for(const status of [401,429,503]){
 await page.route('**/api/session',async route=>{await new Promise(resolve=>setTimeout(resolve,250));await route.fulfill({status,headers:{'Retry-After':'23'},body:'unavailable'})});
 await page.getByRole('button',{name:'登入',exact:true}).click();await expect(page.getByRole('button',{name:'登入中…'})).toBeDisabled();await expect(page.getByRole('alert')).toContainText(status===401?'電子郵件或密碼不正確':status===429?'等待 23 秒':'檢查網路');await page.unroute('**/api/session');
 }
 await page.route('**/api/session',route=>route.abort());await page.getByRole('button',{name:'登入',exact:true}).click();await expect(page.getByRole('alert')).toContainText('檢查網路');
});
test('點收錯誤聚焦與列表篩選分頁',async({page},info)=>{
 test.setTimeout(180000);
 await page.goto('/');await page.getByLabel('電子郵件',{exact:true}).fill(process.env.ERP_E2E_OPERATOR_EMAIL!);await page.getByLabel('密碼',{exact:true}).fill(process.env.ERP_E2E_OPERATOR_PASSWORD!);
 // 前一個測試刻意觸發登入限流，遇到 429 就依 Retry-After 等待後重試
 for(let attempt=0;attempt<4;attempt++){const response=page.waitForResponse(r=>r.url().endsWith('/api/session')&&r.request().method()==='POST');await page.getByRole('button',{name:'登入',exact:true}).click();const result=await response;if(result.status()===429){await page.waitForTimeout(Math.min(65,Number(result.headers()['retry-after']??60)+1)*1000);continue}expect(result.status()).toBe(200);break}
 await expect(page.getByRole('heading',{name:'庫存總覽',exact:true})).toBeVisible();
 await page.evaluate(()=>location.hash='/receipts');await expect(page.getByText(/第 1～20 筆，共/)).toBeVisible();await page.getByRole('button',{name:'下一頁'}).click();await expect(page.getByText(/第 21～40 筆，共/)).toBeVisible();
 await page.getByRole('button',{name:'只看待確認'}).click();await expect(page.getByText(/第 1～20 筆，共/)).toBeVisible();await page.getByLabel('日期排序').selectOption('oldest');await page.getByRole('button',{name:'套用篩選'}).click();await expect(page.getByRole('button',{name:'套用篩選'})).toBeEnabled();
 await page.getByRole('combobox',{name:'供應商',exact:true}).selectOption({label:'晨光咖啡原料'});await page.getByLabel('建立日期起').fill('1900-01-01');await page.getByLabel('建立日期迄').fill('1900-01-01');await page.getByRole('button',{name:'套用篩選'}).click();await expect(page.getByText('第 0～0 筆，共 0 筆')).toBeVisible();await page.getByLabel('建立日期起').fill('');await page.getByLabel('建立日期迄').fill('');await page.getByRole('button',{name:'套用篩選'}).click();await expect(page.locator('tbody tr a').first()).toBeVisible();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy();await page.screenshot({path:`${output}/orders-${info.project.name}.png`,fullPage:true});
 const number=await page.locator('tbody tr a').first().innerText();await page.evaluate(number=>location.hash='/receiving/'+number,number);const quantity=page.locator('#receive-0-quantity'),location=page.locator('#receive-0-location');
 await expect(quantity).toHaveAttribute('aria-required','true');await expect(location).toHaveAttribute('aria-required','true');await expect(page.locator('[id$="-condition"]').first()).toHaveAttribute('aria-required','true');

 const filters=page.getByRole('group',{name:'篩選點收品項'});
 const initial=await quantity.inputValue();await filters.getByRole('button',{name:/^相符 /}).click();await expect(quantity).toBeVisible();
 await quantity.fill(String(Number(initial)+1));await expect(page.getByRole('button',{name:/^確認入庫 [\d,]+ 件$/})).toBeDisabled();await expect(page.locator('#receive-guard')).toContainText('選好原因才能確認入庫');await expect(quantity).toBeVisible();await expect(quantity.locator('xpath=ancestor::*[@role="row"]')).toHaveClass(/has-diff/);
 await filters.getByRole('button',{name:/^相符 /}).click();await expect(quantity).toHaveCount(0);
 await filters.getByRole('button',{name:/^有差異 /}).click();await expect(quantity).toBeVisible();await quantity.fill(initial);
 await filters.getByRole('button',{name:/^有差異 /}).click();await expect(page.getByText('沒有符合的品項',{exact:true})).toBeVisible();
 await filters.getByRole('button',{name:/^全部 /}).click();await expect(quantity).toBeVisible();
 await quantity.fill('');await page.getByRole('button',{name:/^確認入庫 [\d,]+ 件$/}).click();await expect(quantity).toBeFocused();await expect(page.getByRole('alert')).toContainText('第 1 項');await quantity.fill('5');if(await page.locator('#receive-0-condition option[value=short]').count())await page.locator('#receive-0-condition').selectOption('short');else if(await page.locator('#receive-0-condition option[value=over]').count())await page.locator('#receive-0-condition').selectOption('over');await filters.getByRole('button',{name:/^相符 /}).click();await page.getByRole('button',{name:/^確認入庫 [\d,]+ 件$/}).click();await expect(location).toBeFocused();await expect(filters.getByRole('button',{name:/^全部 /})).toHaveAttribute('aria-pressed','true');await expect(page.getByRole('alert')).toContainText('請選擇儲位');expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBeTruthy();await page.screenshot({path:`${output}/receiving-error-${info.project.name}.png`,fullPage:true});
});
