<script setup lang="ts">
import ListSkeleton from '../components/ListSkeleton.vue';
import UiState from '../components/ui/UiState.vue';
import {onMounted,ref,watch} from 'vue';
import {workspace as w,api,fail} from '../workspace';
import type {Order,Counts} from '../api';
import OrderTable from '../components/OrderTable.vue';
const props=defineProps<{pending:boolean}>();
const status=ref(props.pending?'pending':''),supplier=ref(''),from=ref(''),to=ref(''),sort=ref('newest'),page=ref(1),total=ref(0),orders=ref<Order[]>([]),busy=ref(false),error=ref('');
let generation=0;
async function load(){const current=++generation;busy.value=true;error.value='';try{const q=new URLSearchParams({status:status.value,supplier_id:supplier.value,date_from:from.value,date_to:to.value,sort:sort.value,page:String(page.value),limit:'20'});const result=await api<{data:Order[];counts:Counts;pagination:{total:number}}>('/receipt-orders?'+q);if(current===generation){orders.value=result.data??[];total.value=result.pagination.total}}catch(e){if(current===generation){orders.value=[];total.value=0;error.value='單據載入失敗，請確認日期範圍或重試。';fail(e)}}finally{if(current===generation)busy.value=false}}
function filter(){page.value=1;void load()}
watch(()=>props.pending,value=>{status.value=value?'pending':'';filter()});
onMounted(load);
</script>
<template><div class="page-intro"><h2>入庫單列表</h2><p>先建立預計單，到貨後依實際數量點收入帳。</p></div><section class="card stack" :aria-busy="busy">
<form class="stack" @submit.prevent="filter"><div class="fields"><label>建立日期起<input v-model="from" type="date" :max="to||undefined"></label><label>建立日期迄<input v-model="to" type="date" :min="from||undefined"></label><label>供應商<select v-model="supplier"><option value="">全部供應商</option><option v-for="s in w.suppliers" :key="s.id" :value="String(s.id)">{{s.name}}</option></select></label><label>狀態<select v-model="status"><option value="">全部狀態</option><option value="pending">待確認</option><option value="received">已入庫</option></select></label><label>日期排序<select v-model="sort"><option value="newest">日期由新到舊</option><option value="oldest">日期由舊到新</option></select></label></div><div class="row"><button class="primary" :disabled="busy">套用篩選</button><button type="button" :disabled="busy" @click="status='pending';filter()">只看待確認</button><button type="button" :disabled="busy" @click="status='';supplier='';from='';to='';sort='newest';filter()">清除篩選</button></div></form>
<div v-if="error" role="alert"><p>{{error}}</p><button :disabled="busy" @click="load">重試載入單據</button></div><ListSkeleton v-if="busy" label="正在載入單據…"/>
<UiState v-else-if="!error&&!orders.length" :kind="status||supplier||from||to?'search':'empty'" title="目前沒有入庫單" description="目前查詢沒有單據，請調整上方篩選條件，或回到全部單據查詢。"><template #action><button @click="status='';supplier='';from='';to='';page=1;load()">查看全部單據</button></template></UiState>
<OrderTable v-else-if="!error" :orders="orders" :counts="w.counts" :hide-tabs="true"/>
<div class="row between"><p role="status">第 {{orders.length?(page-1)*20+1:0}}～{{orders.length?(page-1)*20+orders.length:0}} 筆，共 {{total}} 筆</p><div class="row"><button :disabled="busy||page===1" @click="page--;load()">上一頁</button><span>第 {{page}} 頁</span><button :disabled="busy||page*20>=total" @click="page++;load()">下一頁</button></div></div></section></template>
