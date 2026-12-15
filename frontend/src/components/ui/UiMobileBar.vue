<script setup lang="ts">
import './ui.css';
defineProps<{title:string}>();
</script>
<template><div class="ac-mobile-bar"><header><slot name="navigation"/><strong>{{title}}</strong></header><div class="ac-mobile-body"><slot/></div><footer><slot name="action"/></footer></div></template>
