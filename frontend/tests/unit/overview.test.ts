import {test} from 'node:test';
import assert from 'node:assert/strict';
import {overviewPath,searchOverview,selectedQuantity,createOverviewLoader} from '../../src/lib/overview.ts';
import type {InventoryOverviewProduct,InventoryOverviewResponse} from '../../src/api.ts';
const product:InventoryOverviewProduct={id:1,name:'咖啡',sku:'CF-A',stock:'20',reorder_level:'20',in_transit:'8',suggested_quantity:'9007199254740993',low_stock:true,supplier_id:null,supplier_name:null};
const response:InventoryOverviewResponse={data:[product],pagination:{page:1,per_page:50,total:1}};
test('全部及含等於的篩選使用後端參數，無前端門檻計算',()=>{
 assert.equal(overviewPath('all',2),'/inventory-overview?page=2&limit=50');
 assert.equal(overviewPath('low',1),'/inventory-overview?page=1&limit=50&low_stock=true');
 assert.equal(overviewPath('enough',1),'/inventory-overview?page=1&limit=50&low_stock=false');
});
test('搜尋名稱及 SKU、空結果；選取總量使用回傳值與精確整數',()=>{
 assert.deepEqual(searchOverview([product],' cf-a '),[product]);assert.deepEqual(searchOverview([product],'咖啡'),[product]);assert.deepEqual(searchOverview([product],'不存在'),[]);
 assert.equal(selectedQuantity([product,{...product,id:2,suggested_quantity:'2'}],[1,2]),'9007199254740995');assert.equal(selectedQuantity([product],[]),'0');assert.equal(selectedQuantity([product],[99]),'0');
});
test('載入成功、空資料、網路／HTTP 失敗均結束載入且不保留舊庫存',async()=>{
 for(const outcome of [response,{...response,data:[]},new Error('network'),new Error('500')]){
  const updates:unknown[]=[];const load=createOverviewLoader(async()=>{if(outcome instanceof Error)throw outcome;return outcome});
  await load('all',1,(data,error)=>updates.push([data,error]));
  assert.deepEqual(updates[0],[null,null]);assert.deepEqual(updates[1],outcome instanceof Error?[null,outcome]:[outcome,null]);
 }
});
test('快速切換篩選時，較舊成功及失敗回應不覆蓋新查詢',async()=>{
 for(const rejectOld of [false,true]){
  let resolveOld!:(value:InventoryOverviewResponse)=>void,reject!:(error:Error)=>void;
  const old=new Promise<InventoryOverviewResponse>((resolve,failure)=>{resolveOld=resolve;reject=failure});let calls=0;
  const load=createOverviewLoader(()=>++calls===1?old:Promise.resolve(response));const updates:unknown[]=[];
  const first=load('all',1,(data,error)=>updates.push([data,error]));await load('low',1,(data,error)=>updates.push([data,error]));
  if(rejectOld)reject(new Error('old'));else resolveOld({...response,data:[]});await first;
  assert.equal(updates.length,3);assert.deepEqual(updates.at(-1),[response,null]);
 }
});
