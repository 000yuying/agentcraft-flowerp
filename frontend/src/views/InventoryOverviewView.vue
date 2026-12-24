<script setup lang="ts">
import ListSkeleton from '../components/ListSkeleton.vue';
import UiState from '../components/ui/UiState.vue';
import {computed,ref,watch} from 'vue';
import {api,can} from '../workspace';
import {groupBySupplier} from '../lib/purchases';
import {ApiError,type InventoryOverviewResponse} from '../api';
import {formatNumber as fmt} from '../lib/inventory';
import {createOverviewLoader,searchOverview,selectedQuantity,type StockFilter} from '../lib/overview';
const props=defineProps<{query:string;low:boolean}>();
const search=ref(props.query),filter=ref<StockFilter>(props.low?'low':'all'),page=ref(1);
const result=ref<InventoryOverviewResponse|null>(null),loading=ref(false),error=ref(''),selected=ref<number[]>([]);
const rows=computed(()=>searchOverview(result.value?.data??[],search.value));
const quantity=computed(()=>selectedQuantity(result.value?.data??[],selected.value));
const groups=computed(()=>groupBySupplier((result.value?.data??[]).filter(p=>selected.value.includes(p.id))));
const load=createOverviewLoader(path=>api<InventoryOverviewResponse>(path));
async function reload(){selected.value=[];await load(filter.value,page.value,(data,failure)=>{
 result.value=data;loading.value=!data&&!failure;
 error.value=failure?(failure instanceof ApiError&&failure.status===401?'登入已過期，請重新登入。':'無法載入庫存總覽，請稍後重試。'):'';
})}
function pick(value:StockFilter){filter.value=value;page.value=1;void reload()}
watch(()=>props.query,value=>{search.value=value;selected.value=[]});
watch(()=>props.low,value=>pick(value?'low':'all'));
watch(search,()=>selected.value=[]);
void reload();
</script>
<template>
 <div class="page-intro"><h2>庫存總覽</h2><p>查看目前可用庫存與安全存量，安排下一次補貨。</p></div>
 <section class="card stack overview" :aria-busy="loading">
  <div class="row between overview-toolbar"><label class="grow">搜尋品名或 SKU（本頁）<input v-model="search" type="search" placeholder="搜尋品名或 SKU"></label><button :disabled="loading" @click="reload">更新庫存</button></div>
  <div class="row overview-tabs" aria-label="庫存篩選"><button v-for="tab in ([['all','全部'],['low','需要補貨'],['enough','庫存足夠']] as const)" :key="tab[0]" :aria-pressed="filter===tab[0]" @click="pick(tab[0])">{{tab[1]}}</button></div>
  <p class="small muted">需要補貨：現有庫存小於等於安全存量（含零）。建議補貨量 = 安全存量 − 現有 − 待點收量，最低為 0；數量以後端回傳為準。</p>
  <p class="small muted">在途為所有待點收入庫單的預計量，不含已入庫單；不代表採購單或到貨承諾。</p>
  <ListSkeleton v-if="loading" label="庫存載入中…"/>
  <div v-else-if="error" role="alert" class="notice danger"><p>{{error}}</p><button @click="reload">重試</button></div>
  <template v-else-if="result">
   <p role="status">篩選後共 {{fmt(result.pagination.total)}} 項；本頁顯示 {{rows.length}} 項</p>
   <UiState v-if="!rows.length" :kind="search||filter!=='all'?'search':'empty'" :title="search?'本頁查無商品':'目前沒有符合條件的商品'" description="可清除本頁搜尋、查看全部庫存，或使用下方按鈕切換頁次。"><template #action><button @click="search='';pick('all')">查看全部庫存</button></template></UiState>
   <div v-else class="table-wrap inventory-results" role="region" aria-label="庫存總覽表格" tabindex="0"><table role="table"><thead role="rowgroup"><tr role="row"><th role="columnheader">選取</th><th role="columnheader">品項</th><th role="columnheader">現有</th><th role="columnheader">安全存量</th><th role="columnheader">狀態</th><th role="columnheader">在途（待點收）</th><th role="columnheader">建議補貨</th><th role="columnheader">供應商</th></tr></thead>
    <tbody role="rowgroup"><tr v-for="p in rows" :key="p.id" role="row" :class="{'overview-selected':selected.includes(p.id)}">
     <td role="cell" data-label="選取"><label class="overview-check"><input v-model="selected" type="checkbox" :value="p.id" :aria-label="'選取 '+p.name"></label></td>
     <td role="cell" data-label="品項"><strong>{{p.name}}</strong><br><span class="small muted">{{p.sku}}</span></td>
     <td role="cell" data-label="庫存" class="number">{{fmt(p.stock)}}</td><td role="cell" data-label="安全存量" class="number">{{fmt(p.reorder_level)}}</td>
     <td role="cell" data-label="狀態"><span class="badge" :class="p.low_stock?'warning':'success'">{{p.low_stock?'低於或等於安全量':'足夠'}}</span></td>
     <td role="cell" data-label="在途（待點收）" class="number">{{fmt(p.in_transit)}}</td><td role="cell" data-label="建議補貨" class="number"><strong>{{fmt(p.suggested_quantity)}}</strong></td>
     <td role="cell" data-label="供應商">{{p.supplier_name??'未指定'}}</td>
    </tr></tbody></table></div>

   <div class="row between"><button :disabled="page<=1" @click="page--;reload()">上一頁</button><span>第 {{page}} 頁</span><button :disabled="page*result.pagination.per_page>=result.pagination.total||page>=1000000" @click="page++;reload()">下一頁</button></div>
  </template>
  <aside v-if="selected.length" class="overview-selection" aria-label="已選取商品"><strong>已選 {{selected.length}} 項 · 共 {{fmt(quantity)}} 件</strong><button @click="selected=[]">取消選取</button><template v-if="can('purchase_orders.edit')"><a v-for="g in groups" :key="g.href" class="button primary" :href="g.href">{{groups.length>1?`${g.name}：採購 ${g.count} 項`:'建立採購單'}}</a></template></aside>
  <p v-if="can('purchase_orders.edit')" class="small muted">勾選商品就能建立採購單，數量會帶入建議補貨量；不同供應商會分成不同採購單。</p>
 </section>
</template>
<style scoped>
.overview-tabs{flex-wrap:wrap}.overview-tabs button[aria-pressed=true]{background:var(--ac-text);color:var(--ac-bg)}
.overview-check{display:flex;align-items:center;justify-content:center;min-width:44px;min-height:44px;cursor:pointer}.overview-check input{width:22px;height:22px;margin:0;accent-color:var(--ac-brand-ink)}
.overview-selected{background:var(--ac-selected)}.overview-selection{position:sticky;bottom:12px;display:flex;flex-wrap:wrap;gap:12px;align-items:center;padding:16px;border:1px solid var(--ac-border-strong);border-radius:var(--ac-radius-card);background:var(--ac-bg);box-shadow:var(--ac-shadow-2)}
.overview button{min-height:44px}.overview td{overflow-wrap:anywhere}.overview-selection strong{margin-right:auto}
@media(max-width:767px){.overview-toolbar{align-items:stretch;flex-direction:column}.overview-selection{position:static}.overview .inventory-results td{grid-column:auto;grid-row:auto;justify-content:flex-start}.overview .inventory-results td:nth-child(2){grid-column:1 / -1;grid-row:1}.overview .inventory-results td:nth-child(2) strong{width:100%}.overview-selection button,.overview-selection .button{width:100%}}
</style>
