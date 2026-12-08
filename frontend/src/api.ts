export interface Product {id:number;sku:string;name:string;stock:string;reorder_level:string;category:string;supplier:{id:number;name:string}|null}
export interface Session {token:string;expires_at:string;user:{id:number;name:string;role:'operator'|'viewer'}}
export interface Supplier {id:number;code:string;name:string}
export interface Location {id:number;code:string;zone:string}
export interface OrderLine {id:number;product_id:number;sku:string;name:string;stock:string;expected_quantity:string;received_quantity:string|null;location_id:number|null;location_code:string;condition:string|null;stock_after:string|null}
export interface Order {id:number;number:string;supplier_id:number;supplier_name:string;supplier_reference:string;note:string;status:'pending'|'received';created_at:string;received_at:string|null;line_count:number;expected_quantity:string;received_quantity:string;lines:OrderLine[]}
export interface Counts {all:number;pending:number;received:number}
export interface Dashboard {summary:{product_count:number;low_stock_count:number;today_orders:number;today_quantity:string;pending_orders:number};daily:{date:string;quantity:string}[];average:string;categories:{category:string;quantity:string;percentage:number}[];low_stock:Pick<Product,'id'|'name'|'sku'|'stock'|'reorder_level'>[];recent_orders:Order[];activities:{number:string;actor:string;event:'created'|'received';quantity:string;at:string}[];counts:Counts}
export class ApiError extends Error {status:number;constructor(status:number,message:string){super(message);this.status=status}}
export async function request<T>(path:string,token:string|null,method='GET',body?:unknown,key?:string):Promise<T>{
 const controller=new AbortController();const timeout=setTimeout(()=>controller.abort(),10000);
 try{const response=await fetch('/api'+path,{method,signal:controller.signal,headers:{Accept:'application/json',...(body?{'Content-Type':'application/json'}:{}),...(token?{Authorization:'Bearer '+token}:{}),...(key?{'Idempotency-Key':key}:{})},...(body?{body:JSON.stringify(body)}:{})});if(response.status===401)throw new ApiError(401,'unauthenticated');const result=await response.json();if(!response.ok)throw new ApiError(response.status,String(result.message??'request_failed'));return result as T}finally{clearTimeout(timeout)}
}
export function describeError(error:unknown):string{
 if(error instanceof ApiError){if(error.status===401)return '登入資料不正確，或登入已過期，請重新登入。';if(error.status===403)return '此帳號只能檢視，無法建立或確認入庫。';if(error.status===404)return '找不到這筆資料，請確認單號或重新查詢。';if(error.status===409)return '資料與原紀錄衝突；若供應商單號重複，請改用入庫單號查詢。請先確認原單據結果。';if(error.status===422)return '請檢查必填欄位、數量範圍與是否有重複商品。';if(error.status===429)return '嘗試次數過多，請稍後再試。'}
 return error instanceof Error&&!(error instanceof TypeError)&&error.message.startsWith('實收')?error.message:'連線或服務異常，尚無法確認結果。請保留內容並使用原請求重試。';
}
