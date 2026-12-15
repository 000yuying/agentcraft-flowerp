<script setup lang="ts">
import {computed,ref,useId} from 'vue';
import type {Order,Counts} from '../api';
import {formatNumber as fmt,dateTime} from '../lib/inventory';
const props=defineProps<{orders:Order[];counts:Counts;initial?:string;compact?:boolean;hideTabs?:boolean}>();
const id=useId();
const selected=ref(props.initial??'all');
const matchesTab=(order:Order)=>selected.value==='all'||order.status===selected.value;
const rows=computed(()=>props.orders.filter(matchesTab));
const renderedRows=computed(()=>props.compact
  ? [...rows.value,...props.orders.filter(order=>!matchesTab(order))]
  : rows.value);
function navigateTab(e:KeyboardEvent){const buttons=(e.currentTarget as HTMLElement).querySelectorAll<HTMLButtonElement>('button');let index=Array.from(buttons).indexOf(document.activeElement as HTMLButtonElement);if(e.key==='ArrowRight')index=(index+1)%buttons.length;else if(e.key==='ArrowLeft')index=(index+buttons.length-1)%buttons.length;else if(e.key==='Home')index=0;else if(e.key==='End')index=buttons.length-1;else return;e.preventDefault();buttons[index]?.focus();buttons[index]?.click()}
const tabs=[{key:'all',label:'全部'},{key:'pending',label:'待確認'},{key:'received',label:'已入庫'}] as const;
</script>
<template><div v-if="!hideTabs" class="tabs" role="tablist" aria-label="入庫單狀態" @keydown="navigateTab"><button v-for="t in tabs" :key="t.key" role="tab" :id="id+'-'+t.key" :aria-controls="id+'-panel'" :tabindex="selected===t.key?0:-1" :aria-selected="selected===t.key" @click="selected=t.key">{{t.label}}（{{fmt(counts[t.key])}}）</button></div><div class="table-wrap order-results" :class="{'is-compact':compact}" :role="hideTabs?'region':'tabpanel'" :id="id+'-panel'" :aria-labelledby="hideTabs?undefined:id+'-'+selected" :aria-label="hideTabs?'入庫單查詢結果':undefined" tabindex="0"><table><thead><tr><th>單號</th><th v-if="!compact">供應商單號</th><th>供應商</th><th class="number">品項數</th><th class="number">預計件數</th><th class="number">實收件數</th><th>狀態</th><th>建立時間</th></tr></thead><tbody><tr v-for="o in renderedRows" :key="o.id" :class="{'is-ghost':compact&&!matchesTab(o)}"><td data-label="單號"><a :href="`#/receipts/${o.id}`">{{o.number}}</a></td><td data-label="供應商單號" v-if="!compact">{{o.supplier_reference||'—'}}</td><td data-label="供應商">{{o.supplier_name}}</td><td data-label="品項數" class="number">{{fmt(o.line_count)}}</td><td data-label="預計件數" class="number">{{fmt(o.expected_quantity)}}</td><td data-label="實收件數" class="number">{{o.status==='received'?fmt(o.received_quantity):'—'}}</td><td data-label="狀態"><span class="badge" :class="o.status==='received'?'success':'info'">{{o.status==='received'?'已入庫':'待確認'}}</span></td><td data-label="建立時間">{{dateTime(o.created_at)}}</td></tr></tbody></table><p v-if="!rows.length" class="empty">目前沒有{{selected==='pending'?'待確認':selected==='received'?'已入庫':''}}單據。<a href="#/receiving">查詢其他單據</a></p></div></template>
