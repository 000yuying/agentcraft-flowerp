<script setup lang="ts">
import './ui.css';
import {useId} from 'vue';
withDefaults(defineProps<{label:string;modelValue?:string;error?:string;hint?:string;disabled?:boolean;type?:string}>(),{type:'text'});
defineEmits<{'update:modelValue':[value:string]}>();
const id=useId();
</script>
<template><div class="ac-input"><label :for="id">{{label}}</label><input :id="id" :type="type" :value="modelValue" :disabled="disabled" :aria-invalid="error?true:undefined" :aria-describedby="error||hint?id+'-message':undefined" @input="$emit('update:modelValue',($event.target as HTMLInputElement).value)"><p v-if="error||hint" :id="id+'-message'" :class="{'ac-error':error}">{{error||hint}}</p></div></template>
