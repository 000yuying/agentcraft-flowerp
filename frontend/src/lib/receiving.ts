import {formatNumber} from './inventory.ts';
export type ReceiveFilter='all'|'diff'|'ok';
export function formatDifference(value:bigint):string{return value<0n?'−'+formatNumber(-value):value>0n?'+'+formatNumber(value):'0'}
export function quantityDifference(quantity:unknown,expected:string):bigint|null{return typeof quantity==='number'&&Number.isSafeInteger(quantity)?BigInt(quantity)-BigInt(expected):null}
export function filterIndices(differences:(bigint|null)[],filter:ReceiveFilter):number[]{return differences.flatMap((d,i)=>filter==='all'||(filter==='diff'?d!==0n:d===0n)?[i]:[])}
export function filterCounts(differences:(bigint|null)[]){const ok=differences.filter(d=>d===0n).length;return {all:differences.length,diff:differences.length-ok,ok}}
export function stepQuantity(value:unknown,step:number):number{return Math.min(1000000,Math.max(0,(typeof value==='number'&&Number.isInteger(value)?value:0)+step))}
export type ReceiveReason=''|'short'|'over'|'box_damaged'|'item_damaged';
export function initialReason(condition:string):ReceiveReason{return condition==='box_damaged'||condition==='item_damaged'?condition:''}
export function applicableReason(reason:ReceiveReason,difference:bigint|null):ReceiveReason{return (reason==='short'&&difference!==null&&difference>0n)||(reason==='over'&&difference!==null&&difference<0n)?'':reason}
export function reasonCondition(reason:ReceiveReason):string{return reason==='box_damaged'||reason==='item_damaged'?reason:'good'}
export function reasonOptions(difference:bigint|null){return difference===0n?[{value:'good',label:'✓ 相符'},{value:'box_damaged',label:'外箱破損'},{value:'item_damaged',label:'品項損壞'}]:[{value:'',label:'請選擇原因'},...(difference!==null?[difference<0n?{value:'short',label:'供應商短少'}:{value:'over',label:'供應商多送'}]:[]),{value:'box_damaged',label:'外箱破損'},{value:'item_damaged',label:'品項損壞'}]}
export function missingReasonIndices(differences:(bigint|null)[],reasons:ReceiveReason[]):number[]{return differences.flatMap((d,i)=>d!==null&&d!==0n&&!reasons[i]?[i]:[])}
export function overReceipt(quantity:unknown,expected:string):{percent:bigint|null}|null{
 const difference=quantityDifference(quantity,expected),plan=BigInt(expected);
 if(difference===null||difference<=0n||plan<0n||plan>0n&&difference*10n<=plan)return null;
 return {percent:plan===0n?null:difference*100n/plan};
}
export function overReceiptLabel(over:{percent:bigint|null}):string{return over.percent===null?'超收':`超收 ${formatNumber(over.percent)}%`}
