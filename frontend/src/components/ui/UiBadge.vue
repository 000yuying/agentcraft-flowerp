<script setup lang="ts">
import { Check, Info, Minus, TriangleAlert, X } from '@lucide/vue';
import './ui.css';
withDefaults(defineProps<{tone?:'ok'|'warn'|'bad'|'info'|'mute'}>(),{tone:'mute'});
const icons={ok:Check,warn:TriangleAlert,bad:X,info:Info,mute:Minus};
</script>
<template><span class="ac-badge" :class="tone"><component :is="icons[tone]" :stroke-width="1.8" aria-hidden="true"/> <slot/></span></template>
