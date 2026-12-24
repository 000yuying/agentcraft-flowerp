<script setup lang="ts">
withDefaults(defineProps<{cards?:boolean;label?:string}>(),{label:'正在取得最新資料…'});
</script>
<template><div class="list-loading" role="status" aria-busy="true"><p>{{label}}</p><div :class="cards?'loading-cards':'loading-rows'" aria-hidden="true"><div v-for="n in 6" :key="n" class="loading-item"><span v-if="cards" class="loading-image"></span><span></span><span></span><span></span></div></div></div></template>
<style scoped>
.list-loading{width:100%}.list-loading p{margin-bottom:16px;color:var(--ac-muted)}.loading-rows,.loading-cards{display:grid;gap:12px}.loading-item{display:grid;grid-template-columns:2fr 1fr 1fr;gap:16px;align-items:center;min-height:64px;padding:16px;border:1px solid var(--ac-border);border-radius:8px}.loading-item span{display:block;height:16px;background:var(--ac-track);border-radius:6px}.loading-cards{grid-template-columns:repeat(auto-fit,minmax(220px,1fr))}.loading-cards .loading-item{grid-template-columns:1fr;min-height:270px}.loading-item .loading-image{height:160px}@media(max-width:767px){.loading-rows .loading-item{grid-template-columns:1fr 1fr;min-height:132px}.loading-rows .loading-item span:first-child{grid-column:1/-1}}
</style>
