import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtempSync,writeFileSync,rmSync,readFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {parseEnv} from 'node:util';
import {defaultPort,localPort} from '../../scripts/local-port.mjs';

test('本機埠號：缺檔預設、環境檔、程序優先與衍生網址', () => {
 const dir=mkdtempSync(join(tmpdir(),'erp-port-'));
 const file=join(dir,'.env');
 try {
  assert.deepEqual(localPort({},file),{port:defaultPort,url:`http://127.0.0.1:${defaultPort}`,devPort:defaultPort+2});
  assert.equal(localPort({APP_PORT:''},file).port,defaultPort);
  writeFileSync(file,'APP_PORT=9230\n');
  assert.deepEqual(localPort({},file),{port:9230,url:'http://127.0.0.1:9230',devPort:9232});
  assert.equal(localPort({APP_PORT:'9240'},file).port,9240);
  for(const APP_PORT of ['0','65534','abc','-1']) assert.throws(()=>localPort({APP_PORT},file));
 } finally { rmSync(dir,{recursive:true,force:true}); }
});

test('Vite 與 Playwright 使用相同 APP_PORT 衍生代理、來源及 baseURL', async () => {
 const before=process.env.APP_PORT;
 process.env.APP_PORT='9230';
 try {
  const {resolveConfig}=await import('vite');
  const config=await resolveConfig({configFile:new URL('../../vite.config.ts',import.meta.url).pathname},'serve');
  assert.equal(config.server.port,9232);
  assert.equal(config.server.proxy['/api'],'http://127.0.0.1:9230');
  assert.deepEqual(config.server.cors.origin,['http://127.0.0.1:9232','http://localhost:9232']);
  const {default:playwright}=await import('../../playwright.config.ts');
  assert.equal(playwright.use.baseURL,'http://127.0.0.1:9230');
 } finally {
  if(before===undefined) delete process.env.APP_PORT;
  else process.env.APP_PORT=before;
 }
});


test('環境範例與集中預設值一致', () => {
 const example=parseEnv(readFileSync(new URL('../../../backend/.env.example',import.meta.url),'utf8'));
 assert.equal(Number(example.APP_PORT),defaultPort);
});
