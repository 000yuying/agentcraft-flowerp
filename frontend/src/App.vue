<script setup lang="ts">
import {computed,ref} from 'vue';
import {ApiError,describeError,request,type Product,type Receipt,type Session} from './api';
const email=ref(''),password=ref(''),session=ref<Session|null>(null),products=ref<Product[]>([]);
const selected=ref<number|null>(null),quantity=ref(1),busy=ref(false),error=ref(''),updated=ref('');
const completed=ref<Receipt|null>(null);
type Pending={product_id:number;quantity:number;key:string};
const pending=ref<Pending|null>(null);
const canReceive=computed(()=>session.value?.user.role==='operator');
const storageKey=()=>`flowerp.pending.receipt.${session.value!.user.id}`;
function savePending(value:Pending|null){
 if(value)sessionStorage.setItem(storageKey(),JSON.stringify(value));else sessionStorage.removeItem(storageKey());
 pending.value=value;
}
async function loadProducts(){
 const result=await request<{data:Product[]}>('/products',session.value!.token);
 products.value=result.data;updated.value=new Date().toLocaleString('zh-TW');
 if(selected.value===null)selected.value=result.data[0]?.id??null;
}
async function login(){
 busy.value=true;error.value='';
 try{
  session.value=await request<Session>('/session',null,'POST',{email:email.value,password:password.value});
  password.value='';completed.value=null;
  const saved=sessionStorage.getItem(storageKey());
  pending.value=null;
  if(saved){
   try{
    const item=JSON.parse(saved);
    if(Number.isSafeInteger(item.product_id)&&Number.isInteger(item.quantity)&&item.quantity>=1&&item.quantity<=1000000&&typeof item.key==='string'&&item.key.length>=8&&item.key.length<=128){pending.value=item;selected.value=item.product_id;quantity.value=item.quantity}
   }catch{error.value='先前待確認資料無法讀取，請先聯絡管理人員查核入庫紀錄。'}
  }
  await loadProducts();
 }catch(cause){error.value=describeError(cause)}finally{busy.value=false}
}
async function logout(){
 busy.value=true;error.value='';
 try{await request('/session',session.value!.token,'DELETE');session.value=null;products.value=[];completed.value=null;pending.value=null;selected.value=null}
 catch(cause){error.value=describeError(cause);if(cause instanceof ApiError&&cause.status===401)session.value=null}
 finally{busy.value=false}
}
async function refresh(){
 busy.value=true;error.value='';try{await loadProducts()}catch(cause){handleAuthenticatedError(cause)}finally{busy.value=false}
}
function handleAuthenticatedError(cause:unknown){
 error.value=describeError(cause);
 if(cause instanceof ApiError&&cause.status===401){session.value=null;products.value=[];completed.value=null}
}
async function receive(){
 if(!session.value||!canReceive.value||busy.value||completed.value)return;
 error.value='';busy.value=true;
 try{
  if(!pending.value){
   if(selected.value===null||!Number.isInteger(quantity.value)||quantity.value<1||quantity.value>1000000)throw new ApiError(422,'invalid_receipt');
   savePending({product_id:selected.value,quantity:quantity.value,key:crypto.randomUUID()});
  }
  const operation=pending.value!;
  const response=await request<{data:Receipt}>('/receipts',session.value.token,'POST',{product_id:operation.product_id,quantity:operation.quantity},operation.key);
  completed.value=response.data;savePending(null);
  try{await loadProducts()}catch{error.value='入庫已完成，但商品列表更新失敗。請重新查詢庫存，無須再入庫。'}
 }catch(cause){
  handleAuthenticatedError(cause);
 }finally{busy.value=false}
}
function nextReceipt(){completed.value=null;quantity.value=1;error.value=''}
</script>
<template>
 <a class="skip" href="#main">跳至主要內容</a>
 <main id="main" tabindex="-1">
  <header><p class="eyebrow">FlowERP</p><h1>進貨入庫</h1><p>記錄商品到貨，確認後端庫存與入庫結果。</p></header>
  <p v-if="error" role="alert" class="error">{{error}}</p>
  <section v-if="!session" aria-labelledby="login-title">
   <h2 id="login-title">登入</h2><p>請使用管理人員建立的帳號，系統沒有預設帳密。</p>
   <form @submit.prevent="login">
    <label>電子郵件<input v-model="email" type="email" autocomplete="username" required maxlength="255"></label>
    <label>密碼<input v-model="password" type="password" autocomplete="current-password" required></label>
    <button :disabled="busy">{{busy?'處理中…':'登入'}}</button>
   </form>
  </section>
  <template v-else>
   <section class="identity"><p>{{session.user.name}} · {{canReceive?'入庫員':'檢視者'}}</p><button type="button" :disabled="busy" @click="logout">登出</button></section>
   <section aria-labelledby="products-title"><div class="section-heading"><h2 id="products-title">商品庫存</h2><button type="button" :disabled="busy" @click="refresh">重新查詢庫存</button></div>
    <p>最後查詢：{{updated||'尚未取得'}}</p>
    <ul class="products"><li v-for="product in products" :key="product.id"><h3>{{product.name}}</h3><p>商品編號：{{product.sku}}</p><p>後端庫存：<strong>{{product.stock}}</strong></p></li></ul>
    <p v-if="products.length===0">尚未取得商品，請確認管理人員已建立商品或重新查詢。</p>
   </section>
   <section v-if="canReceive" aria-labelledby="receipt-title"><h2 id="receipt-title">新增入庫</h2>
    <div v-if="completed" role="status"><h3>入庫完成</h3><p>入庫單號：{{completed.id}}</p><p>入庫數量：{{completed.quantity}}；本筆完成後庫存：{{completed.stock_after}}</p><button type="button" @click="nextReceipt">新增另一筆入庫</button></div>
    <form v-else @submit.prevent="receive">
     <p v-if="pending" class="notice" role="status">有一筆結果待確認。重試會使用原識別碼，確認前保持商品及數量不變。若需重新登入，請使用同一操作者帳號。</p>
     <label>商品<select v-model="selected" :disabled="busy||!!pending" required><option v-for="product in products" :key="product.id" :value="product.id">{{product.sku}} · {{product.name}}</option></select></label>
     <label>入庫數量<input v-model.number="quantity" type="number" min="1" max="1000000" step="1" :disabled="busy||!!pending" required></label>
     <p>每次可入庫 1～1,000,000 件；庫存由後端計算。</p>
     <button :disabled="busy||products.length===0">{{busy?'處理中…':pending?'重試確認入庫':'確認入庫'}}</button>
    </form>
   </section>
   <section v-else><h2>檢視模式</h2><p>此帳號可以查詢庫存，無法新增入庫。</p></section>
  </template>
 </main>
</template>
