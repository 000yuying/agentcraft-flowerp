import {ApiError} from '../api.ts';

export type PurchaseStatus='draft'|'pending_approval'|'approved'|'rejected';
export interface PurchaseLine {product_id:number;sku:string;name:string;quantity:string;unit_price:string|null;amount:string|null;stock:string;reorder_level:string;in_transit:string}
export interface PurchaseEvent {action:'created'|'updated'|'submitted'|'approved'|'rejected';user_id:number;user_name:string;reason:string|null;comment:string;created_at:string}
export interface PurchaseOrder {
 id:number;number:string;supplier_id:number;supplier_name:string;status:PurchaseStatus;urgent:boolean;expected_date:string;note:string;revision:number;
 created_by:number;created_by_name:string;created_at:string;submitted_at:string|null;decided_by_name:string|null;decided_at:string|null;
 rejection_reason:string|null;rejection_comment:string;line_count:number;subtotal:string;tax:string;total:string;approval_reasons:string[];
 lines?:PurchaseLine[];events?:PurchaseEvent[];
}
export type PurchaseCounts=Record<'all'|PurchaseStatus,number>;
/** 編輯中的品項；清空的數字欄位由 v-model.number 給空字串。 */
export interface DraftLine {product_id:number;quantity:number|'';unit_price:number|''}

export const MAX_LINES=50;
export const statusLabels:Record<PurchaseStatus,string>={draft:'草稿',pending_approval:'待核准',approved:'已核准',rejected:'已退回'};
export const statusTones:Record<PurchaseStatus,'mute'|'warn'|'ok'|'bad'>={draft:'mute',pending_approval:'warn',approved:'ok',rejected:'bad'};
export const rejectionReasons:Record<string,string>={quantity_too_high:'數量太多',price_abnormal:'單價異常',change_supplier:'改其他供應商',delivery_too_late:'交期太晚',other:'其他'};
export const reasonLabels:Record<string,string>={over_30000:'超過 3 萬',urgent:'急件'};
export const eventLabels:Record<PurchaseEvent['action'],string>={created:'建立草稿',updated:'修改內容',submitted:'送出核准',approved:'核准',rejected:'退回'};

const whole=(value:unknown,max:number):value is number=>typeof value==='number'&&Number.isInteger(value)&&value>=1&&value<=max;

/** 與後端相同：營業稅 5%，四捨五入到元。欄位未填完的品項先不計入。 */
export function totals(lines:DraftLine[]){
 const subtotal=lines.reduce((sum,line)=>sum+(whole(line.quantity,1000000)&&whole(line.unit_price,10000000)?line.quantity*line.unit_price:0),0);
 const tax=Math.round(subtotal*5/100);
 return {subtotal,tax,total:subtotal+tax};
}

/** 草稿可以先不填單價，送出核准時才必填。 */
export function validatePurchase(supplier:number,lines:DraftLine[],submitting:boolean):string{
 if(!supplier)return '請選擇供應商。';
 if(!lines.length)return '請至少加入一個品項。';
 for(const [i,line] of lines.entries()){
  if(!line.product_id)return `第 ${i+1} 列：請選擇商品。`;
  if(!whole(line.quantity,1000000))return `第 ${i+1} 列：數量須為 1～1,000,000 的整數。`;
  if(line.unit_price===''?submitting:!whole(line.unit_price,10000000))return `第 ${i+1} 列：${line.unit_price===''?'送出核准前要填單價。':'單價須為 1～10,000,000 的整數。'}`;
 }
 if(new Set(lines.map(line=>line.product_id)).size!==lines.length)return '商品不可重複，請合併相同商品的數量。';
 return '';
}

export function purchaseBody(form:{supplier_id:number;urgent:boolean;expected_date:string;note:string;lines:DraftLine[]}){
 return {...form,lines:form.lines.map(line=>({product_id:line.product_id,quantity:Number(line.quantity),unit_price:line.unit_price===''?null:line.unit_price}))};
}

/** 一張採購單只能有一個供應商，所以依供應商分開；未指定供應商的商品自成一組。 */
export function groupBySupplier(products:{id:number;suggested_quantity:string;supplier_id:number|null;supplier_name:string|null}[]){
 const groups=new Map<number,{name:string;count:number;href:string}>();
 for(const product of products){
  const id=product.supplier_id??0,item=`${product.id}:${Math.max(1,Number(product.suggested_quantity))}`,group=groups.get(id);
  if(group){group.count++;group.href+=','+item}
  else groups.set(id,{name:product.supplier_name??'未指定供應商',count:1,href:`#/purchases/new?supplier=${id}&items=${item}`});
 }
 return [...groups.values()];
}

export function parseItems(query:string):{supplier:number;lines:DraftLine[]}{
 const params=new URLSearchParams(query),seen=new Set<number>(),lines:DraftLine[]=[];
 for(const item of (params.get('items')??'').split(',')){
  const match=/^([1-9]\d{0,14}):([1-9]\d{0,6})$/.exec(item);
  if(!match||seen.has(Number(match[1]))||lines.length>=MAX_LINES)continue;
  seen.add(Number(match[1]));lines.push({product_id:Number(match[1]),quantity:Math.min(1000000,Number(match[2])),unit_price:''});
 }
 const supplier=Number(params.get('supplier'));
 return {supplier:Number.isSafeInteger(supplier)&&supplier>0?supplier:0,lines};
}

/** 帶入供應商進價；auto 記住哪些單價是系統帶入的，換供應商時只更新這些，不動使用者自己填的。 */
export function applyPrices(lines:DraftLine[],prices:Map<number,number>,auto:Map<number,number>){
 for(const line of lines){
  if(line.unit_price!==''&&line.unit_price!==auto.get(line.product_id))continue;
  const price=prices.get(line.product_id);line.unit_price=price??'';
  if(price===undefined)auto.delete(line.product_id);else auto.set(line.product_id,price);
 }
}

const messages:Record<string,string>={
 purchase_forbidden:'目前職位不能建立或修改採購單。',not_creator:'只有建立人可以修改或送出這張採購單。',approval_forbidden:'目前職位不能核准或退回採購單。',
 self_approval:'不能核准或退回自己建立的採購單，請由其他主管處理。',approval_limit_exceeded:'總額超過你的核准上限，這張單需要更高權限的主管核准。',
 purchase_order_not_found:'找不到採購單、供應商或商品，請重新載入。',state_conflict:'這張採購單已被更新，請重新載入後再處理。',
 idempotency_conflict:'先前送出的內容可能已建立，請先到採購單列表確認。',unit_price_required:'送出核准前，每個品項都要填單價。',
 invalid_purchase_order:'內容不完整或超出範圍，請檢查後再試。',receipt_forbidden:'目前職位不能建立入庫單。',permission_denied:'目前職位沒有查看採購單的權限。',
};
export function describePurchaseError(error:unknown):string{
 if(error instanceof ApiError){
  if(messages[error.code])return messages[error.code]!;
  if(error.status===401)return '登入已過期，請重新登入。';
  if(error.status===429)return '操作次數過多，請稍後再試。';
  if(error.status===404)return '找不到這張採購單。';
 }
 return '連線或服務異常，尚無法確認結果。請先重新載入確認，再決定是否重試。';
}
