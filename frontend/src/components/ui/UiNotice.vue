<script setup lang="ts">
import { Check, Info, Minus, TriangleAlert, X } from '@lucide/vue';
import './ui.css';
withDefaults(defineProps<{tone?:'ok'|'warn'|'bad'|'info';title:string}>(),{tone:'info'});
const icons={ok:Check,warn:TriangleAlert,bad:X,info:Info,mute:Minus};
</script>
<template><div class="ac-notice" :class="tone" :role="tone==='bad'?'alert':'status'"><div class="ac-notice-content"><strong><component :is="icons[tone]" :stroke-width="1.8" aria-hidden="true"/>{{title}}</strong><div><slot/></div></div><div v-if="$slots.action" class="ac-notice-action"><slot name="action"/></div></div></template>
