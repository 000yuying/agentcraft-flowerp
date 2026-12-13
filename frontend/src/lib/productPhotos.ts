// 商品照片：依商品名稱的關鍵字對應到同一種類的示意照片，同類商品共用一張。
// 照片放在 public/products/<key>.webp，授權與攝影者見 docs/photo-credits.md。
// 只有列在 availablePhotos 的照片才會使用；沒有照片的商品沿用 ProductArt 插圖。
const rules:[string,string][]=[
 ['茶包','tea-bag'],['茶葉','tea-leaves'],['鐵觀音','tea-leaves'],['烏龍茶','tea-leaves'],['紅茶','tea-leaves'],
 ['掛耳','drip-bag'],['冷萃','drip-bag'],['咖啡豆','coffee-beans'],['配方豆','coffee-beans'],['咖啡因豆','coffee-beans'],
 ['紙杯套','cup-sleeve'],['杯套','cup-sleeve'],['杯蓋','cup-lid'],['紙杯','paper-cup'],['吸管','paper-straw'],['攪拌棒','stirrer'],['紙袋','paper-bag'],
 ['糖包','sugar'],['餅乾','cookie'],['米果','rice-cracker'],['堅果','nuts'],['可可','chocolate'],['蜂蜜','honey'],
 ['酒精','spray-bottle'],['洗手乳','hand-soap'],['垃圾袋','trash-bag'],['擦手紙','paper-towel'],['海綿','sponge'],['清潔','detergent'],['去油','detergent'],
 ['濾紙','coffee-filter'],['公道杯','glass-pitcher'],
];
export const availablePhotos=new Set<string>([
 'tea-bag',
 'tea-leaves',
 'coffee-beans',
 'drip-bag',
 'paper-cup',
 'cup-lid',
 'paper-straw',
 'stirrer',
 'paper-bag',
 'cup-sleeve',
 'cookie',
 'nuts',
 'chocolate',
 'honey',
 'spray-bottle',
 'hand-soap',
 'detergent',
 'trash-bag',
 'paper-towel',
 'sponge',
 'coffee-filter',
 'glass-pitcher',
]);
export function photoKey(name:string):string|null{
 for(const [word,key] of rules)if(name.includes(word))return key;
 return null;
}
export function productPhoto(name:string,available:ReadonlySet<string>=availablePhotos):string|null{
 const key=photoKey(name);
 return key&&available.has(key)?key:null;
}
