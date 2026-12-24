import {test} from 'node:test';
import assert from 'node:assert/strict';
import {ApiError,request} from '../../src/api.ts';
test('讀取錯誤保留 HTTP 狀態，供錯誤頁分類且不捏造追蹤碼',async()=>{
 const original=globalThis.fetch;
 try{for(const status of [403,500,503]){
  globalThis.fetch=async()=>new Response('{}',{status});
  await assert.rejects(request('/dashboard',null),(error:unknown)=>error instanceof ApiError&&error.status===status&&error.message==='request_failed');
 }}finally{globalThis.fetch=original}
});
test('首次讀取區分 403／5xx／網路錯誤，重試恢復且只發 GET',async()=>{
 const originalFetch=globalThis.fetch;
 const storage=Object.getOwnPropertyDescriptor(globalThis,'sessionStorage');
 Object.defineProperty(globalThis,'sessionStorage',{configurable:true,value:{getItem:()=>null,removeItem:()=>{},setItem:()=>{}}});
 try{
  const path='../../src/workspace.ts?error-pages';
  const {workspace,refresh}=await import(path);
  workspace.session={token:'t',expires_at:'',user:{id:1,name:'合成帳號',role:'operator',role_name:'入庫員'},permissions:['inventory.view','dashboard.view']};
  for(const [status,expected] of [[403,'403'],[500,'500'],[503,'500'],[429,null],[0,null]]){
   globalThis.fetch=async(_input,init)=>{assert.equal(init?.method,'GET');if(status===0)throw new TypeError('network');return new Response('',{status:Number(status)})};
   await refresh();assert.equal(workspace.refreshFailure,expected);assert.equal(workspace.busy,false);assert.equal(workspace.loading,false);
  }
  globalThis.fetch=async()=>new Response('',{status:403});
  await refresh();assert.match(workspace.error,/沒有查看這些資料的權限/);
  globalThis.fetch=async()=>new Response('',{status:500});
  await refresh();assert.equal(workspace.refreshFailure,'500');assert.notEqual(workspace.error,'');
  globalThis.fetch=async(_input,init)=>{assert.equal(init?.method,'GET');return new Response(JSON.stringify({data:[],counts:{all:0,pending:0,received:0}}))};
  const retrying=refresh();
  // 重試尚未有結果前保留原錯誤分類，錯誤頁才不會閃換。
  assert.equal(workspace.refreshFailure,'500');assert.equal(workspace.busy,true);assert.equal(workspace.error,'');
  await retrying;assert.equal(workspace.refreshFailure,null);assert.equal(workspace.error,'');assert.deepEqual(workspace.products,[]);
 }finally{
  globalThis.fetch=originalFetch;
  if(storage)Object.defineProperty(globalThis,'sessionStorage',storage);else Reflect.deleteProperty(globalThis,'sessionStorage');
 }
});
test('只查目前職位看得到的資料，沒有儀表板權限也能使用',async()=>{
 const originalFetch=globalThis.fetch,storage=Object.getOwnPropertyDescriptor(globalThis,'sessionStorage');
 Object.defineProperty(globalThis,'sessionStorage',{configurable:true,value:{getItem:()=>null,removeItem:()=>{},setItem:()=>{}}});
 try{
  const path='../../src/workspace.ts?permissions',{workspace,refresh,can}=await import(path),called:string[]=[];
  workspace.session={token:'t',expires_at:'',user:{id:1,name:'合成帳號',role:'purchaser',role_name:'採購'},permissions:['inventory.view','suppliers.view','purchase_orders.view']};
  globalThis.fetch=async input=>{called.push(String(input));return new Response(JSON.stringify({data:[]}))};
  await refresh();
  assert.deepEqual(called.sort(),['/api/products','/api/storage-locations','/api/suppliers']);
  assert.equal(workspace.ready,true);assert.equal(workspace.dashboard,null);assert.equal(can('purchase_orders.approve'),false);
 }finally{
  globalThis.fetch=originalFetch;
  if(storage)Object.defineProperty(globalThis,'sessionStorage',storage);else Reflect.deleteProperty(globalThis,'sessionStorage');
 }
});
