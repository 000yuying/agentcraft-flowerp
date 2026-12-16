<script setup lang="ts">
import { ArrowLeft } from '@lucide/vue';
import {ref} from 'vue';
import UiButton from '../components/ui/UiButton.vue';
import UiChip from '../components/ui/UiChip.vue';
import UiBadge from '../components/ui/UiBadge.vue';
import UiInput from '../components/ui/UiInput.vue';
import UiTable from '../components/ui/UiTable.vue';
import UiMetric from '../components/ui/UiMetric.vue';
import UiSidebar from '../components/ui/UiSidebar.vue';
import UiPageHeader from '../components/ui/UiPageHeader.vue';
import UiDialog from '../components/ui/UiDialog.vue';
import UiMobileBar from '../components/ui/UiMobileBar.vue';
import UiNotice from '../components/ui/UiNotice.vue';
import UiState from '../components/ui/UiState.vue';
import '../components/ui/ui.css';
const themes=['light','dark'] as const;
const states=['一般','hover','focus','disabled','載入中'] as const;
const tones=['ok','warn','bad','info','mute'] as const;
const kinds=['empty','search','loading','offline','404','403','500'] as const;
const selected=ref(false),value=ref(''),dialog=ref('');
const columns=[{key:'name',label:'商品'},{key:'quantity',label:'數量',numeric:true}];
const rows=[{name:'測試商品 A',quantity:120},{name:'測試商品 B',quantity:24}];
const nav=[{label:'庫存',href:'#inventory',count:3},{label:'入庫單',href:'#orders'},{label:'報表',href:'#reports',disabled:true}];
function demoClass(state:string){return state==='hover'?'ac-demo-hover':state==='focus'?'ac-demo-focus':undefined}
</script>
<template><main class="ac-kit"><h1>ERP-S065 基礎元件展示</h1><p>開發模式專用。hover／focus 樣本以相同樣式固定呈現，也可用滑鼠與 Tab 操作。非互動元件沒有 disabled 或 focus 狀態。</p>
<section v-for="theme in themes" :key="theme" class="ac-theme" :data-theme="theme" :aria-label="theme==='light'?'淺色元件':'深色元件'">
<h2>{{theme==='light'?'淺色':'深色'}}</h2>
<UiPageHeader title="基礎元件" :breadcrumbs="[{label:'展示首頁',href:'#ui-kit'},{label:'元件'}]"><UiButton @click="dialog=theme+'normal'">開啟對話框</UiButton><UiButton variant="secondary" @click="dialog=theme+'small'">小型對話框</UiButton></UiPageHeader>
<section class="ac-kit-section"><h3>按鈕</h3><div class="ac-kit-grid"><div v-for="state in states" :key="state" class="ac-kit-sample"><small>{{state}}</small><template v-for="size in (['normal','large'] as const)" :key="size"><UiButton v-for="variant in (['primary','secondary'] as const)" :key="variant" :variant="variant" :size="size" :class="demoClass(state)" :disabled="state==='disabled'" :loading="state==='載入中'">{{variant==='primary'?'主要':'次要'}}・{{size==='large'?'52':'44'}}</UiButton></template></div></div></section>
<section class="ac-kit-section"><h3>篩選晶片</h3><div class="ac-kit-grid"><div v-for="state in states.slice(0,4)" :key="state" class="ac-kit-sample"><small>{{state}}</small><UiChip v-model:selected="selected" :class="demoClass(state)" :disabled="state==='disabled'">可切換篩選</UiChip><UiChip selected :class="demoClass(state)" :disabled="state==='disabled'">已選取</UiChip></div></div></section>
<section class="ac-kit-section"><h3>狀態標籤</h3><div class="ac-actions"><UiBadge v-for="tone in tones" :key="tone" :tone="tone">{{{ok:'已完成',warn:'待確認',bad:'異常',info:'資訊',mute:'未開始'}[tone]}}</UiBadge></div></section>
<section class="ac-kit-section"><h3>輸入框</h3><div class="ac-kit-grid"><UiInput v-for="state in ['一般','hover','focus','disabled','錯誤']" :key="state" v-model="value" :label="state" :class="demoClass(state)" :disabled="state==='disabled'" :error="state==='錯誤'?'請填寫正確的單號':undefined" hint="輸入單號"/></div></section>
<section class="ac-kit-section"><UiTable caption="庫存與選取列" :columns="columns" :rows="rows" :selected-index="1"/><div class="ac-kit-grid"><UiMetric label="今日入庫" value="1,280" description="實際點收數量"/><UiMetric label="今日入庫" value="" loading/><UiMetric label="今日入庫" value="" error="無法載入，請重試"/></div><UiTable caption="載入中" :columns="columns" :rows="[]" loading/><UiTable caption="錯誤" :columns="columns" :rows="[]" error="無法載入庫存，請重試"/><UiTable caption="空資料" :columns="columns" :rows="[]"/></section>
<section class="ac-kit-section"><h3>側欄與手機列</h3><div class="ac-kit-grid"><UiSidebar :items="nav" current="#inventory" person="示範人員" position="入庫員" warehouse="示範倉" employee-id="E-000"/><UiMobileBar title="點收入庫"><template #navigation><UiButton variant="secondary" aria-label="返回展示頁"><ArrowLeft :stroke-width="1.8" aria-hidden="true" /></UiButton></template><p>手機內容區；操作列固定於捲動區底部。</p><template #action><UiButton size="large">確認入庫</UiButton></template></UiMobileBar></div></section>
<section class="ac-kit-section"><h3>提示列</h3><UiNotice v-for="tone in (['ok','warn','bad','info'] as const)" :key="tone" :tone="tone" :title="{ok:'已完成作業',warn:'確認後無法修改',bad:'無法儲存',info:'資料已更新'}[tone]">請確認畫面資訊。<template #action><UiButton variant="secondary">查看詳情</UiButton></template></UiNotice></section>
<section class="ac-kit-section"><h3>狀態頁</h3><div class="ac-kit-grid"><UiState v-for="kind in kinds" :key="kind" :kind="kind"><template v-if="kind!=='loading'" #action><UiButton>{{kind==='empty'?'建立資料':kind==='search'?'清除條件':kind==='403'?'聯絡管理人員':kind==='404'?'返回首頁':'重新載入'}}</UiButton></template></UiState></div></section>
<UiDialog v-for="size in ['normal','small']" :key="size" :open="dialog===theme+size" :small="size==='small'" title="確認作業" @close="dialog=''"><p>此對話框支援 Tab 焦點限制、Escape 關閉與關閉後返回原按鈕。</p><UiInput label="備註"/><template #actions><UiButton @click="dialog=''">確認</UiButton></template></UiDialog>
</section></main></template>
