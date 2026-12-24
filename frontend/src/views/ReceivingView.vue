<script setup lang="ts">
import {offline} from '../lib/network';
import { ArrowRight, Check, Info, Minus, Plus, TriangleAlert } from '@lucide/vue';
import {computed,nextTick,onMounted,ref,watch} from 'vue';
import type {Order} from '../api';
import {workspace as w,api,fail,can,readPending,savePending,refresh,type Pending} from '../workspace';
import {formatNumber as fmt,stockAfter,categoryLabels} from '../lib/inventory';
import {formatDifference,quantityDifference,filterIndices,filterCounts,stepQuantity,initialReason,applicableReason,reasonCondition,reasonOptions,missingReasonIndices,overReceipt,overReceiptLabel,type ReceiveReason,type ReceiveFilter} from '../lib/receiving';
const props=defineProps<{number:string}>();
interface Line {line_id:number;received_quantity:number;location_id:number;condition:string}
interface EditableLine extends Line {reason:ReceiveReason}
interface Receive {id:number;lines:Line[]}
const code=ref(props.number),input=ref<HTMLInputElement|null>(null),order=ref<Order|null>(null),lines=ref<EditableLine[]>([]),location=ref(0),busy=ref(false),error=ref(''),success=ref(false),pending=ref<Pending<Receive>|null>(null);
const readonly=computed(()=>order.value?.status==='received');
const locked=computed(()=>readonly.value||!!pending.value||busy.value||!can('receipts.edit'));
const total=computed(()=>lines.value.reduce((n,l)=>n+(Number.isSafeInteger(l.received_quantity)?BigInt(l.received_quantity):0n),0n));
const expected=computed(()=>order.value?.lines.reduce((sum,line)=>sum+BigInt(line.expected_quantity),0n)??0n);
const usable=computed(()=>lines.value.reduce((n,l)=>n+(l.condition!=='item_damaged'&&Number.isSafeInteger(l.received_quantity)?BigInt(l.received_quantity):0n),0n));
function preview(index:number){const line=lines.value[index],original=order.value?.lines[index];if(!line||!original)return '—';if(readonly.value)return original.stock_after??'—';try{return fmt(stockAfter(original.stock,line.received_quantity,line.condition))}catch{return '請確認數量'}}
async function lookup(){
 if(!code.value.trim()||busy.value)return;error.value='';success.value=false;busy.value=true;order.value=null;
 try{const response=await api<{data:Order}>('/receipt-orders/lookup?code='+encodeURIComponent(code.value.trim()));order.value=response.data;
  lines.value=order.value.lines.map(l=>({line_id:l.id,received_quantity:Number(l.received_quantity??l.expected_quantity),location_id:l.location_id??0,condition:l.condition??'good',reason:initialReason(l.condition??'good')}));
  const saved=readPending<Receive>('receive');pending.value=saved?.body.id===order.value.id?saved:null;if(pending.value)lines.value=pending.value.body.lines.map(l=>({...l,reason:initialReason(l.condition)}));
 selectFilter('all');invalid.value='';
 }catch(e){fail(e)}finally{busy.value=false}
}
function apply(){if(locked.value)return;if(location.value)for(const l of lines.value)l.location_id=location.value;}
const invalid=ref('');
function validate(){
 invalid.value='';
 for(const [i,l] of lines.value.entries()){
  const field=!Number.isInteger(l.received_quantity)||l.received_quantity<0||l.received_quantity>1000000?'quantity':!w.locations.some(v=>v.id===l.location_id)?'location':!['good','box_damaged','item_damaged'].includes(l.condition)?'condition':'';
  if(field){invalid.value=`receive-${i}-${field}`;error.value=`第 ${i+1} 項「${order.value?.lines[i]?.name}」：${field==='quantity'?'實收數量必須為 0～1,000,000 的整數':field==='location'?'請選擇儲位':'請選擇有效品況'}。`;selectFilter('all');void nextTick(()=>document.getElementById(invalid.value)?.focus());return false}
 }
 return true;
}
async function receive(){
 if(offline.value||!order.value||readonly.value||!can('receipts.edit')||busy.value)return;error.value='';if(!validate())return;
 if(!pending.value&&missingReasons.value.length)return;
 if(!pending.value){const existing=readPending<Receive>('receive');if(existing&&existing.body.id!==order.value.id){error.value='另一張入庫單仍有點收結果待確認，請先完成該單原內容重試。';return}
  const operation={key:crypto.randomUUID(),body:{id:order.value.id,lines:lines.value.map(({line_id,received_quantity,location_id,condition})=>({line_id,received_quantity,location_id,condition}))}};try{savePending('receive',operation);pending.value=operation}catch{error.value='無法保存重試內容，請允許工作階段儲存後再試。';return}}
 busy.value=true;
 try{const response=await api<{data:Order}>(`/receipt-orders/${order.value.id}/receive`,'POST',{lines:pending.value!.body.lines});order.value=response.data;savePending('receive',null);pending.value=null;success.value=true;await refresh()}catch(e){fail(e)}finally{busy.value=false}
}
onMounted(async()=>{await nextTick();input.value?.focus();if(props.number)await lookup();else{try{const saved=readPending<Receive>('receive');if(saved){const o=await api<{data:Order}>('/receipt-orders/'+saved.body.id);code.value=o.data.number;await lookup()}}catch(e){fail(e)}}});
const filter=ref<ReceiveFilter>('all'),snapshot=ref<number[]>([]);
const differences=computed(()=>lines.value.map((l,i)=>order.value?.lines[i]?quantityDifference(l.received_quantity,order.value.lines[i]!.expected_quantity):null));
watch(differences,()=>{for(const [i,line] of lines.value.entries()){const reason=applicableReason(line.reason,differences.value[i]??null);if(reason!==line.reason){line.reason=reason;line.condition=reasonCondition(reason)}}},{flush:'sync'});
const missingReasons=computed(()=>missingReasonIndices(differences.value,lines.value.map(l=>l.reason)));
const overs=computed(()=>lines.value.flatMap((line,i)=>{const original=order.value?.lines[i];const over=original?overReceipt(line.received_quantity,original.expected_quantity):null;return over?[{index:i,...over}]:[]}));
const showGuard=computed(()=>!readonly.value&&!pending.value&&can('receipts.edit')&&(missingReasons.value.length>0||overs.value.length>0));
const confirmDialog=ref<HTMLDialogElement|null>(null),confirmButton=ref<HTMLButtonElement|null>(null),backButton=ref<HTMLButtonElement|null>(null);
async function focusReason(index:number){selectFilter('all');await nextTick();document.getElementById(`receive-${index}-condition`)?.focus()}
function changeReason(index:number,event:Event){if(locked.value)return;const value=(event.target as HTMLSelectElement).value;const line=lines.value[index]!;line.reason=value==='good'?'':value as ReceiveReason;line.condition=reasonCondition(line.reason)}
function requestReceive(){if(offline.value||busy.value||readonly.value||!can('receipts.edit'))return;if(pending.value){void receive();return}if(missingReasons.value.length||!validate())return;confirmDialog.value?.showModal();confirmDialog.value?.querySelector<HTMLElement>('button.primary:not(:disabled)')?.focus()}
function closeConfirm(){confirmDialog.value?.close()}
function restoreFocus(){confirmButton.value?.focus()}
function submitConfirmed(){if(busy.value||readonly.value||!can('receipts.edit')||missingReasons.value.length)return;closeConfirm();void receive()}
function reasonLabel(index:number){return reasonOptions(differences.value[index]??null).find(option=>option.value===lines.value[index]!.reason)?.label??'—'}
const counts=computed(()=>filterCounts(differences.value));
const shown=computed(()=>filter.value==='all'?lines.value.map((_,i)=>i):snapshot.value);
const filters=[{id:'all',label:'全部'},{id:'diff',label:'有差異'},{id:'ok',label:'相符'}] as const;
function selectFilter(value:ReceiveFilter){filter.value=value;snapshot.value=filterIndices(differences.value,value)}
function category(index:number){const product=w.products.find(p=>p.id===order.value?.lines[index]?.product_id);return (categoryLabels[product?.category??'']??'品').slice(0,1)}
function conditionLabel(value:string){return {good:'良品',box_damaged:'外箱破損',item_damaged:'品項損壞'}[value]??'—'}
</script>
<template>
 <div class="page-intro"><h2>點收入庫</h2><p>輸入或掃描單號，帶出預計到貨內容，依實際數量完成入庫。</p></div>
 <section class="card"><form class="row lookup" @submit.prevent="lookup"><label class="grow">輸入或掃描入庫單號／供應商單號<input ref="input" v-model="code" maxlength="128" placeholder="例如 IN-20261207-0001 或 SUP-…" required></label><button class="primary" :disabled="busy">{{busy?'查詢中…':'查詢'}}</button></form></section>
 <p v-if="error" id="receiving-error" role="alert" class="notice danger">{{error}}</p>
 <p v-if="success" role="status" class="notice success"><strong>入庫完成</strong>，實際數量已入帳。以下顯示每個品項完成時的庫存。</p>
 <p v-if="pending" role="status" class="notice warning">這張單據的點收結果待確認；已保存原內容，請以原內容重試，不會重複加庫存。</p>
 <section v-if="order" class="receive-workspace">
  <div class="receive-main">
   <header class="receive-title row between"><div><p class="muted small">入庫單 / {{order.supplier_name}} · 供應商單號 {{order.supplier_reference||'未填寫'}}</p><div class="receive-heading"><h2>{{order.number}}</h2><span class="receive-status" :class="{done:readonly}">{{readonly?'已入庫':`待確認 · ${lines.length} 項`}}</span></div></div><a :href="'#/receipts/'+order.id">查看單據明細 <ArrowRight :stroke-width="1.8" aria-hidden="true" /></a></header>
   <div class="receive-toolbar row between"><div class="receive-filters row" role="group" aria-label="篩選點收品項"><button v-for="f in filters" :key="f.id" :aria-pressed="filter===f.id" @click="selectFilter(f.id)">{{f.label}} <span>{{counts[f.id]}}</span></button></div><div v-if="!readonly&&can('receipts.edit')" class="row"><label>儲位<select v-model.number="location" :disabled="locked"><option :value="0">選擇要套用的儲位</option><option v-for="l in w.locations" :key="l.id" :value="l.id">{{l.code}} · {{l.zone}}</option></select></label><button :disabled="locked||!location" @click="apply">全部套用</button></div></div>
   <div class="receive-table" role="table" aria-label="點收品項" :aria-busy="busy">
    <div class="receive-head" role="row"><div role="columnheader">品項</div><div role="columnheader">預計</div><div role="columnheader">實收</div><div role="columnheader">差異</div><div role="columnheader">原因</div></div>
    <div v-for="i in shown" :key="lines[i]!.line_id" class="receive-row" :class="{'has-diff':differences[i]!==0n}" role="row">
     <div class="receive-item" role="cell"><span class="receive-chip" aria-hidden="true">{{category(i)}}</span><div class="receive-item-text"><strong :title="order.lines[i]!.name">{{order.lines[i]!.name}}</strong><div class="receive-item-meta">
      <select v-if="!readonly&&can('receipts.edit')" :id="`receive-${i}-location`" v-model.number="lines[i]!.location_id" :aria-label="`${order.lines[i]!.name}儲位`" aria-required="true" :aria-invalid="invalid===`receive-${i}-location`" :aria-describedby="invalid?'receiving-error':undefined" :disabled="locked"><option :value="0">請選擇儲位</option><option v-for="l in w.locations" :key="l.id" :value="l.id">{{l.code}} · {{l.zone}}</option></select>
      <span v-if="!readonly&&can('receipts.edit')" :title="`${order.lines[i]!.sku} · 入庫後 ${preview(i)}`">{{order.lines[i]!.sku}} · 入庫後 {{preview(i)}}{{lines[i]!.condition==='item_damaged'?'（損壞不入可用）':''}}</span><span v-else>{{order.lines[i]!.sku}} · 儲位 {{order.lines[i]!.location_code||'—'}} · 完成後 {{order.lines[i]!.stock_after??'—'}}</span>
     </div></div></div>
     <div class="receive-plan" role="cell"><span class="receive-mobile-label" aria-hidden="true">預計</span>{{fmt(order.lines[i]!.expected_quantity)}}</div>
     <div class="receive-got" role="cell"><div v-if="!readonly&&can('receipts.edit')" class="receive-stepper"><button :aria-label="`減少${order.lines[i]!.name}實收數量`" :disabled="locked||lines[i]!.received_quantity===0" @click="lines[i]!.received_quantity=stepQuantity(lines[i]!.received_quantity,-1)"><Minus :stroke-width="1.8" aria-hidden="true" /></button><input :id="`receive-${i}-quantity`" v-model.number="lines[i]!.received_quantity" :aria-label="`${order.lines[i]!.name}實收數量`" type="number" min="0" max="1000000" step="1" aria-required="true" :aria-invalid="invalid===`receive-${i}-quantity`" :aria-describedby="invalid?'receiving-error':undefined" :disabled="locked"><button :aria-label="`增加${order.lines[i]!.name}實收數量`" :disabled="locked||lines[i]!.received_quantity===1000000" @click="lines[i]!.received_quantity=stepQuantity(lines[i]!.received_quantity,1)"><Plus :stroke-width="1.8" aria-hidden="true" /></button></div><strong v-else>{{fmt(lines[i]!.received_quantity)}}</strong></div>
     <div class="receive-diff" role="cell"><span class="receive-mobile-label" aria-hidden="true">差異</span><strong>{{differences[i]===null?'—':formatDifference(differences[i]!)}}</strong><small v-if="differences[i]!==null&&differences[i]!==0n">{{overReceipt(lines[i]!.received_quantity,order.lines[i]!.expected_quantity)?overReceiptLabel(overReceipt(lines[i]!.received_quantity,order.lines[i]!.expected_quantity)!):differences[i]!<0n?'短少':'多送'}}</small></div>
     <div class="receive-reason" role="cell"><select v-if="!readonly&&can('receipts.edit')" :id="`receive-${i}-condition`" :value="differences[i]===0n?lines[i]!.condition:lines[i]!.reason" @change="changeReason(i,$event)" :class="{'is-match':differences[i]===0n&&lines[i]!.condition==='good','needs-reason':missingReasons.includes(i)}" :aria-label="`${order.lines[i]!.name}品況`" aria-required="true" :aria-invalid="invalid===`receive-${i}-condition`" :aria-describedby="invalid?'receiving-error':undefined" :disabled="locked"><option v-for="option in reasonOptions(differences[i]??null)" :key="option.value" :value="option.value" :disabled="option.value===''">{{option.label}}</option></select><span v-else :class="{'match-text':differences[i]===0n&&lines[i]!.condition==='good'}">{{differences[i]===0n&&lines[i]!.condition==='good'?'相符':conditionLabel(lines[i]!.condition)}}</span></div>
    </div>
    <div v-if="!shown.length" class="receive-empty" role="row"><div role="cell">沒有符合的品項</div></div>
   </div>
  </div>
  <aside class="receive-summary"><div class="receive-summary-results"><h3>點收結果</h3><div class="receive-totals"><div><p>預計</p><strong>{{fmt(expected)}}</strong></div><div><p>實收</p><strong>{{fmt(total)}}</strong></div></div><div class="receive-net" :class="counts.diff?'has-diff':'match-text'"><template v-if="counts.diff"><span>差異 {{counts.diff}} 項</span><span class="receive-net-total">淨差 <strong>{{formatDifference(total-expected)}}</strong> 件</span></template><span v-else><Check :stroke-width="1.8" aria-hidden="true" /> 全部相符</span></div><p class="row between"><span class="muted">品項損壞</span><span class="mono">{{fmt(total-usable)}} 件</span></p><p class="row between"><span class="muted">加入可用庫存</span><span class="mono">{{fmt(usable)}} 件</span></p></div>
   <div class="receive-summary-action"><div><p class="muted">入庫單備註</p><p :class="{muted:!order.note}">{{order.note||'建立時未填寫備註'}}</p></div><p class="row between"><span class="muted">點收人員</span><span>{{w.session?.user.name}}</span></p><p class="muted">{{readonly?'庫存已依實收數量更新。':'確認後依實收數量更新庫存，本單無法再修改。品項損壞只保留紀錄，不加入可用庫存。'}}</p><div v-if="showGuard" id="receive-guard" class="receive-guard" :class="missingReasons.length?'guard-confirm':'guard-info'" aria-live="polite"><template v-if="missingReasons.length"><strong><TriangleAlert :stroke-width="1.8" aria-hidden="true" /> 還有 {{missingReasons.length}} 筆差異沒選原因</strong><p>選好原因才能確認入庫。</p><button v-for="i in missingReasons" :key="i" class="guard-link" @click="focusReason(i)">{{order.lines[i]!.name}}</button></template><p v-else><Info :stroke-width="1.8" aria-hidden="true" /> 有 {{overs.length}} 筆超收 10% 以上，已選原因，確認時會再列出。</p></div><button v-if="can('receipts.edit')" ref="confirmButton" class="primary receive-confirm" :class="{done:readonly}" :disabled="offline||busy||readonly||(!pending&&missingReasons.length>0)" :aria-describedby="showGuard?'receive-guard':undefined" @click="requestReceive">{{busy?'確認中…':pending?'以原內容重試點收':readonly?'已入庫':`確認入庫 ${fmt(total)} 件`}}</button><p v-else class="notice info">此帳號只能檢視，請由入庫員執行點收。</p></div>
  </aside>
  <dialog ref="confirmDialog" class="receive-confirm-dialog" aria-labelledby="receive-confirm-title" @close="restoreFocus"><h2 id="receive-confirm-title">確認入庫 {{order.number}}？</h2><dl><dt>品項數</dt><dd>{{lines.length}} 項</dd><dt>預計</dt><dd>{{fmt(expected)}} 件</dd><dt>實收</dt><dd>{{fmt(total)}} 件</dd><dt>差異</dt><dd>{{counts.diff}} 筆</dd><dt>淨差</dt><dd>{{formatDifference(total-expected)}} 件</dd><dt>品項損壞</dt><dd>{{fmt(total-usable)}} 件</dd><dt>加入可用庫存</dt><dd>{{fmt(usable)}} 件</dd></dl><template v-if="overs.length"><h3>超收 10% 以上</h3><ul><li v-for="over in overs" :key="over.index">{{order.lines[over.index]!.name}}：預計 {{fmt(order.lines[over.index]!.expected_quantity)}}、實收 {{fmt(lines[over.index]!.received_quantity)}}（{{overReceiptLabel(over)}}）· 原因 {{reasonLabel(over.index)}}</li></ul></template><p>確認後依實收數量更新庫存，本單無法再修改。</p><div class="row"><button ref="backButton" @click="closeConfirm">返回修改</button><button class="primary" :disabled="offline||busy||readonly" @click="submitConfirmed">{{busy?'確認中…':'確認送出'}}</button></div></dialog>
 </section>
 <div v-else-if="!busy" class="card empty"><p>掃描槍可直接輸入單號，按 Enter 即可查詢。</p><a href="#/receipts?status=pending">查看待確認入庫單</a></div>
</template>
