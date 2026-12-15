<script setup lang="ts">
import './ui.css';
import {computed} from 'vue';
const props=defineProps<{kind:'empty'|'search'|'loading'|'offline'|'404'|'403'|'500';title?:string;description?:string}>();
const states={empty:['□','尚無資料','建立第一筆資料開始作業。'],search:['⌕','查無結果','請調整搜尋條件。'],loading:['◌','載入中','正在取得最新資料，請稍候。'],offline:['⚠','目前離線','檢查網路連線後再試一次。'],'404':['?','找不到頁面','請確認網址或返回首頁。'],'403':['⊘','沒有存取權限','請聯絡管理人員確認權限。'],'500':['!','服務暫時異常','請稍後重試。']};
const content=computed(()=>states[props.kind]);
</script>
<template><section class="ac-state" :aria-busy="kind==='loading'" :role="kind==='loading'?'status':undefined"><span class="ac-state-icon" aria-hidden="true">{{content[0]}}</span><h2>{{title||content[1]}}</h2><p>{{description||content[2]}}</p><div class="ac-actions"><slot name="action"/></div></section></template>
