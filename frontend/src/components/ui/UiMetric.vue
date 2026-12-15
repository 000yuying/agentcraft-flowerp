<script setup lang="ts">
import './ui.css';
defineProps<{label:string;value:string;description?:string;loading?:boolean;error?:string}>();
</script>
<template><section class="ac-metric" :aria-label="label" :aria-busy="loading||undefined"><h3>{{label}}</h3><div v-if="loading" role="status"><span class="ac-skeleton ac-metric-skeleton" aria-hidden="true"/><span class="ac-loading-label">載入中…</span></div><p v-else-if="error" :role="error?'alert':'status'">{{loading?'載入中…':error}}</p><strong v-else>{{value}}</strong><p v-if="description">{{description}}</p></section></template>
