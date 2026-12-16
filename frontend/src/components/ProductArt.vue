<script setup lang="ts">
import { Coffee, CupSoda, Package, SprayCan, Cookie } from '@lucide/vue';
defineProps<{category:string}>();
const icons={tea:CupSoda,coffee:Coffee,packaging:Package,cleaning:SprayCan,snack:Cookie};
</script>
<template><component :is="icons[category as keyof typeof icons]||Package" :size="64" :stroke-width="1.8" aria-hidden="true"/></template>
