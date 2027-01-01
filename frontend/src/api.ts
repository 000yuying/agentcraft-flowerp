export interface Product {id:number;sku:string;name:string;stock:string;reorder_level:string;category:string;supplier:{id:number;name:string}|null}
export interface Session {token:string;expires_at:string;user:{id:number;name:string;role:string;role_name:string};permissions:string[]}
export interface Supplier {id:number;code:string;name:string;status?:'active'|'watch'|'inactive'}
export interface Location {id:number;code:string;zone:string}
export interface OrderLine {id:number;product_id:number;sku:string;name:string;stock:string;expected_quantity:string;received_quantity:string|null;location_id:number|null;location_code:string;condition:string|null;stock_after:string|null}
export interface Order {id:number;number:string;supplier_id:number;supplier_name:string;supplier_reference:string;note:string;status:'pending'|'received';created_at:string;received_at:string|null;line_count:number;expected_quantity:string;received_quantity:string;lines:OrderLine[]}
export interface Counts {all:number;pending:number;received:number}
export interface Dashboard {summary:{product_count:number;low_stock_count:number;today_orders:number;today_quantity:string;pending_orders:number};daily:{date:string;quantity:string}[];average:string;categories:{category:string;quantity:string;percentage:number}[];low_stock:Pick<Product,'id'|'name'|'sku'|'stock'|'reorder_level'>[];recent_orders:Order[];activities:{number:string;actor:string;event:'created'|'received';quantity:string;at:string}[];counts:Counts}
export class ApiError extends Error {status:number;retryAfter:number|null;code:string;constructor(status:number,message:string,retryAfter:number|null=null,code=''){super(message);this.status=status;this.retryAfter=retryAfter;this.code=code}}
// 後端以 message 回傳穩定代碼；代理或維護頁可能不是 JSON，讀不到就留空。
async function errorCode(response:Response):Promise<string>{try{const body=await response.json() as {message?:unknown};return typeof body?.message==='string'?body.message:''}catch{return ''}}
export async function request<T>(path:string,token:string|null,method='GET',body?:unknown,key?:string):Promise<T>{
 const controller=new AbortController();const timeout=setTimeout(()=>controller.abort(),10000);
 try{const response=await fetch('/api'+path,{method,signal:controller.signal,headers:{Accept:'application/json',...(body?{'Content-Type':'application/json'}:{}),...(token?{Authorization:'Bearer '+token}:{}),...(key?{'Idempotency-Key':key}:{})},...(body?{body:JSON.stringify(body)}:{})});if(response.status===401)throw new ApiError(401,'unauthenticated');if(!response.ok){const raw=response.headers.get('Retry-After');const seconds=raw===null?null:/^\d+$/.test(raw)?Number(raw):Math.max(0,Math.ceil((Date.parse(raw)-Date.now())/1000));throw new ApiError(response.status,'request_failed',seconds!==null&&Number.isFinite(seconds)?seconds:null,await errorCode(response))}const result=await response.json();return result as T}finally{clearTimeout(timeout)}
}
export function describeError(error:unknown):string{
 if(error instanceof ApiError){if(error.status===401)return '登入資料不正確，或登入已過期，請重新登入。';if(error.status===403)return '目前職位沒有這項權限，請向管理人員確認。';if(error.status===404)return '找不到這筆資料，請確認單號或重新查詢。';if(error.status===409)return '資料與原紀錄衝突；若供應商單號重複，請改用入庫單號查詢。請先確認原單據結果。';if(error.status===422)return '請檢查必填欄位、數量範圍與是否有重複商品。';if(error.status===429)return '嘗試次數過多，請稍後再試。'}
 return error instanceof Error&&!(error instanceof TypeError)&&error.message.startsWith('實收')?error.message:'連線或服務異常，尚無法確認結果。請保留內容並使用原請求重試。';
}

export function describeLoginError(error:unknown):string {
 if(error instanceof ApiError){
  if(error.status===401||error.status===422)return '電子郵件或密碼不正確，請確認輸入內容後再試。';
  if(error.status===429)return error.retryAfter!==null?`登入嘗試次數過多，請等待 ${error.retryAfter} 秒後再試。`:'登入嘗試次數過多，請稍候再試。';
 }
 return '無法連線至登入服務，請檢查網路，或稍後重新登入。';
}

export interface InventoryOverviewProduct {
 id:number;sku:string;name:string;stock:string;reorder_level:string;in_transit:string;
 suggested_quantity:string;low_stock:boolean;supplier_id:number|null;supplier_name:string|null;
}
export interface InventoryOverviewResponse {
 data:InventoryOverviewProduct[];pagination:{page:number;per_page:number;total:number};
}
