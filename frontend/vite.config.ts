import {defineConfig} from 'vite';
import vue from '@vitejs/plugin-vue';
import {localPort} from './scripts/local-port.mjs';
const {url, devPort} = localPort();
export default defineConfig({base:'/inventory/',plugins:[vue(),{name:'ui-kit-dev-entry',configureServer(server){server.middlewares.use((req,res,next)=>{if(req.url==='/ui-kit'||req.url==='/ui-kit/'){res.writeHead(302,{Location:'/inventory/#/ui-kit'});res.end();return}next()})}}],server:{host:'127.0.0.1',port:devPort,strictPort:true,cors:{origin:[`http://127.0.0.1:${devPort}`,`http://localhost:${devPort}`]},proxy:{'/api':url}},preview:{host:'127.0.0.1',port:devPort,strictPort:true}});
