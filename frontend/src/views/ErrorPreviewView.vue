<script setup lang="ts">
import {ref} from 'vue';
import ErrorPage from '../components/ErrorPage.vue';
const kind=ref<'404'|'500'|'403'|'maintenance'>('404');
const theme=ref('light');
function changeTheme(){document.documentElement.dataset.theme=theme.value}
const retries=ref(0);
</script>
<template><div class="preview-controls"><label>錯誤情境<select v-model="kind"><option>404</option><option>500</option><option>403</option><option value="maintenance">維護中</option></select></label><label>模式<select v-model="theme" @change="changeTheme"><option value="light">淺色</option><option value="dark">深色</option></select></label><span role="status">重試事件：{{retries}}（展示不送出請求）</span></div><ErrorPage :kind="kind" @retry="retries++"/></template>
<style scoped>.preview-controls{display:flex;gap:16px;flex-wrap:wrap;padding:16px;background:var(--ac-bg);color:var(--ac-text)}</style>
