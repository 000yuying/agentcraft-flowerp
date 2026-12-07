export interface Product {id:number;sku:string;name:string;stock:string}
export interface Receipt {id:number;product_id:number;quantity:number;stock_after:string}
export interface Session {token:string;expires_at:string;user:{id:number;name:string;role:'operator'|'viewer'}}
export class ApiError extends Error {
 constructor(public status:number,message:string){super(message)}
}
export async function request<T>(path:string,token:string|null,method='GET',body?:unknown,key?:string):Promise<T>{
 const controller=new AbortController();
 const timeout=setTimeout(()=>controller.abort(),10000);
 try{
  const response=await fetch('/api'+path,{method,signal:controller.signal,headers:{Accept:'application/json',...(body?{'Content-Type':'application/json'}:{}),...(token?{Authorization:'Bearer '+token}:{}),...(key?{'Idempotency-Key':key}:{})},...(body?{body:JSON.stringify(body)}:{})});
  const result=await response.json();
  if(!response.ok)throw new ApiError(response.status,String(result.message??'request_failed'));
  return result as T;
 }finally{clearTimeout(timeout)}
}
export function describeError(error:unknown):string{
 if(error instanceof ApiError){
  if(error.status===401)return '登入資料不正確，或登入已過期，請重新登入。';
  if(error.status===403)return '你目前沒有入庫權限，請聯絡管理人員。';
  if(error.status===404)return '找不到指定商品，請重新查詢商品資料。';
  if(error.status===409)return '這筆請求與原紀錄衝突，請先確認原入庫結果。';
  if(error.status===422)return '請檢查輸入；入庫數量須為 1～1,000,000 的整數。';
  if(error.status===429)return '嘗試次數過多，請稍後再試。';
 }
 return '連線或服務異常，尚無法確認結果，請稍後再試。';
}
