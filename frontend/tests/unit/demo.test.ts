import {test} from 'node:test';
import assert from 'node:assert/strict';
import {loadDemo,demoNotice} from '../../src/lib/demo.ts';

async function withFetch(response:()=>Response|Promise<Response>,run:()=>Promise<void>){
 const original=globalThis.fetch;globalThis.fetch=async()=>response();
 try{await run()}finally{globalThis.fetch=original}
}

test('示範模式關閉（404）或連線失敗時不顯示示範資訊',async()=>{
 await withFetch(()=>new Response(JSON.stringify({message:'Not Found'}),{status:404}),async()=>assert.equal(await loadDemo(),null));
 await withFetch(()=>{throw new TypeError('offline')},async()=>assert.equal(await loadDemo(),null));
});

test('示範模式開啟時回傳帳號與重置間隔',async()=>{
 const body={demo:true,reset_minutes:60,accounts:[{email:'operator@test.com',role:'operator',label:'入庫員'},{email:'viewer@test.com',role:'viewer',label:'檢視者'}],password:'synthetic-demo-pass'};
 await withFetch(()=>new Response(JSON.stringify(body),{status:200}),async()=>{const info=await loadDemo();assert.equal(info?.accounts.length,2);assert.equal(info?.password,'synthetic-demo-pass')});
 assert.equal(demoNotice(60),'這是示範環境，資料每 60 分鐘重置；請勿輸入真實資料。');
});
