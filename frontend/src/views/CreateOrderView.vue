<script setup lang="ts">
import {offline} from '../lib/network';
import { Plus } from '@lucide/vue';
import {computed,ref} from 'vue';
import type {Order} from '../api';
import {workspace as w,api,fail,can,readPending,savePending,refresh,type Pending} from '../workspace';
import {formatNumber as fmt,validateLines} from '../lib/inventory';
interface Input {supplier_id:number;supplier_reference:string;note:string;lines:{product_id:number;expected_quantity:number}[]}
const form=ref<Input>({supplier_id:0,supplier_reference:'',note:'',lines:[{product_id:0,expected_quantity:1}]});
const pending=ref<Pending<Input>|null>(null),busy=ref(false),error=ref('');
try{pending.value=readPending<Input>('order');if(pending.value)form.value=JSON.parse(JSON.stringify(pending.value.body))}catch{error.value='先前待確認內容無法讀取，請先聯絡管理人員查核，避免重複建立。'}
const blocked=computed(()=>busy.value||!!pending.value);
const total=computed(()=>form.value.lines.reduce((sum,line)=>sum+(Number.isInteger(line.expected_quantity)?BigInt(line.expected_quantity):0n),0n));
async function submit(){
 if(offline.value||!can('receipts.edit')||busy.value)return;error.value='';
 if(!pending.value){error.value=validateLines(form.value.lines);if(!form.value.supplier_id)error.value='請選擇供應商。';if(error.value)return;
  const operation={key:crypto.randomUUID(),body:JSON.parse(JSON.stringify(form.value)) as Input};
  try{savePending('order',operation);pending.value=operation}catch{error.value='瀏覽器無法暫存重試資料，請允許此網站使用工作階段儲存後再試。';return}
 }
 busy.value=true;
 try{const response=await api<{data:Order}>('/receipt-orders','POST',pending.value!.body,pending.value!.key);savePending('order',null);pending.value=null;location.hash='/receipts/'+response.data.id;await refresh()}catch(e){fail(e)}finally{busy.value=false}
}
</script>
<template><div v-if="!can('receipts.edit')" class="card empty"><h2>此帳號只能檢視</h2><p>請由入庫員建立預計入庫單。</p><a href="#/receipts">查看入庫單</a></div><template v-else><div class="page-intro"><h2>建立預計入庫單</h2><p>先記錄預計到貨；此步驟不增加庫存，實際數量於點收時確認。</p></div><p v-if="pending" class="notice warning" role="status">有一筆建立結果待確認。請使用原內容重試；若需重新登入，請使用同一操作者帳號。</p><p v-if="error" role="alert" class="notice danger">{{error}}</p><form class="stack" @submit.prevent="submit"><section class="card stack"><h2>單據資料</h2><div class="fields-two"><label>供應商＊<select v-model.number="form.supplier_id" :disabled="blocked" required><option :value="0" disabled>請選擇供應商</option><option v-for="s in w.suppliers" :key="s.id" :value="s.id">{{s.name}}</option></select></label><label>供應商單號<input v-model="form.supplier_reference" :disabled="blocked" maxlength="64" placeholder="可作為掃描查詢的識別碼"></label></div><label>備註<textarea v-model="form.note" :disabled="blocked" rows="3" maxlength="500" placeholder="填寫包裝或到貨注意事項"></textarea></label></section>
 <section class="card stack"><div class="row between"><h2>預計到貨品項</h2><button type="button" :disabled="blocked||form.lines.length>=50" @click="form.lines.push({product_id:0,expected_quantity:1})"><Plus :stroke-width="1.8" aria-hidden="true" /> 新增品項</button></div><div class="table-wrap order-lines" role="region" aria-label="預計入庫品項" tabindex="0"><table><thead><tr><th>商品</th><th class="number">目前庫存</th><th>預計數量</th><th>操作</th></tr></thead><tbody><tr v-for="(line,i) in form.lines" :key="i"><td><label><span class="sr-only line-label">第 {{i+1}} 列商品</span><select v-model.number="line.product_id" :disabled="blocked" required><option :value="0" disabled>請選擇商品</option><option v-for="p in w.products" :key="p.id" :value="p.id" :disabled="form.lines.some((l,j)=>j!==i&&l.product_id===p.id)">{{p.sku}} · {{p.name}}</option></select></label></td><td class="number"><span class="mobile-stock-label" aria-hidden="true">目前庫存 </span>{{fmt(w.products.find(p=>p.id===line.product_id)?.stock??'0')}}</td><td><label><span class="sr-only line-label">第 {{i+1}} 列預計數量</span><input v-model.number="line.expected_quantity" type="number" min="1" max="1000000" step="1" :disabled="blocked" required></label></td><td><button type="button" :aria-label="`刪除第 ${i+1} 列`" :disabled="blocked||form.lines.length===1" @click="form.lines.splice(i,1)">刪除</button></td></tr></tbody></table></div><div class="row between"><p class="muted">最多 50 列，同一商品不可重複。</p><p>合計 <strong>{{form.lines.length}}</strong> 項 · <strong>{{fmt(total)}}</strong> 件</p></div></section><div class="row between"><a href="#/receipts">返回入庫單列表</a><button type="submit" class="primary" :disabled="offline||busy||!w.suppliers.length">{{busy?'建立中…':pending?'以原內容重試建立':'建立預計入庫單'}}</button></div></form></template></template>

<style scoped>
.mobile-stock-label {
  display:none;
}
@media(max-width:639px) {
  .order-lines table {
    min-width:0;
    white-space:normal;
  }
  .order-lines thead {
    position:absolute;
    width:1px;
    height:1px;
    overflow:hidden;
    clip-path:inset(50%);
  }
  .order-lines table,.order-lines tbody,.order-lines tr,.order-lines td {
    display:block;
    width:100%;
  }
  .order-lines tr + tr {
    border-top:var(--ac-border-width) solid var(--ac-border);
    margin-top:var(--ac-space-4);
    padding-top:var(--ac-space-4);
  }
  .order-lines td {
    padding:var(--ac-space-2) 0;
    border-bottom:0;
    text-align:left;
  }
  .line-label {
    position:static;
    width:auto;
    height:auto;
    margin:0;
    overflow:visible;
    clip-path:none;
    white-space:normal;
  }
  .mobile-stock-label {
    display:inline;
  }
}
</style>
