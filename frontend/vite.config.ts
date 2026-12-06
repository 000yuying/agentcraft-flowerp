import {defineConfig} from 'vite';
import vue from '@vitejs/plugin-vue';
export default defineConfig({base:'/inventory/',plugins:[vue()],server:{strictPort:true,proxy:{'/api':'http://127.0.0.1:8015'}}});
