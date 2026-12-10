import {defineConfig} from 'vite';
import vue from '@vitejs/plugin-vue';
import {localPort} from './scripts/local-port.mjs';
const {url, devPort} = localPort();
export default defineConfig({base:'/inventory/',plugins:[vue()],server:{host:'127.0.0.1',port:devPort,strictPort:true,cors:{origin:[`http://127.0.0.1:${devPort}`,`http://localhost:${devPort}`]},proxy:{'/api':url}},preview:{host:'127.0.0.1',port:devPort,strictPort:true}});
