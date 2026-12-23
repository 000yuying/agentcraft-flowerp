<script setup lang="ts">
import { nextTick, ref, watch } from 'vue';
import { FileQuestionMark, LoaderCircle, ServerCrash, ShieldAlert, Wrench } from '@lucide/vue';
import BrandLogo from './BrandLogo.vue';
import UiButton from './ui/UiButton.vue';
const props=withDefaults(defineProps<{kind:'404'|'500'|'403'|'maintenance';retrying?:boolean}>(),{retrying:false});
const emit=defineEmits<{retry:[]}>();
const content={
 '404':{icon:FileQuestionMark,title:'找不到這個頁面',description:'網址可能輸入錯誤。請確認網址，或輸入單號重新查詢。',label:'找不到頁面'},
 '500':{icon:ServerCrash,title:'系統出了點問題',description:'目前無法取得資料，請稍候重試。若剛才送出入庫作業，請先查詢原單據確認結果。',label:'系統錯誤'},
 '403':{icon:ShieldAlert,title:'你目前沒有操作權限',description:'目前帳號無法查看這些資料，請向管理人員確認權限。',label:'沒有權限'},
 maintenance:{icon:Wrench,title:'系統維護中',description:'目前暫停使用，請稍後重試。',label:'系統公告'},
};
const code=ref(''),root=ref<HTMLElement|null>(null);
// 沿用點收入庫頁既有的單號查詢：帶入單號後由該頁查詢。
function lookup(){const value=code.value.trim();location.hash=value?'/receiving/'+encodeURIComponent(value):'/receiving'}
// 重試期間按鈕不用 disabled，鍵盤焦點才會留在原處。
function retry(){if(!props.retrying)emit('retry')}
watch(()=>props.kind,async()=>{await nextTick();if(document.activeElement===document.body)root.value?.focus()});
</script>
<template>
 <main id="main" ref="root" tabindex="-1" class="error-page" :data-error="kind">
  <header class="error-header"><BrandLogo class="logo-full" tone="onDark" :size="20"/><BrandLogo class="logo-mark" tone="onDark" :wordmark="false" :size="22"/><span class="error-context">{{content[kind].label}}</span><b class="error-code">{{kind==='maintenance'?'維護':kind}}</b></header>
  <div class="error-content">
   <section class="error-body" aria-labelledby="error-title">
    <span class="error-icon" :class="'state-'+kind"><component :is="content[kind].icon" :stroke-width="1.8" aria-hidden="true"/></span>
    <h1 id="error-title">{{content[kind].title}}</h1><p>{{content[kind].description}}</p>
   </section>
   <div class="error-actions">
    <template v-if="kind==='404'">
     <form class="error-search only-desktop" role="search" @submit.prevent="lookup">
      <label class="sr-only" for="error-code">入庫單號或供應商單號</label>
      <input id="error-code" v-model="code" maxlength="128" placeholder="例如 IN-20261207-0001">
      <div class="error-row"><a class="ac-button primary normal" href="#/">回到總覽</a><button type="submit" class="ac-button secondary normal">搜尋單號</button></div>
     </form>
     <a class="ac-button primary normal only-mobile" href="#/receiving">輸入單號查詢</a><a class="ac-button secondary normal only-mobile" href="#/">回到首頁</a>
    </template>
    <template v-else-if="kind==='403'"><a class="ac-button primary normal" href="#/">回到首頁</a><UiButton variant="secondary" disabled>申請權限（尚未提供）</UiButton></template>
    <template v-else>
     <UiButton :aria-busy="retrying||undefined" :aria-disabled="retrying||undefined" @click="retry"><LoaderCircle v-if="retrying" :stroke-width="1.8" aria-hidden="true"/>{{retrying?'重試中…':'重試'}}</UiButton>
     <template v-if="kind==='500'"><UiButton variant="secondary" disabled>回報問題（尚未提供）</UiButton><a class="ac-button secondary normal" href="#/">回到首頁</a></template>
     <template v-else><a class="ac-button secondary normal" href="#/">回到首頁</a><UiButton variant="secondary" disabled>查看維護進度（尚未提供）</UiButton><UiButton variant="secondary" disabled>繼續離線作業（尚未提供）</UiButton></template>
    </template>
   </div>
  </div>
 </main>
</template>
<style scoped>
.error-page{min-height:100dvh;display:flex;flex-direction:column;background:var(--ac-surface);color:var(--ac-text)}
.error-header{min-height:44px;display:flex;align-items:center;gap:10px;padding:8px 14px;background:var(--ac-nav-bg);color:var(--ac-nav-active-text);flex-wrap:wrap}
.error-header .logo-mark{display:none}
.error-context{font-size:12px;color:var(--ac-nav-text)}
.error-code{margin-left:auto;display:inline-flex;align-items:center;height:22px;padding:0 8px;border-radius:var(--ac-radius-5);background:var(--ac-nav-active-bg);color:var(--ac-brand);font-family:var(--ac-font-mono);font-size:12px}
.error-content{flex:1;display:flex;flex-direction:column;justify-content:center;padding:32px 0}
.error-body{display:flex;flex-direction:column;align-items:center;gap:9px;text-align:center;padding:12px 40px}
.error-body h1{font-size:20px;line-height:1.6;margin:0}
.error-body p{max-width:520px;color:var(--ac-muted);font-size:14px;line-height:1.7;margin:0}
.error-icon{display:grid;place-items:center;width:46px;height:46px;border-radius:50%;background:var(--ac-chip);color:var(--ac-muted)}
.error-icon svg{width:24px;height:24px}
.error-icon.state-500{background:var(--ac-danger-bg);color:var(--ac-danger)}
.error-icon.state-403{background:var(--ac-diff-bg);color:var(--ac-warning)}
.error-icon.state-maintenance{background:var(--ac-info-bg);color:var(--ac-info)}
.error-actions{display:flex;flex-wrap:wrap;justify-content:center;gap:10px;padding:4px 24px 0}
.error-actions a{text-decoration:none}
.error-search{display:flex;flex-direction:column;align-items:center;gap:13px}
.error-search input{width:340px;height:44px;box-sizing:border-box;padding:0 14px;border:1px solid var(--ac-border-strong);border-radius:8px;background:var(--ac-bg);color:var(--ac-text);font-family:var(--ac-font-mono);font-size:14px}
.error-row{display:flex;gap:10px}
.error-actions .only-mobile{display:none}
@media(max-width:767px){
 .error-page{background:var(--ac-bg-secondary)}
 .error-header{padding:14px 18px}
 .error-header .logo-full{display:none}.error-header .logo-mark{display:inline-flex}
 .error-context{font-size:16px;font-weight:700;color:var(--ac-nav-active-text)}
 .error-code{height:auto;padding:0;background:none;color:var(--ac-nav-text);font-size:13px;font-weight:400}
 .error-content{padding:0}
 .error-body{flex:1;justify-content:center;gap:14px;padding:32px 24px}
 .error-icon{width:64px;height:64px}.error-icon svg{width:28px;height:28px}
 .error-actions{position:sticky;bottom:0;flex-direction:column;gap:8px;padding:12px 14px max(22px,env(safe-area-inset-bottom));background:var(--ac-bg);border-top:1px solid var(--ac-border)}
 .error-actions .only-desktop{display:none}
 .error-actions .only-mobile{display:inline-flex}
 .error-actions :deep(.ac-button){width:100%;height:auto;min-height:52px;border-radius:12px;font-size:16px}
}
</style>
