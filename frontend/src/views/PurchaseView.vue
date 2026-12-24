<script setup lang="ts">
import {Check,Plus,Trash2} from '@lucide/vue';
import {computed,onMounted,ref} from 'vue';
import UiBadge from '../components/ui/UiBadge.vue';
import UiButton from '../components/ui/UiButton.vue';
import UiChip from '../components/ui/UiChip.vue';
import UiDialog from '../components/ui/UiDialog.vue';
import UiNotice from '../components/ui/UiNotice.vue';
import {ApiError,type InventoryOverviewResponse,type Order} from '../api';
import {formatNumber as fmt,dateTime} from '../lib/inventory';
import {offline} from '../lib/network';
import {MAX_LINES,applyPrices,describePurchaseError,eventLabels,parseItems,purchaseBody,reasonLabels,rejectionReasons,statusLabels,statusTones,totals,validatePurchase,type DraftLine,type PurchaseOrder} from '../lib/purchases';
import {api,can,workspace as w} from '../workspace';

const props=defineProps<{id:number;query:string}>();
interface Form {supplier_id:number;urgent:boolean;expected_date:string;note:string;lines:DraftLine[]}
const initial=parseItems(props.query);
const form=ref<Form>({supplier_id:w.suppliers.some(s=>s.id===initial.supplier)?initial.supplier:0,urgent:false,expected_date:'',note:'',lines:initial.lines.length?initial.lines:[{product_id:0,quantity:1,unit_price:''}]});
const order=ref<PurchaseOrder|null>(null),receipt=ref<Order|null>(null),duplicated=ref(false),transit=ref(new Map<number,string>());
const loading=ref(props.id>0),busy=ref(''),error=ref(''),stale=ref(false),loadError=ref(''),saved=ref('');
const rejecting=ref(false),reason=ref(''),comment=ref(''),approving=ref(false);
const me=w.session!.user.id;

const editable=computed(()=>can('purchase_orders.edit')&&(!order.value||order.value.created_by===me&&['draft','rejected'].includes(order.value.status)));
const deciding=computed(()=>order.value?.status==='pending_approval'&&can('purchase_orders.approve'));
const ownOrder=computed(()=>order.value?.created_by===me);
const locked=computed(()=>!!busy.value||offline.value);
const sum=computed(()=>editable.value?totals(form.value.lines):{subtotal:Number(order.value?.subtotal??0),tax:Number(order.value?.tax??0),total:Number(order.value?.total??0)});
const suppliers=computed(()=>w.suppliers.filter(s=>s.status!=='inactive'||s.id===form.value.supplier_id));
const rows=computed(()=>form.value.lines.map(line=>{
 const known=order.value?.lines?.find(l=>l.product_id===line.product_id),product=w.products.find(p=>p.id===line.product_id);
 return {line,name:known?.name??product?.name??'',sku:known?.sku??product?.sku??'',stock:product?.stock??known?.stock,level:product?.reorder_level??known?.reorder_level,transit:transit.value.get(line.product_id)??known?.in_transit??'0',amount:totals([line]).subtotal};
}));
const steps=computed(()=>{
 const o=order.value,submitted=!!o&&o.status!=='draft';
 return [
  {title:'建立採購單',note:o?`${o.created_by_name} · ${dateTime(o.created_at)}`:'填好供應商、數量與單價',done:submitted},
  {title:'主管核准',note:o?.status==='approved'?`${o.decided_by_name} · ${dateTime(o.decided_at!)}`:o?.status==='rejected'?`${o.decided_by_name} 已退回 · ${dateTime(o.decided_at!)}`:'不能核准自己建立的採購單',done:o?.status==='approved'},
  {title:'建立預計入庫單',note:receipt.value?receipt.value.number:'核准後，由入庫人員建立並點收',done:!!receipt.value||duplicated.value},
 ];
});
const currentStep=computed(()=>steps.value.findIndex(step=>!step.done));

