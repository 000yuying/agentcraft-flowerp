import {spawnSync} from 'node:child_process';
import {resolve} from 'node:path';
const backend=resolve('backend');
try{process.loadEnvFile(resolve(backend,'.env'))}catch(error){if(error.code!=='ENOENT')throw error}
const target=new URL(process.env.DATABASE_URL??'');
if(!['localhost','127.0.0.1'].includes(target.hostname)||!target.pathname.endsWith('_erp_s003'))throw new Error('只允許明確命名的本機 _erp_s003 資料庫設定');
target.pathname='/agentcraft_erp_s003_concurrency';
const env={...process.env,DATABASE_URL:target.href,ERP_CONCURRENCY_DATABASE_URL:target.href};
const pg={...env,PGHOST:target.hostname,PGPORT:target.port||'5432',PGUSER:decodeURIComponent(target.username),PGPASSWORD:decodeURIComponent(target.password),PGDATABASE:'postgres',PGCONNECT_TIMEOUT:'5'};
const exists=spawnSync('psql',['-Atc',"select 1 from pg_database where datname='agentcraft_erp_s003_concurrency'"],{env:pg,encoding:'utf8'});
if(exists.status!==0)throw new Error('無法連接隔離 PostgreSQL 管理資料庫');
if(exists.stdout.trim()!=='1'&&spawnSync('psql',['-c','create database agentcraft_erp_s003_concurrency'],{env:pg,stdio:'ignore'}).status!==0)throw new Error('無法建立獨立併發資料庫');
for(const args of [['run','.','migrate'],['test','-race','./tests/feature','-run','TestReceiptConcurrentConnections','-v','-timeout','60s']]){
 const result=spawnSync('go',args,{cwd:backend,env,stdio:'inherit',timeout:180000});
 if(result.status!==0)throw new Error('併發驗證未通過');
}
