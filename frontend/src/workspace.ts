import {reactive} from 'vue';
import {request,ApiError,describeError,type Session,type Product,type Supplier,type Location,type Order,type Dashboard,type Counts} from './api';
export const workspace=reactive({session:null as Session|null,products:[] as Product[],suppliers:[] as Supplier[],locations:[] as Location[],orders:[] as Order[],counts:{all:0,pending:0,received:0} as Counts,dashboard:null as Dashboard|null,error:'',busy:false,loading:false});
export const operator=()=>workspace.session?.user.role==='operator';
export async function api<T>(path:string,method='GET',body?:unknown,key?:string):Promise<T>{try{return await request<T>(path,workspace.session?.token??null,method,body,key)}catch(e){if(e instanceof ApiError&&e.status===401)workspace.session=null;throw e}}
export function fail(e:unknown){workspace.error=describeError(e)}
export async function refresh(){
 workspace.busy=true;const delay=setTimeout(()=>workspace.loading=true,300);
 try{const [p,s,l,o,d]=await Promise.all([api<{data:Product[]}>('/products'),api<{data:Supplier[]}>('/suppliers'),api<{data:Location[]}>('/storage-locations'),api<{data:Order[];counts:Counts}>('/receipt-orders?limit=100'),api<{data:Dashboard}>('/dashboard')]);workspace.products=p.data??[];workspace.suppliers=s.data??[];workspace.locations=l.data??[];workspace.orders=o.data??[];workspace.counts=o.counts;workspace.dashboard=d.data}catch(e){fail(e)}finally{clearTimeout(delay);workspace.busy=false;workspace.loading=false}
}
export interface Pending<T> {key:string;body:T}
export function pendingKey(kind:string){return `flowerp.pending.${kind}.${workspace.session!.user.id}`}
export function readPending<T>(kind:string):Pending<T>|null {const raw=sessionStorage.getItem(pendingKey(kind));return raw?JSON.parse(raw):null}
export function savePending<T>(kind:string,pending:Pending<T>|null){if(pending)sessionStorage.setItem(pendingKey(kind),JSON.stringify(pending));else sessionStorage.removeItem(pendingKey(kind))}