function show(value:PurchaseOrder){
 order.value=value;
 form.value={supplier_id:value.supplier_id,urgent:value.urgent,expected_date:value.expected_date,note:value.note,lines:(value.lines??[]).map(l=>({product_id:l.product_id,quantity:Number(l.quantity),unit_price:l.unit_price===null?'':Number(l.unit_price)}))};
}
async function load(){
 loading.value=true;loadError.value='';error.value='';
 try{show((await api<{data:PurchaseOrder}>('/purchase-orders/'+(order.value?.id??props.id))).data);await Promise.all([findReceipt(),recognizePrices()])}catch(e){loadError.value=describePurchaseError(e)}finally{loading.value=false}
}
/** 入庫單以採購單號作為供應商單號，用同一個號碼就能查回來，避免重複建立。 */
async function findReceipt(){
 if(order.value?.status!=='approved'||!can('receipts.view'))return;
 duplicated.value=false;
 try{receipt.value=(await api<{data:Order}>('/receipt-orders/lookup?code='+encodeURIComponent(order.value.number))).data}
 catch(e){if(!(e instanceof ApiError)||![404,409].includes(e.status))throw e;receipt.value=null;duplicated.value=e.status===409}
}
const autoPrices=new Map<number,number>();
/** 換供應商時，先清掉前一家帶入的進價，避免查不到新進價時沿用舊的。 */
function changeSupplier(){applyPrices(form.value.lines,new Map(),autoPrices);void fillPrices()}
/** 帶入這家供應商的進價；使用者自己填的單價不覆蓋。 */
async function fillPrices(){
 const supplier=form.value.supplier_id;if(!supplier)return;
 try{
  const {data}=await api<{data:{products:{product_id:number;unit_price:string}[]|null}}>('/suppliers/'+supplier);
  if(supplier!==form.value.supplier_id)return;
  applyPrices(form.value.lines,new Map((data.products??[]).map(p=>[p.product_id,Number(p.unit_price)])),autoPrices);
 }catch{/* 進價只是輔助，查不到就由使用者自行填寫。 */}
}
/** 重新開啟已存的採購單時，單價和目前供應商進價相同的視為系統帶入，之後換供應商才會跟著更新。 */
async function recognizePrices(){
 autoPrices.clear();if(!editable.value||!form.value.supplier_id)return;
 try{
  const {data}=await api<{data:{products:{product_id:number;unit_price:string}[]|null}}>('/suppliers/'+form.value.supplier_id);
  const prices=new Map((data.products??[]).map(p=>[p.product_id,Number(p.unit_price)]));
  for(const line of form.value.lines)if(line.unit_price!==''&&line.unit_price===prices.get(line.product_id))autoPrices.set(line.product_id,line.unit_price);
 }catch{/* 查不到進價時，全部當成使用者自己填的。 */}
}
async function loadTransit(){
 try{const {data}=await api<InventoryOverviewResponse>('/inventory-overview?limit=100');transit.value=new Map((data??[]).map(p=>[p.id,p.in_transit]))}catch{/* 在途提醒查不到時不影響建單。 */}
}
async function run(name:string,action:()=>Promise<void>){
 if(locked.value)return;busy.value=name;error.value='';stale.value=false;saved.value='';
 try{await action()}catch(e){error.value=describePurchaseError(e);stale.value=!(e instanceof ApiError)||e.status===409||e.status>=500}finally{busy.value=''}
}
let attempt={body:'',key:''};
async function save():Promise<PurchaseOrder>{
 const body=purchaseBody(form.value);
 if(order.value)return (await api<{data:PurchaseOrder}>('/purchase-orders/'+order.value.id,'PUT',{...body,revision:order.value.revision})).data;
 // 同樣內容重試沿用同一把鍵，連線中斷時不會建立兩張。
 const text=JSON.stringify(body);if(attempt.body!==text)attempt={body:text,key:crypto.randomUUID()};
 return (await api<{data:PurchaseOrder}>('/purchase-orders','POST',body,attempt.key)).data;
}
function store(submitting:boolean){
 error.value=validatePurchase(form.value.supplier_id,form.value.lines,submitting);saved.value='';stale.value=false;if(error.value)return;
 void run(submitting?'submit':'save',async()=>{
  const created=!order.value;show(await save());
  // 新單先換成正式網址，之後即使送出失敗，重新整理也找得到草稿。
  if(created)history.replaceState(null,'','#/purchases/'+order.value!.id);
  saved.value='草稿已儲存。';
  if(submitting){show((await api<{data:PurchaseOrder}>(`/purchase-orders/${order.value!.id}/submission`,'POST',{revision:order.value!.revision})).data);saved.value='已送出，等待主管核准。'}
 });
}
function decide(kind:'approval'|'rejection'){
 approving.value=false;rejecting.value=false;
 void run(kind,async()=>{
  show((await api<{data:PurchaseOrder}>(`/purchase-orders/${order.value!.id}/${kind}`,'POST',{revision:order.value!.revision,...(kind==='rejection'?{reason:reason.value,comment:comment.value}:{})})).data);
  if(w.pendingPurchases)w.pendingPurchases--;
  saved.value=kind==='approval'?'已核准。':'已退回，建立人可以修改後重新送出。';
 });
}
function createReceipt(){
 void run('receipt',async()=>{
  await findReceipt();if(duplicated.value)return;if(receipt.value){saved.value='這張採購單已經有入庫單了。';return}
  const o=order.value!;
  receipt.value=(await api<{data:Order}>('/receipt-orders','POST',{supplier_id:o.supplier_id,supplier_reference:o.number,note:o.note,lines:o.lines!.map(l=>({product_id:l.product_id,expected_quantity:Number(l.quantity)}))},'purchase-order-'+o.id)).data;
  saved.value=`已建立預計入庫單 ${receipt.value.number}。`;
 });
}
onMounted(()=>{if(props.id)void load();else void fillPrices();if(can('inventory.view'))void loadTransit()});
</script>
<template>
 <p v-if="loading" role="status" class="card empty">正在載入採購單…</p>
 <UiNotice v-else-if="loadError" tone="bad" title="無法開啟採購單">{{loadError}}<template #action><button @click="load">重新載入</button><a href="#/purchases">返回採購單</a></template></UiNotice>
 <UiNotice v-else-if="!order&&!editable" tone="warn" title="目前職位不能建立採購單">請由採購或入庫人員建立。<template #action><a href="#/purchases">返回採購單</a></template></UiNotice>
 <section v-else class="receive-workspace purchase">
  <div class="receive-main stack">
   <header class="row between">
    <div><a class="small" href="#/purchases">採購單</a><div class="receive-heading"><h2 class="purchase-number">{{order?.number??'建立採購單'}}</h2><UiBadge :tone="statusTones[order?.status??'draft']">{{statusLabels[order?.status??'draft']}}</UiBadge><UiBadge v-for="r in order?.approval_reasons??[]" :key="r" :tone="r==='urgent'?'bad':'warn'">{{reasonLabels[r]??r}}</UiBadge></div></div>
    <UiButton v-if="editable" variant="secondary" :disabled="locked" :loading="busy==='save'" @click="store(false)">儲存草稿</UiButton>
   </header>
   <UiNotice v-if="error" tone="bad" title="還不能繼續">{{error}}<template v-if="order&&stale" #action><button @click="load">重新載入</button></template></UiNotice>
   <UiNotice v-else-if="saved" tone="ok" :title="saved"/>
   <UiNotice v-if="order?.status==='rejected'" tone="bad" :title="'退回原因：'+(rejectionReasons[order.rejection_reason??'']??'其他')">{{order.rejection_comment||'沒有補充說明。'}}</UiNotice>

   <div v-if="editable" class="purchase-fields">
    <label>供應商＊<select v-model.number="form.supplier_id" :disabled="!!busy" @change="changeSupplier"><option :value="0" disabled>請選擇供應商</option><option v-for="s in suppliers" :key="s.id" :value="s.id">{{s.name}}{{s.status==='watch'?'（觀察中）':''}}</option></select></label>
    <label>預計到貨<input v-model="form.expected_date" type="date" :disabled="!!busy"></label>
    <label class="check"><input v-model="form.urgent" type="checkbox" :disabled="!!busy">急件</label>
   </div>
   <dl v-else class="purchase-facts"><div><dt>供應商</dt><dd>{{order!.supplier_name}}</dd></div><div><dt>預計到貨</dt><dd>{{order!.expected_date||'未指定'}}</dd></div><div><dt>建立人</dt><dd>{{order!.created_by_name}}</dd></div></dl>

   <div class="purchase-lines" role="table" aria-label="採購品項">
    <div class="purchase-line purchase-line-head" role="row"><span role="columnheader">品項</span><span role="columnheader">現有 / 安全</span><span role="columnheader">數量</span><span role="columnheader">單價</span><span role="columnheader">小計</span><span v-if="editable" role="columnheader" class="sr-only">刪除</span></div>
    <div v-for="(row,i) in rows" :key="i" class="purchase-line" role="row">
     <div role="cell" class="purchase-item">
      <select v-if="editable" v-model.number="row.line.product_id" :aria-label="`第 ${i+1} 列商品`" :disabled="!!busy" @change="row.line.unit_price='';fillPrices()"><option :value="0" disabled>請選擇商品</option><option v-for="p in w.products" :key="p.id" :value="p.id" :disabled="form.lines.some((l,j)=>j!==i&&l.product_id===p.id)">{{p.name}}</option></select><strong v-else>{{row.name}}</strong>
      <small v-if="row.sku" class="mono">{{row.sku}}</small><span v-if="row.transit!=='0'" class="purchase-transit">已在途 {{fmt(row.transit)}} 件</span>
     </div>
     <div role="cell" class="mono purchase-stock"><span class="purchase-label" aria-hidden="true">現有 / 安全</span>{{row.stock===undefined?'—':`${fmt(row.stock)} / ${fmt(row.level??'0')}`}}</div>
     <div role="cell" class="mono"><span class="purchase-label" aria-hidden="true">數量</span><input v-if="editable" v-model.number="row.line.quantity" type="number" inputmode="numeric" min="1" max="1000000" :aria-label="`第 ${i+1} 列數量`" :disabled="!!busy"><template v-else>{{fmt(row.line.quantity||0)}}</template></div>
     <div role="cell" class="mono"><span class="purchase-label" aria-hidden="true">單價</span><input v-if="editable" v-model.number="row.line.unit_price" type="number" inputmode="numeric" min="1" max="10000000" placeholder="未填" :aria-label="`第 ${i+1} 列單價`" :disabled="!!busy"><template v-else>{{row.line.unit_price===''?'未填':fmt(row.line.unit_price)}}</template></div>
     <div role="cell" class="mono purchase-amount"><span class="purchase-label" aria-hidden="true">小計</span><strong>{{row.amount?fmt(row.amount):'—'}}</strong></div>
     <div v-if="editable" role="cell" class="purchase-remove"><button class="icon-button" :aria-label="`刪除第 ${i+1} 列`" :disabled="!!busy||form.lines.length===1" @click="form.lines.splice(i,1)"><Trash2 :stroke-width="1.8" aria-hidden="true"/></button></div>
    </div>
   </div>

   <div class="purchase-bottom">
    <div class="stack">
     <button v-if="editable" class="purchase-add" :disabled="!!busy||form.lines.length>=MAX_LINES" @click="form.lines.push({product_id:0,quantity:1,unit_price:''})"><Plus :stroke-width="1.8" aria-hidden="true"/> 加入品項</button>
     <UiNotice v-if="editable&&sum.total>30000" tone="warn" title="總額超過 NT$30,000">送出後會標示給主管，核准前不能建立入庫單。</UiNotice>
     <label v-if="editable">備註<textarea v-model="form.note" rows="2" maxlength="500" :disabled="!!busy" placeholder="例如包裝或交貨注意事項"></textarea></label>
     <div v-else-if="order!.note"><p class="muted small">備註</p><p class="purchase-note">{{order!.note}}</p></div>
    </div>
    <dl class="purchase-sum"><div><dt>小計</dt><dd>NT$ {{fmt(sum.subtotal)}}</dd></div><div><dt>營業稅 5%</dt><dd>NT$ {{fmt(sum.tax)}}</dd></div><div class="grand"><dt>總計</dt><dd>NT$ {{fmt(sum.total)}}</dd></div></dl>
   </div>
  </div>

  <aside class="receive-summary purchase-side">
   <div><h3>核准流程</h3><ol class="purchase-steps"><li v-for="(step,i) in steps" :key="step.title" :class="{done:step.done,current:i===currentStep}" :aria-current="i===currentStep?'step':undefined"><span class="purchase-dot"><Check v-if="step.done" :stroke-width="2.4" aria-label="已完成"/><template v-else>{{i+1}}</template></span><div><strong>{{step.title}}</strong><p class="muted">{{step.note}}</p></div></li></ol>
    <details v-if="order?.events?.length" class="purchase-events"><summary>操作紀錄（{{order.events.length}}）</summary><ul><li v-for="(event,i) in order.events" :key="i">{{dateTime(event.created_at)}} {{event.user_name}} {{eventLabels[event.action]??event.action}}<template v-if="event.reason">：{{rejectionReasons[event.reason]??event.reason}}</template></li></ul></details>
   </div>
   <div class="purchase-actions">
    <UiButton v-if="editable" size="large" :disabled="locked" :loading="busy==='submit'" @click="store(true)">{{order?.status==='rejected'?'修改完，重新送出':'送出核准'}}</UiButton>
    <template v-else-if="deciding"><p v-if="ownOrder" class="muted">這張是你建立的，要由其他主管核准。</p><template v-else><UiButton class="purchase-reject" variant="secondary" size="large" :disabled="locked" :loading="busy==='rejection'" @click="reason='';comment='';rejecting=true">退回</UiButton><UiButton size="large" :disabled="locked" :loading="busy==='approval'" @click="approving=true">核准</UiButton></template></template>
    <p v-else-if="order?.status==='pending_approval'" class="muted">等待主管核准。</p>
    <a v-else-if="receipt" class="button" :href="'#/receipts/'+receipt.id">查看入庫單 {{receipt.number}}</a>
    <p v-else-if="duplicated" class="muted">有好幾張入庫單都用了這個採購單號，請到<a href="#/receipts">入庫單</a>篩選 {{order!.supplier_name}}，核對供應商單號 {{order!.number}}。</p>
    <UiButton v-else-if="order?.status==='approved'&&can('receipts.edit')" size="large" :disabled="locked" :loading="busy==='receipt'" @click="createReceipt">建立預計入庫單</UiButton>
    <p v-else-if="order?.status==='approved'" class="muted">已核准，等入庫人員建立入庫單。</p>
   </div>
  </aside>

  <UiDialog :open="approving" small :title="`核准 ${order?.number??''}？`" @close="approving=false"><p>{{order?.supplier_name}}，{{order?.line_count}} 品項，總計 NT$ {{fmt(order?.total??'0')}}。核准後不能再修改。</p><template #actions><UiButton @click="decide('approval')">確認核准</UiButton></template></UiDialog>
  <UiDialog :open="rejecting" :title="`退回 ${order?.number??''}`" @close="rejecting=false">
   <div class="stack"><div role="group" aria-label="退回原因（必選）"><p class="muted small">退回原因（必選）</p><div class="row purchase-reasons"><UiChip v-for="(label,key) in rejectionReasons" :key="key" :selected="reason===key" @update:selected="reason=String(key)">{{label}}</UiChip></div></div>
   <label>補充說明<textarea v-model="comment" rows="3" maxlength="500" placeholder="例如：已在途 120 盒，請改成 20 盒"></textarea></label><p class="muted small">{{reason?'退回後，建立人可以修改並重新送出。':'選一個原因才能退回。'}}</p></div>
   <template #actions><UiButton :disabled="!reason" @click="decide('rejection')">確認退回</UiButton></template>
  </UiDialog>
 </section>
