import {request} from '../api.ts';
export interface DemoInfo {demo:true;reset_minutes:number;accounts:{email:string;role:'operator'|'viewer';label:string}[];password:string|null}
// 示範模式關閉時 API 回 404；任何錯誤都視為非示範站，不影響正常登入。
export async function loadDemo():Promise<DemoInfo|null>{try{const info=await request<DemoInfo>('/demo',null);return info?.demo===true&&Array.isArray(info.accounts)?info:null}catch{return null}}
export function demoNotice(minutes:number):string{return `這是示範環境，資料每 ${minutes} 分鐘重置；請勿輸入真實資料。`}
