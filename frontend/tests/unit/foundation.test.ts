import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {createRequire} from 'node:module';
import {pathToFileURL} from 'node:url';
import {parse,compileScript} from '@vue/compiler-sfc';
import ts from 'typescript';
import {createSSRApp} from 'vue';
import {renderToString} from 'vue/server-renderer';
const require=createRequire(import.meta.url);
async function component(name:string){
 const filename=new URL(`../../src/components/ui/${name}.vue`,import.meta.url);
 const {descriptor}=parse(await readFile(filename,'utf8'));
 const compiled=compileScript(descriptor,{id:name,inlineTemplate:true});
 const code=ts.transpileModule(compiled.content.replace("import './ui.css';",''),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ESNext}}).outputText.replace(/from ['"]@lucide\/vue['"]/g,`from ${JSON.stringify(pathToFileURL(require.resolve('@lucide/vue')).href)}`).replace(/from ['"]vue['"]/g,`from ${JSON.stringify(pathToFileURL(require.resolve('vue')).href)}`);
 return (await import('data:text/javascript;base64,'+Buffer.from(code).toString('base64'))).default;
}
async function render(name:string,props:Record<string,unknown>){return renderToString(createSSRApp(await component(name),props))}
test('按鈕載入鎖定、次要大型與晶片選取有原生語意',async()=>{
 const button=await render('UiButton',{loading:true,variant:'secondary',size:'large'});
 assert.match(button,/disabled/);assert.match(button,/aria-busy="true"/);assert.match(button,/secondary large/);assert.match(button,/type="button"/);
 assert.match(await render('UiChip',{selected:true}),/aria-pressed="true"/);
 assert.match(await render('UiChip',{disabled:true}),/disabled/);
});
test('輸入框連結標籤及錯誤，值安全跳脫',async()=>{
 const input=await render('UiInput',{label:'單號',modelValue:'<script>',error:'請填寫單號'});
 const id=input.match(/<input id="([^"]+)"/)?.[1];assert.ok(id);
 assert.ok(input.includes(`for="${id}"`));assert.ok(input.includes(`aria-describedby="${id}-message"`));
 assert.match(input,/aria-invalid="true"/);assert.match(input,/&lt;script&gt;/);assert.match(input,/請填寫單號/);
});
test('表格使用欄標題、數字欄及選取列，側欄停用項目沒有連結',async()=>{
 const table=await render('UiTable',{caption:'庫存',columns:[{key:'qty',label:'數量',numeric:true}],rows:[{qty:12}],selectedIndex:0});
 assert.match(await render('UiTable',{caption:'庫存',columns:[],rows:[],error:'讀取失敗'}),/role="alert"/);
 assert.match(await render('UiMetric',{label:'入庫',value:'',loading:true}),/aria-busy="true"/);
 assert.match(table,/<caption>庫存/);assert.match(table,/scope="col"/);assert.match(table,/class="selected"/);assert.match(table,/class="numeric"/);
 const sidebar=await render('UiSidebar',{items:[{label:'庫存',href:'#stock'},{label:'報表',href:'#reports',disabled:true}],current:'#stock',person:'示範人員'});
 assert.match(sidebar,/aria-current="page"/);assert.match(sidebar,/aria-disabled="true"/);assert.doesNotMatch(sidebar,/href="#reports"/);
});
test('標籤五型都有圖示；七種狀態都有說明，載入及錯誤提示可被輔助工具讀取',async()=>{
 for(const tone of ['ok','warn','bad','info','mute'])assert.match(await render('UiBadge',{tone}),/aria-hidden="true"/);
 for(const kind of ['empty','search','loading','offline','404','403','500']){const html=await render('UiState',{kind});assert.match(html,/<h2>/);assert.match(html,/<p>/);if(kind==='loading')assert.match(html,/aria-busy="true"/)}
 assert.match(await render('UiNotice',{tone:'bad',title:'儲存失敗'}),/role="alert"/);
 assert.match(await render('UiMetric',{label:'入庫',value:'1,280'}),/1,280/);
 assert.match(await render('UiPageHeader',{title:'庫存',breadcrumbs:[{label:'庫存'}]}),/aria-current="page"/);
 assert.match(await render('UiMobileBar',{title:'點收'}),/<footer>/);
 assert.match(await render('UiDialog',{open:false,title:'確認'}),/<dialog/);
});
const css=await readFile(new URL('../../src/tokens.css',import.meta.url),'utf8');
const blocks=[...css.matchAll(/([^{}]+)\{([^{}]+)\}/g)];
function values(dark:boolean){const result:Record<string,string>={};for(const [,selector,body] of blocks){if(selector.includes(':root')&&(!selector.includes('dark')||dark)&&(!selector.includes('not(')||dark)){for(const [,key,value] of body.matchAll(/(--ac-[\w-]+):([^;]+);/g))result[key]=value.trim()}}return result}
function contrast(a:string,b:string){function lum(hex:string){const rgb=hex.slice(1).match(/../g)!.map(v=>parseInt(v,16)/255).map(v=>v<=.04045?v/12.92:((v+.055)/1.055)**2.4);return rgb[0]*.2126+rgb[1]*.7152+rgb[2]*.0722}const x=lum(a),y=lum(b);return (Math.max(x,y)+.05)/(Math.min(x,y)+.05)}
test('淺深色文字、狀態、停用與側欄配色至少 4.5:1，焦點至少 3:1',()=>{
 for(const dark of [false,true]){const v=values(dark);for(const [fg,bg] of [['text','bg'],['muted','bg'],['text','field'],['muted','chip'],['muted','table-head'],['text','selected'],['brand-text','brand'],['success','ok-bg'],['diff-text','diff-bg'],['danger','danger-bg'],['info','info-bg'],['nav-text','nav-bg'],['nav-active-text','nav-active-bg']])assert.ok(contrast(v['--ac-'+fg],v['--ac-'+bg])>=4.5,`${dark}: ${fg}/${bg}`);assert.ok(contrast(v['--ac-focus'],v['--ac-bg'])>=3)}
 assert.equal(values(false)['--ac-bg'],'#FFFFFF');assert.equal(values(false)['--ac-surface'],'#EBEDEF');assert.equal(values(true)['--ac-selected'],'#22201A');
});
test('基礎元件只透過 tokens 設定色彩，開發入口使用 Vite DEV 限制',async()=>{
 const styles=await readFile(new URL('../../src/components/ui/ui.css',import.meta.url),'utf8');
 assert.doesNotMatch(styles,/#[0-9a-f]{3,8}\b|rgba?\(/i);
 const main=await readFile(new URL('../../src/main.ts',import.meta.url),'utf8');assert.match(main,/import\.meta\.env\.DEV &&/);
});
test('初驗修正：人員卡完整資訊與資料載入骨架保留朗讀語意',async()=>{
 const sidebar=await render('UiSidebar',{items:[],person:'示範人員',position:'入庫員',warehouse:'示範倉',employeeId:'E-000'});
 for(const text of ['ac-person-avatar','示範人員','入庫員','示範倉','E-000'])assert.ok(sidebar.includes(text));
 const table=await render('UiTable',{caption:'庫存',columns:[{key:'qty',label:'數量'}],rows:[{qty:999}],loading:true});
 assert.equal((table.match(/class="ac-skeleton"/g)||[]).length,3);assert.doesNotMatch(table,/>999</);assert.match(table,/role="status"/);
 const metric=await render('UiMetric',{label:'入庫',value:'999',loading:true});
 assert.match(metric,/ac-metric-skeleton/);assert.match(metric,/role="status"/);assert.doesNotMatch(metric,/>999</);
});
test('圖示修正：前端沒有符號圖示或自繪圖示，Lucide 使用指定筆畫與無障礙屬性',async()=>{
 const {readdir}=await import('node:fs/promises');
 async function scan(url:URL){for(const entry of await readdir(url,{withFileTypes:true})){const path=new URL(entry.name+(entry.isDirectory()?'/':''),url);if(entry.isDirectory())await scan(path);else if(/\.(vue|ts|css)$/.test(entry.name)){const source=await readFile(path,'utf8');assert.doesNotMatch(source,/[▦♙✓◷▥⌂⚙▣▯☁◌▤≡⇄◉☰☾☀⚠ⓘ⊘⌕□←→↗＋]/,entry.name);if(entry.name.endsWith('.vue')&&!['BrandLogo.vue','ReceiptChart.vue'].includes(entry.name))assert.doesNotMatch(source,/<svg\b/,entry.name)}}}
 await scan(new URL('../../src/',import.meta.url));
 for(const tone of ['ok','warn','bad','info','mute']){const html=await render('UiBadge',{tone});assert.match(html,/<svg/);for(const attribute of ['stroke-width="1.8"','stroke="currentColor"','stroke-linecap="round"','stroke-linejoin="round"','aria-hidden="true"'])assert.ok(html.includes(attribute),attribute)}
});
test('本地字型：WOFF2 與授權存在，font-face 路徑、字重與 latin 範圍正確',async()=>{
 const source=await readFile(new URL('../../src/tokens.css',import.meta.url),'utf8');
 for(const name of ['inter','jetbrains-mono']){
 const filename=`${name}-latin-wght-normal.woff2`;
 const bytes=await readFile(new URL(`../../src/assets/fonts/${filename}`,import.meta.url));assert.equal(bytes.subarray(0,4).toString(),'wOF2');
 assert.ok((await readFile(new URL(`../../src/assets/fonts/${name}-LICENSE.txt`,import.meta.url),'utf8')).includes('SIL OPEN FONT LICENSE'));
 assert.ok(source.includes(`./assets/fonts/${filename}`));
 }
 assert.equal((source.match(/@font-face/g)||[]).length,2);assert.equal((source.match(/font-weight:100 900/g)||[]).length,2);assert.equal((source.match(/font-display:swap/g)||[]).length,2);assert.equal((source.match(/unicode-range:U\+0000-00FF/g)||[]).length,2);
 assert.doesNotMatch(source,/fonts\.googleapis|fonts\.gstatic/);
});
