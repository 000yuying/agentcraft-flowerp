<script setup lang="ts">
import {computed,ref} from 'vue';
import ProductArt from './ProductArt.vue';
import {productPhoto} from '../lib/productPhotos';
const props=defineProps<{name:string;category:string}>();
const failed=ref(false);
const key=computed(()=>productPhoto(props.name));
const src=computed(()=>key.value?`${import.meta.env.BASE_URL}products/${key.value}.webp`:'');
</script>
<template><img v-if="key&&!failed" class="product-photo" :src="src" alt="" loading="lazy" decoding="async" width="480" height="480" @error="failed=true"><ProductArt v-else :category="category"/></template>
