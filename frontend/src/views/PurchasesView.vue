<script setup lang="ts">
import {ArrowRight,Plus} from '@lucide/vue';
import {onMounted,ref} from 'vue';
import ListSkeleton from '../components/ListSkeleton.vue';
import UiBadge from '../components/ui/UiBadge.vue';
import UiNotice from '../components/ui/UiNotice.vue';
import UiState from '../components/ui/UiState.vue';
import {formatNumber as fmt,dateTime} from '../lib/inventory';
import {describePurchaseError,reasonLabels,statusLabels,statusTones,type PurchaseCounts,type PurchaseOrder,type PurchaseStatus} from '../lib/purchases';
import {api,can,workspace as w} from '../workspace';

const approver=can('purchase_orders.approve');
const tabs:['all'|PurchaseStatus,string][]=[['pending_approval',approver?'待我核准':'待核准'],['draft','草稿'],['rejected','已退回'],['approved','已核准'],['all','全部']];
const status=ref<'all'|PurchaseStatus>(approver?'pending_approval':'all'),page=ref(1),total=ref(0);
const orders=ref<PurchaseOrder[]>([]),counts=ref<PurchaseCounts|null>(null),busy=ref(true),error=ref('');
let generation=0;
async function load(){
 const current=++generation;busy.value=true;error.value='';
 try{
  const query=new URLSearchParams({status:status.value==='all'?'':status.value,page:String(page.value),limit:'20'});
  const result=await api<{data:PurchaseOrder[]|null;counts:PurchaseCounts;pagination:{total:number}}>('/purchase-orders?'+query);
  if(current!==generation)return;
  orders.value=result.data??[];counts.value=result.counts;total.value=result.pagination.total;w.pendingPurchases=result.counts.pending_approval;
 }catch(e){if(current===generation){orders.value=[];total.value=0;error.value=describePurchaseError(e)}}finally{if(current===generation)busy.value=false}
}
function pick(value:'all'|PurchaseStatus){status.value=value;page.value=1;void load()}
onMounted(load);
</script>
<template>
 <div class="row between">
  <div class="page-intro"><h2>採購單</h2><p>建立採購單，主管核准後再轉成預計入庫單。</p></div>
  <a v-if="can('purchase_orders.edit')" class="button primary" href="#/purchases/new"><Plus :stroke-width="1.8" aria-hidden="true"/> 建立採購單</a>
 </div>
 <section class="stack" :aria-busy="busy">
  <div class="receive-filters row" role="group" aria-label="採購單狀態"><button v-for="[key,label] in tabs" :key="key" :aria-pressed="status===key" @click="pick(key)">{{label}} <span>{{counts?.[key]??'—'}}</span></button></div>
  <UiNotice v-if="error" tone="bad" title="採購單載入失敗">{{error}}<template #action><button @click="load">重新載入</button></template></UiNotice>
  <ListSkeleton v-else-if="busy" label="正在載入採購單…"/>
  <UiState v-else-if="!orders.length" kind="empty" :title="status==='pending_approval'?'沒有待核准的採購單':'沒有符合的採購單'" :description="status==='all'?'到庫存總覽勾選要補的商品，就能帶入建議數量。':'可以切換其他狀態查看。'">
   <template #action><a v-if="status==='all'" class="button" href="#/inventory?low=1">查看需要補貨的商品</a><button v-else @click="pick('all')">查看全部採購單</button></template>
  </UiState>
  <ul v-else class="purchase-list">
   <li v-for="o in orders" :key="o.id"><a :href="'#/purchases/'+o.id" :class="{waiting:o.status==='pending_approval'}">
    <span class="purchase-head"><strong class="mono">{{o.number}}</strong><UiBadge :tone="statusTones[o.status]">{{statusLabels[o.status]}}</UiBadge><UiBadge v-for="r in o.approval_reasons" :key="r" :tone="r==='urgent'?'bad':'warn'">{{reasonLabels[r]??r}}</UiBadge></span>
    <span class="purchase-supplier">{{o.supplier_name}} · {{o.line_count}} 品項</span>
    <span class="muted small">{{o.created_by_name}} · {{dateTime(o.submitted_at??o.created_at)}}</span>
    <strong class="purchase-total mono">NT$ {{fmt(o.total)}}</strong><ArrowRight class="purchase-arrow" :stroke-width="1.8" aria-hidden="true"/>
   </a></li>
  </ul>
  <div v-if="total>20" class="row between"><button :disabled="busy||page===1" @click="page--;load()">上一頁</button><span>第 {{page}} 頁，共 {{total}} 筆</span><button :disabled="busy||page*20>=total" @click="page++;load()">下一頁</button></div>
 </section>
</template>
<style scoped>
.purchase-list{list-style:none;margin:0;padding:0;display:grid;gap:var(--ac-space-3)}
.purchase-list a{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(0,1.2fr) minmax(0,1fr) auto auto;align-items:center;gap:var(--ac-space-2) var(--ac-space-4);padding:var(--ac-space-4);background:var(--ac-bg);border:1px solid var(--ac-border);border-radius:var(--ac-radius-lg);color:var(--ac-text);text-decoration:none}
.purchase-list a:hover{border-color:var(--ac-brand-ink)}
.purchase-list a.waiting{box-shadow:inset 4px 0 0 var(--ac-brand)}
.purchase-head{display:flex;flex-wrap:wrap;align-items:center;gap:var(--ac-space-2)}.purchase-supplier{font-weight:700;overflow-wrap:anywhere}.purchase-total{font-size:var(--ac-fs-md);text-align:right}
@media(max-width:1023px){.purchase-list a{grid-template-columns:minmax(0,1fr) auto}.purchase-head,.purchase-supplier{grid-column:1/-1}.purchase-arrow{display:none}}
</style>
