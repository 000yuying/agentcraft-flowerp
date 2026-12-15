<script setup lang="ts">
import './ui.css';
defineProps<{title:string;breadcrumbs:{label:string;href?:string}[]}>();
</script>
<template><header class="ac-page-header"><div><nav aria-label="麵包屑"><ol><li v-for="(item,index) in breadcrumbs" :key="index"><a v-if="item.href" :href="item.href">{{item.label}}</a><span v-else aria-current="page">{{item.label}}</span></li></ol></nav><h1>{{title}}</h1></div><div class="ac-actions"><slot/></div></header></template>
