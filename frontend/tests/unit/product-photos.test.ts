import {test} from 'node:test';import assert from 'node:assert/strict';
import {photoKey,productPhoto} from '../../src/lib/productPhotos.ts';
test('示範商品依名稱對應照片種類',()=>{
 const cases:[string,string][]=[['阿里山烏龍茶包','tea-bag'],['焙香鐵觀音','tea-leaves'],['掛耳咖啡深焙','drip-bag'],['低咖啡因豆','coffee-beans'],['紙杯 16 盎司','paper-cup'],['牛皮紙杯套','cup-sleeve'],['熱飲杯蓋','cup-lid'],['海鹽米果','rice-cracker'],['食品級酒精','spray-bottle'],['洗手乳補充包','hand-soap'],['桌面清潔液','detergent'],['手沖濾紙 100 入','coffee-filter'],['玻璃公道杯','glass-pitcher']];
 for(const [name,key] of cases)assert.equal(photoKey(name),key,name);
});
test('沒有照片或無法對應時沿用插圖',()=>{
 assert.equal(photoKey('未知商品'),null);
 assert.equal(productPhoto('阿里山烏龍茶包',new Set()),null);
 assert.equal(productPhoto('阿里山烏龍茶包',new Set(['tea-bag'])),'tea-bag');
});
