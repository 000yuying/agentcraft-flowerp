import {test} from 'node:test';
import assert from 'node:assert/strict';
import {request,describeLoginError,ApiError} from '../../src/api.ts';
test('登入錯誤區分帳密、限流與無 JSON 的服務錯誤',async()=>{
 const original=globalThis.fetch;
 try{
 for(const status of [401,429,503]){
 globalThis.fetch=async()=>new Response('非 JSON',{status,headers:{'Retry-After':'37'}});
 try{await request('/session',null,'POST',{});assert.fail()}catch(e){const message=describeLoginError(e);assert.match(message,status===401?/電子郵件或密碼不正確/:status===429?/等待 37 秒/:/檢查網路/)}
 }
 assert.match(describeLoginError(new ApiError(429,'failed')),/稍候/);
 assert.match(describeLoginError(new TypeError('offline')),/檢查網路/);
 }finally{globalThis.fetch=original}
});
