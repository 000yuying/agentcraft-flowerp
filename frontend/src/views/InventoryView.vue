<script setup lang="ts">
import UiState from '../components/ui/UiState.vue';
import {computed,ref,watch} from 'vue';
import {workspace as w} from '../workspace';
import {stockStatus,stockLabels,formatNumber as fmt} from '../lib/inventory';
import ProductImage from '../components/ProductImage.vue';
const props=defineProps<{cards:boolean;query:string;low:boolean}>();
const search=ref(props.query),onlyLow=ref(props.low);
watch(()=>props.query,v=>search.value=v);watch(()=>props.low,v=>onlyLow.value=v);
const rows=computed(()=>w.products.filter(p=>(!onlyLow.value||stockStatus(p.stock,p.reorder_level)!=='success')&&`${p.name} ${p.sku}`.toLowerCase().includes(search.value.toLowerCase())));
</script>
<template><div class="page-intro"><h2>{{cards?'商品目錄':'商品庫存'}}</h2><p>查看目前可用庫存與安全庫存，安排下一次補貨。</p></div><section class="card stack"><div class="row between"><label class="grow">搜尋商品<input v-model="search" type="search" placeholder="輸入商品名稱或編號"></label><label class="check"><input v-model="onlyLow" type="checkbox">只看低庫存</label><p class="muted">{{rows.length}} 項商品</p></div>
 <UiState v-if="!rows.length" :kind="search||onlyLow?'search':'empty'" title="目前沒有符合條件的商品" description="可清除篩選再查詢；商品建檔功能尚未提供。"><template #action><button @click="search='';onlyLow=false">清除篩選</button></template></UiState>
 <div v-else-if="cards" class="product-grid"><article v-for="p in rows" :key="p.id" class="card stack"><div><div class="product-art"><ProductImage :name="p.name" :category="p.category"/></div><h3>{{p.name}}</h3><p class="small muted">{{p.sku}}</p></div><div class="row between"><p>庫存 <strong class="number">{{fmt(p.stock)}}</strong></p><span class="badge" :class="stockStatus(p.stock,p.reorder_level)">{{stockLabels[stockStatus(p.stock,p.reorder_level)]}}</span></div></article></div>
 <div v-else class="table-wrap inventory-results" role="region" aria-label="商品庫存表格" tabindex="0"><table role="table"><thead role="rowgroup"><tr role="row"><th role="columnheader">編號</th><th role="columnheader">名稱</th><th role="columnheader">供應商</th><th role="columnheader" class="number">庫存</th><th role="columnheader" class="number">安全庫存</th><th role="columnheader">狀態</th></tr></thead><tbody role="rowgroup"><tr role="row" v-for="p in rows" :key="p.id"><td role="cell" data-label="編號">{{p.sku}}</td><td role="cell" data-label="名稱"><strong>{{p.name}}</strong></td><td role="cell" data-label="供應商">{{p.supplier?.name??'未指定'}}</td><td role="cell" data-label="庫存" class="number"><strong>{{fmt(p.stock)}}</strong></td><td role="cell" data-label="安全庫存" class="number">{{fmt(p.reorder_level)}}</td><td role="cell" data-label="狀態"><span class="badge" :class="stockStatus(p.stock,p.reorder_level)">{{stockLabels[stockStatus(p.stock,p.reorder_level)]}}</span></td></tr></tbody></table></div><p class="small muted">庫存為後端目前可用數量；最多顯示前 100 項商品。</p></section></template>
