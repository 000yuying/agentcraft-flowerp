import {offline} from './lib/network.ts';
import {reactive,watch} from 'vue';
import {request,ApiError,describeError,type Session,type Product,type Supplier,type Location,type Order,type Dashboard,type Counts} from './api.ts';
const sessionKey='flowerp.session';
function restoreSession():Session|null {
 try {const raw=sessionStorage.getItem(sessionKey);if(!raw)return null;const value=JSON.parse(raw) as Session;
 if(typeof value.token==='string'&&typeof value.expires_at==='string'&&typeof value.user?.id==='number'&&typeof value.user.name==='string'&&['operator','viewer'].includes(value.user.role))return value;
 }catch{} sessionStorage.removeItem(sessionKey);return null;
}
export const workspace=reactive({session:restoreSession(),products:[] as Product[],suppliers:[] as Supplier[],locations:[] as Location[],orders:[] as Order[],counts:{all:0,pending:0,received:0} as Counts,dashboard:null as Dashboard|null,refreshFailure:null as '403'|'500'|null,error:'',busy:false,loading:false});
watch(()=>workspace.session,session=>{if(session)sessionStorage.setItem(sessionKey,JSON.stringify(session));else sessionStorage.removeItem(sessionKey)},{flush:'sync'});
export const operator=()=>workspace.session?.user.role==='operator';
export async function api<T>(path:string,method='GET',body?:unknown,key?:string):Promise<T>{if(offline.value&&method!=='GET')throw new Error('目前離線');try{return await request<T>(path,workspace.session?.token??null,method,body,key)}catch(e){if(e instanceof ApiError&&e.status===401){workspace.session=null;workspace.error='登入已過期，請重新登入';}throw e}}
export function fail(e:unknown){workspace.error=e instanceof ApiError&&e.status===401&&!workspace.session?'登入已過期，請重新登入':describeError(e)}
export async function refresh(){
 workspace.error='';workspace.busy=true;const delay=setTimeout(()=>workspace.loading=true,300);
 try{const [p,s,l,o,d]=await Promise.all([api<{data:Product[]}>('/products'),api<{data:Supplier[]}>('/suppliers'),api<{data:Location[]}>('/storage-locations'),api<{data:Order[];counts:Counts}>('/receipt-orders?limit=100'),api<{data:Dashboard}>('/dashboard')]);workspace.products=p.data??[];workspace.suppliers=s.data??[];workspace.locations=l.data??[];workspace.orders=o.data??[];workspace.counts=o.counts;workspace.dashboard=d.data;workspace.refreshFailure=null}catch(e){workspace.refreshFailure=e instanceof ApiError&&e.status===403?'403':e instanceof ApiError&&e.status>=500?'500':null;fail(e);if(workspace.refreshFailure==='403')workspace.error='目前帳號沒有查看這些資料的權限，請向管理人員確認。'}finally{clearTimeout(delay);workspace.busy=false;workspace.loading=false}
}
export interface Pending<T> {key:string;body:T}
export function pendingKey(kind:string){return `flowerp.pending.${kind}.${workspace.session!.user.id}`}
export function readPending<T>(kind:string):Pending<T>|null {const raw=sessionStorage.getItem(pendingKey(kind));return raw?JSON.parse(raw):null}
export function savePending<T>(kind:string,pending:Pending<T>|null){if(pending)sessionStorage.setItem(pendingKey(kind),JSON.stringify(pending));else sessionStorage.removeItem(pendingKey(kind))}
