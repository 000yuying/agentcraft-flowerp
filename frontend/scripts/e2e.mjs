import {spawn,spawnSync} from 'node:child_process';
import {mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {resolve,join} from 'node:path';
import {randomBytes,randomUUID} from 'node:crypto';
import process from 'node:process';
import {localPort} from './local-port.mjs';
const root=resolve('..'),backend=join(root,'backend');
try{process.loadEnvFile(join(backend,'.env'))}catch(error){if(error.code!=='ENOENT')throw error}
const {port, url:appURL}=localPort();
const url=new URL(process.env.DATABASE_URL??'');
if(!['127.0.0.1','localhost'].includes(url.hostname)||!/(?:_erp_s003|_e2e)$/.test(url.pathname))throw new Error('E2E 只允許明確命名的本機獨立驗收資料庫');
const temporary=await mkdtemp(join(tmpdir(),'flowerp-e2e-'));
const binary=join(temporary,'app');
const env={...process.env,GOCACHE:join(backend,'.cache/go-build'),GOPROXY:'off',GOFLAGS:'-mod=mod',APP_ENV:'testing',APP_DEBUG:'false',APP_PORT:String(port),APP_URL:appURL,CACHE_STORE:'memory',SESSION_DRIVER:'memory',OTEL_SDK_DISABLED:'true',APP_KEY:'base64:'+randomBytes(32).toString('base64')};
function run(command,args,input){
 const result=spawnSync(command,args,{cwd:backend,env,encoding:'utf8',input,timeout:180000,maxBuffer:4*1024*1024});
 if(result.status!==0){
  let detail=(result.stderr??'')+'\n'+(result.stdout??'');
  for(const value of [input?.trim(),env.APP_KEY,env.DATABASE_URL].filter(Boolean))detail=detail.replaceAll(value,'[已遮蔽]');
  throw new Error(`驗收準備指令失敗：${args[0]}；結束碼 ${result.status}；${detail.slice(-1500)}`);
 }
}
let server;
try{
 run('go',['build','-o',binary,'.']);run(binary,['migrate']);
 for(const role of ['operator','viewer','purchaser','manager']){
  const email=`e2e-${role}-${randomUUID()}@example.invalid`,password=randomBytes(24).toString('base64url');
  run(binary,['inventory:create-user','--email',email,'--role',role,'--password-stdin'],`${password}\n`);
  env[`ERP_E2E_${role.toUpperCase()}_EMAIL`]=email;env[`ERP_E2E_${role.toUpperCase()}_PASSWORD`]=password;
 }
 run(binary,['inventory:seed-demo','--yes']);
 server=spawn(binary,['serve','--host','127.0.0.1','--port',String(port)],{cwd:backend,env,stdio:'ignore'});
 let ready=false;
 for(let attempt=0;attempt<60;attempt++){
  if(server.exitCode!==null)throw new Error(`驗收服務未能啟動；請確認 ${port} 未被占用`);
  try{const response=await fetch(`${appURL}/up`);if(response.ok){ready=true;break}}catch{}
  await new Promise(resolve=>setTimeout(resolve,250));
 }
 if(!ready)throw new Error('驗收服務啟動逾時');
 const child=spawn(process.execPath,['node_modules/@playwright/test/cli.js','test',...process.argv.slice(2)],{cwd:resolve('.'),env,stdio:'inherit'});
 const code=await new Promise(resolve=>child.on('exit',resolve));
 process.exitCode=code??1;
}finally{
 if(server&&server.exitCode===null){server.kill('SIGTERM');await new Promise(resolve=>server.once('exit',resolve))}
 await rm(temporary,{recursive:true,force:true});
}
