<script setup lang="ts">
import './ui.css';
import {ref,watch,onBeforeUnmount,onMounted,useId} from 'vue';
const props=defineProps<{open:boolean;title:string;small?:boolean}>();
const emit=defineEmits<{close:[]}>();
const dialog=ref<HTMLDialogElement>();
const titleId=useId();
let previous:HTMLElement|null=null;
function sync(open:boolean){if(open){previous=document.activeElement as HTMLElement;dialog.value?.showModal();const target=dialog.value?.querySelector<HTMLElement>('input:not([type="hidden"]):not(:disabled),textarea:not(:disabled),select:not(:disabled)')??dialog.value?.querySelector<HTMLElement>('.ac-actions .primary:not(:disabled),.ac-actions button:not(:disabled)');target?.focus()}else{dialog.value?.close();previous?.focus()}}
watch(()=>props.open,sync,{flush:'post'});
onMounted(()=>sync(props.open));
onBeforeUnmount(()=>{dialog.value?.close();previous?.focus()});
</script>
<template><dialog ref="dialog" class="ac-dialog" :class="{small}" :aria-labelledby="titleId" @cancel.prevent="emit('close')" @close="emit('close')"><h2 :id="titleId">{{title}}</h2><slot/><div class="ac-actions"><slot name="actions"/><button type="button" class="ac-button secondary" @click="emit('close')">關閉</button></div></dialog></template>
