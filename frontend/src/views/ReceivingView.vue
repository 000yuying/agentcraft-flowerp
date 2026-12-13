<script setup lang="ts">
import {computed,nextTick,onMounted,ref} from 'vue';
import type {Order} from '../api';
import {workspace as w,api,fail,operator,readPending,savePending,refresh,type Pending} from '../workspace';
import {formatNumber as fmt,stockAfter} from '../lib/inventory';
const props=defineProps<{number:string}>();
interface Line {line_id:number;received_quantity:number;location_id:number;condition:string}
interface Receive {id:number;lines:Line[]}
const code=ref(props.number),input=ref<HTMLInputElement|null>(null),order=ref<Order|null>(null),lines=ref<Line[]>([]),location=ref(0),busy=ref(false),error=ref(''),success=ref(false),pending=ref<Pending<Receive>|null>(null),ready=ref(false);
const readonly=computed(()=>order.value?.status==='received');
const locked=computed(()=>readonly.value||!!pending.value||busy.value||!operator());
const total=computed(()=>lines.value.reduce((n,l)=>n+(Number.isSafeInteger(l.received_quantity)?BigInt(l.received_quantity):0n),0n));
const expected=computed(()=>order.value?.lines.reduce((sum,line)=>sum+BigInt(line.expected_quantity),0n)??0n);
const usable=computed(()=>lines.value.reduce((n,l)=>n+(l.condition!=='item_damaged'&&Number.isSafeInteger(l.received_quantity)?BigInt(l.received_quantity):0n),0n));
function preview(index:number){const line=lines.value[index],original=order.value?.lines[index];if(!line||!original)return '—';if(readonly.value)return original.stock_after??'—';try{return fmt(stockAfter(original.stock,line.received_quantity,line.condition))}catch{return '請確認數量'}}
async function lookup(){
 if(!code.value.trim()||busy.value)return;error.value='';success.value=false;ready.value=false;busy.value=true;order.value=null;
 try{const response=await api<{data:Order}>('/receipt-orders/lookup?code='+encodeURIComponent(code.value.trim()));order.value=response.data;
  lines.value=order.value.lines.map(l=>({line_id:l.id,received_quantity:Number(l.received_quantity??l.expected_quantity),location_id:l.location_id??0,condition:l.condition??'good'}));
  const saved=readPending<Receive>('receive');pending.value=saved?.body.id===order.value.id?saved:null;if(pending.value)lines.value=pending.value.body.lines.map(l=>({...l}));
 }catch(e){fail(e)}finally{busy.value=false}
}
function apply(){if(location.value)for(const l of lines.value)l.location_id=location.value;ready.value=false}
const invalid=ref('');
function validate(){
 invalid.value='';
 for(const [i,l] of lines.value.entries()){
  const field=!Number.isInteger(l.received_quantity)||l.received_quantity<0||l.received_quantity>1000000?'quantity':!w.locations.some(v=>v.id===l.location_id)?'location':!['good','box_damaged','item_damaged'].includes(l.condition)?'condition':'';
  if(field){invalid.value=`receive-${i}-${field}`;error.value=`第 ${i+1} 項「${order.value?.lines[i]?.name}」：${field==='quantity'?'實收數量必須為 0～1,000,000 的整數':field==='location'?'請選擇儲位':'請選擇有效品況'}。`;ready.value=false;void nextTick(()=>document.getElementById(invalid.value)?.focus());return false}
 }
 return true;
}
function review(){error.value='';if(validate())ready.value=true}
async function receive(){
 if(!order.value||!operator()||busy.value)return;error.value='';if(!validate())return;
 if(!pending.value){const existing=readPending<Receive>('receive');if(existing&&existing.body.id!==order.value.id){error.value='另一張入庫單仍有點收結果待確認，請先完成該單原內容重試。';return}
  const operation={key:crypto.randomUUID(),body:{id:order.value.id,lines:lines.value.map(l=>({...l}))}};try{savePending('receive',operation);pending.value=operation}catch{error.value='無法保存重試內容，請允許工作階段儲存後再試。';return}}
 busy.value=true;
 try{const response=await api<{data:Order}>(`/receipt-orders/${order.value.id}/receive`,'POST',{lines:pending.value!.body.lines});order.value=response.data;savePending('receive',null);pending.value=null;success.value=true;ready.value=false;await refresh()}catch(e){fail(e)}finally{busy.value=false}
}
onMounted(async()=>{await nextTick();input.value?.focus();if(props.number)await lookup();else{try{const saved=readPending<Receive>('receive');if(saved){const o=await api<{data:Order}>('/receipt-orders/'+saved.body.id);code.value=o.data.number;await lookup()}}catch(e){fail(e)}}});
</script>
<template><div class="page-intro"><h2>點收入庫</h2><p>輸入或掃描單號，帶出預計到貨內容，依實際數量完成入庫。</p></div><section class="card"><form class="row lookup" @submit.prevent="lookup"><label class="grow">輸入或掃描入庫單號／供應商單號<input ref="input" v-model="code" maxlength="128" placeholder="例如 IN-20261207-0001 或 SUP-…" required></label><button class="primary" :disabled="busy">{{busy?'查詢中…':'查詢'}}</button></form></section><p v-if="error" id="receiving-error" role="alert" class="notice danger">{{error}}</p><p v-if="success" role="status" class="notice success"><strong>入庫完成</strong>，實際數量已入帳。以下顯示每個品項完成時的庫存。</p><p v-if="pending" role="status" class="notice warning">這張單據的點收結果待確認；已保存原內容，請以原內容重試，不會重複加庫存。</p>
 <section v-if="order" class="card stack"><div class="row between"><div class="stack"><div class="row"><span class="badge" :class="readonly?'success':'info'">{{readonly?'已入庫':'待確認'}}</span><span class="muted">{{order.number}}</span></div><div><h2>{{order.supplier_name}}</h2><p class="muted">供應商單號：{{order.supplier_reference||'未填寫'}}</p></div></div><a :href="'#/receipts/'+order.id">查看單據明細 →</a></div><p v-if="order.note" class="notice warning">{{order.note}}</p><hr class="divider"><div><h2>{{readonly?'點收結果':'點收並確認'}}</h2><p class="muted">以實際點收數量入帳，不以預計數量。品項損壞只保留紀錄，不加入可用庫存。</p></div><p v-if="!operator()" class="notice info">此帳號只能檢視，請由入庫員執行點收。</p>
 <div v-if="!readonly&&operator()" class="row"><label>儲位<select v-model.number="location" :disabled="locked"><option :value="0">選擇要套用的儲位</option><option v-for="l in w.locations" :key="l.id" :value="l.id">{{l.code}} · {{l.zone}}</option></select></label><button :disabled="locked||!location" @click="apply">全部套用</button></div>
 <article v-for="(original,i) in order.lines" :key="original.id" class="card line-card"><div class="row between"><div class="grow"><h3>{{original.name}}</h3><p class="small muted">{{original.sku}}</p></div><div class="number"><p class="small muted">預計數量</p><strong class="large">{{fmt(original.expected_quantity)}}</strong></div></div><div v-if="lines[i]" class="fields"><label>實收數量＊<input :id="`receive-${i}-quantity`" aria-required="true" :aria-describedby="invalid?'receiving-error':undefined" :aria-invalid="invalid===`receive-${i}-quantity`" v-model.number="lines[i]!.received_quantity" :aria-label="`${original.name}實收數量`" type="number" min="0" max="1000000" step="1" required :disabled="locked" @input="ready=false"></label><label>儲位＊<select :id="`receive-${i}-location`" aria-required="true" :aria-describedby="invalid?'receiving-error':undefined" required :aria-invalid="invalid===`receive-${i}-location`" v-model.number="lines[i]!.location_id" :aria-label="`${original.name}儲位`" :disabled="locked" @change="ready=false"><option :value="0">請選擇儲位</option><option v-for="l in w.locations" :key="l.id" :value="l.id">{{l.code}} · {{l.zone}}</option></select></label><label>品況＊<select :id="`receive-${i}-condition`" aria-required="true" :aria-describedby="invalid?'receiving-error':undefined" required :aria-invalid="invalid===`receive-${i}-condition`" v-model="lines[i]!.condition" :aria-label="`${original.name}品況`" :disabled="locked" @change="ready=false"><option value="good">良品</option><option value="box_damaged">外箱破損</option><option value="item_damaged">品項損壞</option></select></label></div><div class="row between stock-preview"><p>{{readonly?'本筆完成後庫存':'入庫後庫存預估'}}：<strong class="number">{{preview(i)}}</strong><span v-if="lines[i]?.condition==='item_damaged'" class="muted"> · 品項損壞，不加入可用庫存</span></p><span v-if="Number(original.expected_quantity)!==lines[i]?.received_quantity" class="badge warning">與預計不符</span></div></article>
 <div v-if="(!readonly||pending)&&operator()" class="stack"><div v-if="ready||pending" class="notice info" role="status"><h3>確認前摘要</h3><dl class="fields">
  <div><dt>預計</dt><dd>{{fmt(expected)}} 件</dd></div>
  <div><dt>實收</dt><dd>{{fmt(total)}} 件</dd></div>
  <div><dt>品項損壞</dt><dd>{{fmt(total-usable)}} 件</dd></div>
  <div><dt>加入可用庫存</dt><dd><strong>{{fmt(usable)}} 件</strong></dd></div>
 </dl>
 <p v-if="total!==expected">實收與預計相差 {{fmt(total-expected)}} 件（實收減預計）。</p><p>確認後無法修改本單，請確認實收數量、儲位與品況。</p></div><div class="row between"><p class="muted">實收合計 <strong>{{fmt(total)}}</strong> 件</p><button v-if="!ready&&!pending" class="primary" :disabled="busy" @click="review">檢查入庫摘要</button><button v-else class="primary" :disabled="busy" @click="receive">{{busy?'確認中…':pending?'以原內容重試點收':'確認入庫'}}</button></div></div></section>
 <div v-else-if="!busy" class="card empty"><p>掃描槍可直接輸入單號，按 Enter 即可查詢。</p><a href="#/receipts?status=pending">查看待確認入庫單</a></div></template>
