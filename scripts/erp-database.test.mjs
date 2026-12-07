import {test} from 'node:test';
import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {connection,restoreName} from './erp-database.mjs';
test('缺少連線與無效連線明確失敗',()=>{
 assert.throws(()=>connection(''),/缺少 DATABASE_URL/);
 assert.throws(()=>connection('secret'),/格式錯誤/);
 assert.throws(()=>connection('postgres://localhost/db?password=secret'),/不支援/);
 const r=spawnSync(process.execPath,['scripts/erp-database.mjs','backup','unused.dump'],{env:{...process.env,DATABASE_URL:''},encoding:'utf8'});
 assert.equal(r.status,1);assert.match(r.stderr,/缺少 DATABASE_URL/);
});
test('備份檔不存在在連線前失敗',()=>{
 const r=spawnSync(process.execPath,['scripts/erp-database.mjs','restore','/nonexistent/erp-backup.dump','flowerp_erp_s003_restore_test'],{encoding:'utf8'});
 assert.equal(r.status,1);assert.match(r.stderr,/備份檔不存在/);
});
test('拒絕原庫、任意名稱與 SQL 注入',()=>{
 for(const name of ['production','flowerp_erp_s003_restore_same',"flowerp_erp_s003_restore_';drop"]){assert.throws(()=>restoreName(name,'flowerp_erp_s003_restore_same'))}
 assert.equal(restoreName('flowerp_erp_s003_restore_test','source'),'flowerp_erp_s003_restore_test');
});
