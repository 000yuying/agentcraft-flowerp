import {test} from 'node:test';
import assert from 'node:assert/strict';
import {offline,reconnected,updateNetwork} from '../../src/lib/network.ts';
test('離線與重連只更新網路提示，不聲稱同步；重複 online 不製造重連',()=>{
 const original=Object.getOwnPropertyDescriptor(navigator,'onLine');
 try{
  offline.value=false;reconnected.value=false;
  Object.defineProperty(navigator,'onLine',{value:true,configurable:true});updateNetwork();assert.equal(reconnected.value,false);
  Object.defineProperty(navigator,'onLine',{value:false,configurable:true});updateNetwork();assert.equal(offline.value,true);assert.equal(reconnected.value,false);
  Object.defineProperty(navigator,'onLine',{value:true,configurable:true});updateNetwork();assert.equal(offline.value,false);assert.equal(reconnected.value,true);
  Object.defineProperty(navigator,'onLine',{value:false,configurable:true});updateNetwork();assert.equal(reconnected.value,false);
 }finally{if(original)Object.defineProperty(navigator,'onLine',original);else Reflect.deleteProperty(navigator,'onLine');offline.value=false;reconnected.value=false}
});
