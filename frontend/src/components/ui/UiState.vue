<script setup lang="ts">
import { FileQuestionMark, LoaderCircle, PackageOpen, Search, ServerCrash, ShieldAlert, WifiOff } from '@lucide/vue';
import './ui.css';
import {computed} from 'vue';
const props=defineProps<{kind:'empty'|'search'|'loading'|'offline'|'404'|'403'|'500';title?:string;description?:string}>();
const states={empty:[PackageOpen,'尚無資料','建立第一筆資料開始作業。'],search:[Search,'查無結果','請調整搜尋條件。'],loading:[LoaderCircle,'載入中','正在取得最新資料，請稍候。'],offline:[WifiOff,'目前離線','檢查網路連線後再試一次。'],'404':[FileQuestionMark,'找不到頁面','請確認網址或返回首頁。'],'403':[ShieldAlert,'沒有存取權限','請聯絡管理人員確認權限。'],'500':[ServerCrash,'服務暫時異常','請稍後重試。']};
const content=computed(()=>states[props.kind]);
const tones={empty:'mute',search:'mute',loading:'info',offline:'info','404':'mute','403':'warn','500':'bad'} as const;
</script>
<template><section class="ac-state" :aria-busy="kind==='loading'" :role="kind==='loading'?'status':undefined"><span class="ac-state-icon" :class="[tones[kind],{spin:kind==='loading'}]" aria-hidden="true"><component :is="content[0]" :stroke-width="1.8" aria-hidden="true"/></span><h2>{{title||content[1]}}</h2><p>{{description||content[2]}}</p><div class="ac-actions"><slot name="action"/></div></section></template>
