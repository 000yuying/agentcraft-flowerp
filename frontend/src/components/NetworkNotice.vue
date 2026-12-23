<script setup lang="ts">
import {onMounted,onUnmounted} from 'vue';
import {offline,reconnected,updateNetwork} from '../lib/network';
import UiNotice from './ui/UiNotice.vue';
onMounted(()=>{updateNetwork();window.addEventListener('offline',updateNetwork);window.addEventListener('online',updateNetwork)});
onUnmounted(()=>{window.removeEventListener('offline',updateNetwork);window.removeEventListener('online',updateNetwork)});
</script>
<template><div class="network-notice"><UiNotice v-if="offline" tone="warn" title="目前離線"><p>尚未提供離線暫存與自動同步，建立單據與確認入庫暫停使用。請保留此頁，連線後再查詢最新資料。</p><template #action><button disabled>離線同步尚未提供</button></template></UiNotice><UiNotice v-else-if="reconnected" tone="info" title="瀏覽器已重新連線"><p>伺服器是否可用仍需查詢確認；資料尚未自動更新，也未自動重送任何操作。</p><template #action><button @click="reconnected=false">關閉連線提示</button></template></UiNotice></div></template>
<style scoped>.network-notice{margin:0 16px}.network-notice:empty{display:none}.network-notice button{min-width:44px;min-height:44px}</style>
