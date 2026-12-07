import {spawnSync} from 'node:child_process';
import {existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync, openSync, closeSync, readFileSync} from 'node:fs';
import {resolve, dirname} from 'node:path';
import {fileURLToPath} from 'node:url';
import {tmpdir} from 'node:os';

const root=resolve(dirname(fileURLToPath(import.meta.url)),'..');
export function connection(value){
 if(!value)throw new Error('缺少 DATABASE_URL');
 let url;try{url=new URL(value)}catch{throw new Error('DATABASE_URL 格式錯誤')}
 if(!['postgres:','postgresql:'].includes(url.protocol)||!url.hostname||url.pathname.length<2)throw new Error('DATABASE_URL 格式錯誤');
 // libpq 與 Go 必須使用同一組連線選項；不支援的選項明確拒絕。
 for(const key of url.searchParams.keys())if(!['sslmode'].includes(key))throw new Error('不支援的 DATABASE_URL 查詢選項');
 return {url,env:{...process.env,PGHOST:url.hostname,PGPORT:url.port||'5432',PGUSER:decodeURIComponent(url.username),PGPASSWORD:decodeURIComponent(url.password),PGDATABASE:decodeURIComponent(url.pathname.slice(1)),PGSSLMODE:url.searchParams.get('sslmode')||'prefer',PGCONNECT_TIMEOUT:'5'}};
}
export function restoreName(name,source){
 if(!/^flowerp_erp_s003_restore_[a-z0-9_]{1,32}$/.test(name)||name===source)throw new Error('還原只能使用另一個 flowerp_erp_s003_restore_ 臨時資料庫');
 return name;
}
function execute(bin,args,env,cwd=root,keepOutput=false){
 const r=spawnSync(bin,args,{env,cwd,encoding:'utf8',timeout:600000,maxBuffer:32*1024*1024});
 if(r.status!==0&&!(keepOutput&&r.stdout))throw new Error('子程序執行失敗：'+bin.split('/').at(-1)+'（已隱藏可能含敏感資訊的輸出）');return r.stdout;
}
function main(){
 const [mode,file,name]=process.argv.slice(2);
 if(!['backup','restore','verify','performance'].includes(mode))throw new Error('用法：backup <檔案> | restore <檔案> <臨時庫名> | verify | performance');
 if(mode==='restore'&&(!file||!existsSync(file)))throw new Error('備份檔不存在');
 let value=process.env.DATABASE_URL;
 if(value===undefined){
  // 僅讀 DATABASE_URL，不將 .env 當 shell 程式執行。
  const path=resolve(root,'backend/.env');
  if(existsSync(path))for(const line of readFileSync(path,'utf8').split(/\r?\n/)){
   const match=line.match(/^\s*(?:export\s+)?DATABASE_URL\s*=\s*(.*?)\s*$/);
   if(match){value=match[1];if((value.startsWith('"')&&value.endsWith('"'))||(value.startsWith("'")&&value.endsWith("'")))value=value.slice(1,-1);break}
  }
 }
 const {url,env}=connection(value);const source=env.PGDATABASE;
 const pg=(tool,args,database=source)=>execute('/opt/homebrew/opt/libpq/bin/'+tool,args,{...env,PGDATABASE:database});
 const sql=(text,database=source)=>pg('psql',['-X','-v','ON_ERROR_STOP=1','-Atc',text],database).trim();
 const create=(database)=>sql('CREATE DATABASE "'+database+'" TEMPLATE template0','postgres');
 const drop=(database)=>sql('DROP DATABASE "'+database+'"','postgres');
 const go=(database,args,keepOutput=false)=>{const target=new URL(url);target.pathname='/'+database;return execute('go',args,{...process.env,DATABASE_URL:target.href,GOCACHE:resolve(root,'backend/.cache/go-build'),GOPROXY:'off'},resolve(root,'backend'),keepOutput)};
 const backup=(path,database)=>{
  const fd=openSync(path,'wx',0o600);closeSync(fd);
  try{pg('pg_dump',['--format=custom','--no-owner','--no-acl','--file',path],database)}catch(e){rmSync(path,{force:true});throw e}
 };
 const restore=(path,database)=>{
  restoreName(database,source);
  if(sql("select 1 from pg_database where datname='"+database+"'",'postgres')==='1')throw new Error('目標庫已存在');
  create(database);
  try{pg('pg_restore',['--exit-on-error','--no-owner','--no-acl','--dbname',database,path],database)}catch(e){drop(database);throw e}
 };
 if(mode==='backup'){if(!file)throw new Error('請指定備份檔');backup(resolve(file),source);console.log('備份完成');return}
 if(mode==='restore'){restore(resolve(file),name);console.log('還原完成；核對後請手動刪除臨時庫');return}
 if(!['127.0.0.1','localhost'].includes(url.hostname))throw new Error('驗證及量測只允許本機 PostgreSQL');
 const suffix=Date.now()+'_'+process.pid;
 const fixture='flowerp_erp_s003_fixture_'+suffix;
 const restored='flowerp_erp_s003_restore_'+suffix;
 const temp=mkdtempSync(resolve(tmpdir(),'erp-s003-'));const archive=resolve(temp,'backup.dump');
 let madeFixture=false,madeRestore=false;
 try{
  create(fixture);madeFixture=true;go(fixture,['run','.','migrate']);
  if(mode==='performance'){
   const raw=go(fixture,['run','./cmd/erp-baseline'],true);
   const report=JSON.parse(raw);const dir=resolve(root,'docs/performance');mkdirSync(dir,{recursive:true});
   writeFileSync(resolve(dir,'ERP-S003-'+suffix+'.json'),raw,{flag:'wx'});console.log('效能原始 JSON 已寫入 docs/performance/');
   if(Object.values(report.results).some(s=>s.errors>0))throw new Error('量測含操作錯誤，原始資料已保留');return;
  }
  go(fixture,['run','./cmd/erp-baseline','seed']);backup(archive,fixture);
  restore(archive,restored);madeRestore=true;
  const snapshot=(database)=>sql("select json_build_object('products',(select json_agg(t order by id) from products t),'receipts',(select json_agg(t order by id) from stock_receipts t))::text",database);
  if(snapshot(fixture)!==snapshot(restored))throw new Error('商品／庫存／入庫／冪等鍵不一致');
  go(restored,['run','./cmd/erp-baseline','continue']);
  // 反向案例也經過相同的公開入口檢查。
  let rejected=false;try{restore(archive,restored)}catch(e){if(e.message==='目標庫已存在')rejected=true;else throw e}
  if(!rejected)throw new Error('未拒絕已存在目標庫');
  console.log('備份還原比對、還原後入庫及目標庫已存在反向案例通過');
 }finally{
  try{if(madeRestore)drop(restored)}finally{try{if(madeFixture)drop(fixture)}finally{rmSync(temp,{recursive:true,force:true})}}
 }
}
if(process.argv[1]&&resolve(process.argv[1])===fileURLToPath(import.meta.url)){
 try{main()}catch(error){console.error(error.message);process.exitCode=1}
}
