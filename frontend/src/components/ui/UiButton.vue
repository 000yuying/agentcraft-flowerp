<script setup lang="ts">
import './ui.css';
withDefaults(defineProps<{variant?:'primary'|'secondary';size?:'normal'|'large';disabled?:boolean;loading?:boolean}>(),{variant:'primary',size:'normal'});
</script>
<template><button type="button" class="ac-button" :class="[variant,size]" :disabled="disabled||loading" :aria-busy="loading||undefined"><span v-if="loading" aria-hidden="true">◌</span><slot/></button></template>
