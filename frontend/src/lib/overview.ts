import type {InventoryOverviewProduct} from '../api.ts';
export type StockFilter = 'all'|'low'|'enough';
export function overviewPath(filter:StockFilter,page:number):string {
 const params=new URLSearchParams({page:String(page),limit:'50'});
 if(filter!=='all')params.set('low_stock',String(filter==='low'));
 return '/inventory-overview?'+params;
}
export function searchOverview(rows:InventoryOverviewProduct[],query:string):InventoryOverviewProduct[] {
 const term=query.trim().toLocaleLowerCase();
 return rows.filter(p=>`${p.name} ${p.sku}`.toLocaleLowerCase().includes(term));
}
export function selectedQuantity(rows:InventoryOverviewProduct[],ids:number[]):string {
 return rows.filter(p=>ids.includes(p.id)).reduce((sum,p)=>sum+BigInt(p.suggested_quantity),0n).toString();
}
// 每次查詢即清除舊畫面，失敗不保留過時庫存；較早的回應不得覆蓋新篩選。
export function createOverviewLoader(fetcher:(path:string)=>Promise<import('../api.ts').InventoryOverviewResponse>) {
 let version=0;
 return async(filter:StockFilter,page:number,apply:(result:import('../api.ts').InventoryOverviewResponse|null,error:unknown)=>void)=>{
  const current=++version;
  apply(null,null);
  try {const result=await fetcher(overviewPath(filter,page));if(current===version)apply(result,null)}
  catch(error){if(current===version)apply(null,error)}
 };
}
