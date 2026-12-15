<script setup lang="ts">
import './ui.css';
withDefaults(defineProps<{tone?:'ok'|'warn'|'bad'|'info'|'mute'}>(),{tone:'mute'});
const icons={ok:'✓',warn:'⚠',bad:'×',info:'ⓘ',mute:'−'};
</script>
<template><span class="ac-badge" :class="tone"><span aria-hidden="true">{{icons[tone]}}</span> <slot/></span></template>
