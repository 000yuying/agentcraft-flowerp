import {test} from 'node:test';
import assert from 'node:assert/strict';

test('登入資料同分頁恢復、登出及 401 清除，保留待確認內容',async()=>{
 const values=new Map<string,string>();
 const originalStorage=Object.getOwnPropertyDescriptor(globalThis,'sessionStorage');
 const originalFetch=globalThis.fetch;
 Object.defineProperty(globalThis,'sessionStorage',{configurable:true,value:{getItem:(key:string)=>values.get(key)??null,setItem:(key:string,value:string)=>values.set(key,value),removeItem:(key:string)=>values.delete(key)}});
 try {
  const first=await import('../../src/workspace.ts');
  const session={token:'synthetic-token',expires_at:new Date(Date.now()+3600000).toISOString(),user:{id:1,name:'合成帳號',role:'operator',role_name:'入庫員'},permissions:['receipts.view','receipts.edit']};
  first.workspace.session=session;
  assert.equal(JSON.parse(values.get('flowerp.session')!).token,session.token);
  const modulePath='../../src/workspace.ts?reload';
  const restored=await import(modulePath);
  assert.equal(restored.workspace.session.token,session.token);
  restored.workspace.session=null;
  assert.equal(values.has('flowerp.session'),false);
  restored.workspace.session=session;
  values.set('flowerp.pending.order.1','待確認內容');
  globalThis.fetch=async()=>new Response('',{status:401});
  await assert.rejects(restored.api('/products'));
  assert.equal(restored.workspace.session,null);
  assert.equal(values.has('flowerp.session'),false);
  assert.equal(restored.workspace.error,'登入已過期，請重新登入');
  assert.equal(values.get('flowerp.pending.order.1'),'待確認內容');
 }finally {
  globalThis.fetch=originalFetch;
  if(originalStorage)Object.defineProperty(globalThis,'sessionStorage',originalStorage);
  else Reflect.deleteProperty(globalThis,'sessionStorage');
 }
});