</template>
<style scoped>
.purchase-number{font:700 26px var(--ac-font-mono);margin:0;overflow-wrap:anywhere}.receive-heading{column-gap:var(--ac-space-3)}
.purchase-fields{display:grid;grid-template-columns:minmax(0,2fr) minmax(0,1fr) auto;gap:var(--ac-space-4);align-items:end}.purchase-fields input[type=date],.purchase-fields select{height:48px}.purchase-fields .check{min-height:48px}
.purchase-facts{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:var(--ac-space-4);margin:0;padding:var(--ac-space-4);background:var(--ac-bg);border:1px solid var(--ac-border);border-radius:var(--ac-radius-card)}.purchase-facts dt{font-size:var(--ac-fs-xs);color:var(--ac-muted)}.purchase-facts dd{margin:0;font-weight:700;overflow-wrap:anywhere}
.purchase-lines{position:relative;background:var(--ac-bg);border:1px solid var(--ac-border);border-radius:var(--ac-radius-card);overflow:hidden}
.purchase-line{display:grid;grid-template-columns:minmax(0,1fr) 110px 100px 110px 110px;gap:var(--ac-space-3);align-items:center;padding:var(--ac-space-3) var(--ac-space-4)}.purchase-line:has(.purchase-remove),.purchase-line-head:has(.sr-only){grid-template-columns:minmax(0,1fr) 110px 100px 110px 100px 44px}
.purchase-line+.purchase-line{border-top:1px solid var(--ac-border)}.purchase-line-head{background:var(--ac-table-head);font-size:var(--ac-fs-xs);font-weight:700;color:var(--ac-muted)}
.purchase-line>:nth-child(n+2):nth-child(-n+5){text-align:right}.purchase-line input{text-align:right}
.purchase-item{display:grid;gap:var(--ac-space-1);min-width:0;justify-items:start}.purchase-item strong{overflow-wrap:anywhere}.purchase-label{display:none}
.purchase-transit{padding:2px var(--ac-space-2);border-radius:var(--ac-radius-6);font-size:var(--ac-fs-xs);font-weight:700;color:var(--ac-info);background:var(--ac-info-bg)}
.purchase-bottom{display:grid;grid-template-columns:minmax(0,1fr) 300px;gap:var(--ac-space-4);align-items:start}.purchase-add{width:100%;border-style:dashed;border-color:var(--ac-border-strong)}.purchase-note{white-space:pre-wrap;overflow-wrap:anywhere}
.purchase-sum{margin:0;padding:var(--ac-space-4);background:var(--ac-bg);border:1px solid var(--ac-border);border-radius:var(--ac-radius-card);display:grid;gap:var(--ac-space-2)}.purchase-sum div{display:flex;justify-content:space-between;align-items:baseline;gap:var(--ac-space-2)}.purchase-sum dt{color:var(--ac-muted)}.purchase-sum dd{margin:0;font-family:var(--ac-font-mono)}.purchase-sum .grand{padding-top:var(--ac-space-2);border-top:1px solid var(--ac-border)}.purchase-sum .grand dt{font-weight:700;color:var(--ac-text)}.purchase-sum .grand dd{font-size:var(--ac-fs-lg);font-weight:700}
.purchase-side{align-content:space-between}.purchase-steps{list-style:none;margin:var(--ac-space-4) 0;padding:0;display:grid;gap:var(--ac-space-4)}.purchase-steps li{display:flex;gap:var(--ac-space-3)}
.purchase-dot{width:28px;height:28px;flex:none;border-radius:50%;display:grid;place-items:center;font:700 13px var(--ac-font-mono);background:var(--ac-chip);color:var(--ac-muted)}.current .purchase-dot{background:var(--ac-brand);color:var(--ac-brand-text)}.done .purchase-dot{background:var(--ac-ok-bg);color:var(--ac-success)}
.purchase-events summary{min-height:44px;display:flex;align-items:center;cursor:pointer}.purchase-events ul{margin:0;padding-left:var(--ac-space-4)}
.purchase-actions{display:flex;gap:var(--ac-space-3);align-items:center}.purchase-actions>.ac-button,.purchase-actions>.button{flex:1}.purchase-reject{color:var(--ac-danger);border-color:var(--ac-danger)}.purchase-reasons{margin-top:var(--ac-space-2)}
@media(min-width:1024px) and (max-width:1359px){.purchase-side{align-content:start}}
@media(max-width:767px){
 .purchase-fields,.purchase-bottom{grid-template-columns:minmax(0,1fr)}.purchase-line-head{position:absolute;width:1px;height:1px;padding:0;overflow:hidden;clip-path:inset(50%)}
 .purchase-line,.purchase-line:has(.purchase-remove){grid-template-columns:repeat(2,minmax(0,1fr));align-items:start}.purchase-item{grid-column:1/-1}.purchase-line:has(.purchase-remove) .purchase-item{margin-right:56px}.purchase-stock{order:1}.purchase-amount{order:2}.purchase-line>:nth-child(n+2):nth-child(-n+5){text-align:left}.purchase-line>.purchase-amount{text-align:right}.purchase-label{display:block;font:12px var(--ac-font);color:var(--ac-muted)}
 .purchase-line:not(.purchase-line-head){position:relative}.purchase-remove{position:absolute;top:var(--ac-space-3);right:var(--ac-space-4)}
 .purchase{padding-bottom:80px}
 .purchase-actions{position:fixed;inset:auto 0 0;z-index:5;padding:var(--ac-space-3) var(--ac-space-4) max(var(--ac-space-3),env(safe-area-inset-bottom));background:var(--ac-bg);border-top:1px solid var(--ac-border)}
}
</style>
