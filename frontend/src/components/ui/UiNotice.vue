<script setup lang="ts">
import './ui.css';
withDefaults(defineProps<{tone?:'ok'|'warn'|'bad'|'info';title:string}>(),{tone:'info'});
const icons={ok:'✓',warn:'⚠',bad:'×',info:'ⓘ'};
</script>
<template><div class="ac-notice" :class="tone" :role="tone==='bad'?'alert':'status'"><div class="ac-notice-content"><strong><span aria-hidden="true">{{icons[tone]}} </span>{{title}}</strong><div><slot/></div></div><div v-if="$slots.action" class="ac-notice-action"><slot name="action"/></div></div></template>
