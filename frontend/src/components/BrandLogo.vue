<script setup lang="ts">
withDefaults(defineProps<{size?:number;wordmark?:boolean;tone?:'onDark'|'auto'}>(),{size:40,wordmark:true,tone:'auto'});
</script>
<template><span class="brand-logo" :class="{'on-dark':tone==='onDark'}" :style="{gap:`${size*.3}px`}"><svg :width="size" :height="size" viewBox="0 0 48 48" :role="wordmark?undefined:'img'" :aria-label="wordmark?undefined:'FlowERP'" :aria-hidden="wordmark?true:undefined"><path d="M14 6h12L16 42H4z" fill="var(--ac-brand)"/><path d="M32 6h12L34 42H22z" fill="var(--ac-logo-stroke)"/></svg><span v-if="wordmark" class="brand-wordmark" :style="{fontSize:`${Math.max(16,size*.8)}px`}">FlowERP</span></span></template>
<style scoped>
.brand-logo{display:inline-flex;align-items:center;color:var(--ac-text)}
.brand-logo svg{flex:none}.on-dark{--ac-logo-stroke:#E8EBEE;color:#E8EBEE}
.brand-wordmark{font-family:Inter,system-ui,sans-serif;font-weight:800;font-style:italic;letter-spacing:-.04em}
</style>
