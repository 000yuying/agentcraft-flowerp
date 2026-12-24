import {test} from 'node:test';
import assert from 'node:assert/strict';
import {ApiError,request} from '../../src/api.ts';
import {applyPrices,describePurchaseError,groupBySupplier,parseItems,purchaseBody,totals,validatePurchase} from '../../src/lib/purchases.ts';

test('採購金額與後端相同：稅額四捨五入，未填完的品項不計',()=>{
 assert.deepEqual(totals([{product_id:1,quantity:30,unit_price:380},{product_id:2,quantity:1,unit_price:10},{product_id:3,quantity:5,unit_price:''}]),{subtotal:11410,tax:571,total:11981});
 assert.deepEqual(totals([{product_id:1,quantity:1.5,unit_price:100},{product_id:2,quantity:'',unit_price:100}]),{subtotal:0,tax:0,total:0});
});

test('草稿可以不填單價，送出核准時必填',()=>{
 const lines=[{product_id:1,quantity:2,unit_price:'' as const}];
 assert.equal(validatePurchase(1,lines,false),'');
 assert.match(validatePurchase(1,lines,true),/第 1 列：送出核准前要填單價/);
 assert.match(validatePurchase(0,lines,false),/供應商/);
 assert.match(validatePurchase(1,[],false),/至少/);
 assert.match(validatePurchase(1,[{product_id:0,quantity:1,unit_price:1}],false),/選擇商品/);
 assert.match(validatePurchase(1,[{product_id:1,quantity:0,unit_price:1}],false),/數量/);
 assert.match(validatePurchase(1,[{product_id:1,quantity:1,unit_price:1.5}],false),/單價須為/);
 assert.match(validatePurchase(1,[...lines,...lines],false),/重複/);
 assert.deepEqual(purchaseBody({supplier_id:1,urgent:false,expected_date:'',note:'',lines}).lines,[{product_id:1,quantity:2,unit_price:null}]);
});

test('勾選的商品依供應商分成不同採購單，連結可以還原',()=>{
 const groups=groupBySupplier([{id:3,suggested_quantity:'20',supplier_id:7,supplier_name:'甲'},{id:4,suggested_quantity:'0',supplier_id:7,supplier_name:'甲'},{id:5,suggested_quantity:'8',supplier_id:null,supplier_name:null}]);
 assert.deepEqual(groups.map(g=>[g.name,g.count]),[['甲',2],['未指定供應商',1]]);
 assert.deepEqual(parseItems(groups[0]!.href.split('?')[1]!),{supplier:7,lines:[{product_id:3,quantity:20,unit_price:''},{product_id:4,quantity:1,unit_price:''}]});
});

test('網址內容不合法時忽略，不會帶出錯誤品項',()=>{
 assert.deepEqual(parseItems('supplier=-1&items=3:2,3:9,0:1,a:b,5:0,6'),{supplier:0,lines:[{product_id:3,quantity:2,unit_price:''}]});
 assert.equal(parseItems('items='+Array.from({length:60},(_,i)=>`${i+1}:1`).join(',')).lines.length,50);
});

test('錯誤代碼轉成看得懂的說明，非 JSON 也有訊息',async()=>{
 const original=globalThis.fetch;
 try{
  for(const [body,pattern] of [['{"message":"self_approval"}',/自己建立/],['<html>',/尚無法確認結果/]] as const){
   globalThis.fetch=async()=>new Response(body,{status:403});
   await assert.rejects(request('/purchase-orders/1/approval','t','POST',{}),error=>{assert.ok(error instanceof ApiError);assert.match(describePurchaseError(error),pattern);return true});
  }
 }finally{globalThis.fetch=original}
});

test('換供應商只更新系統帶入的進價，保留自己填的單價',()=>{
 const auto=new Map<number,number>(),lines=[{product_id:1,quantity:1,unit_price:'' as const},{product_id:2,quantity:1,unit_price:50}] as Parameters<typeof applyPrices>[0];
 applyPrices(lines,new Map([[1,120],[2,30]]),auto);assert.deepEqual(lines.map(l=>l.unit_price),[120,50]);
 applyPrices(lines,new Map([[2,40]]),auto);assert.deepEqual(lines.map(l=>l.unit_price),['',50]);
 applyPrices(lines,new Map([[1,110]]),auto);assert.deepEqual(lines.map(l=>l.unit_price),[110,50]);
});
