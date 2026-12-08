import {test} from 'node:test';
import assert from 'node:assert/strict';
import {ApiError,request} from '../../src/api.ts';

test('401 即使沒有 JSON 仍回報驗證失效',async()=>{
 const original=globalThis.fetch;
 globalThis.fetch=async()=>new Response('',{status:401});
 try {await assert.rejects(request('/products','synthetic-token'),(error:unknown)=>error instanceof ApiError&&error.status===401)}
 finally {globalThis.fetch=original}
});
