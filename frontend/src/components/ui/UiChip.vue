<script setup lang="ts">
import { Check } from '@lucide/vue';
import './ui.css';
defineProps<{selected?:boolean;disabled?:boolean}>();
defineEmits<{ 'update:selected':[value:boolean] }>();
</script>
<template><button type="button" class="ac-chip" :aria-pressed="!!selected" :disabled="disabled" @click="$emit('update:selected',!selected)"><span v-if="selected" aria-hidden="true"><Check :stroke-width="1.8" aria-hidden="true" /></span><slot/></button></template>
