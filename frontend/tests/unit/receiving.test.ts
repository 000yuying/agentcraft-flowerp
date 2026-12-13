import {test} from 'node:test';
import assert from 'node:assert/strict';
import {formatDifference,quantityDifference,filterCounts,filterIndices,stepQuantity,overReceipt,overReceiptLabel,initialReason,applicableReason,reasonCondition,reasonOptions,missingReasonIndices} from '../../src/lib/receiving.ts';
test('差異使用正負號、千分位與 BigInt，不遺失大數精度',()=>{
 assert.equal(formatDifference(0n),'0');assert.equal(formatDifference(-1234n),'−1,234');assert.equal(formatDifference(9007199254740993n),'+9,007,199,254,740,993');
 assert.equal(quantityDifference(5,'8'),-3n);assert.equal(quantityDifference('','8'),null);assert.equal(quantityDifference(1.5,'8'),null);
});
test('篩選計數即時更新，但已取出的索引快照不因編輯改變',()=>{
 const values=[0n,-2n,3n,0n,null];const snapshot=filterIndices(values,'ok');assert.deepEqual(snapshot,[0,3]);assert.deepEqual(filterCounts(values),{all:5,diff:3,ok:2});
 values[0]=-1n;assert.deepEqual(snapshot,[0,3]);assert.deepEqual(filterIndices(values,'ok'),[3]);assert.deepEqual(filterIndices(values,'diff'),[0,1,2,4]);assert.deepEqual(filterIndices(values,'all'),[0,1,2,3,4]);assert.deepEqual(filterCounts([]),{all:0,diff:0,ok:0});
});
test('步進器限制數量邊界，清空與小數以零為基準',()=>{
 assert.equal(stepQuantity(0,-1),0);assert.equal(stepQuantity(1000000,1),1000000);assert.equal(stepQuantity('',1),1);assert.equal(stepQuantity(2.5,-1),0);assert.equal(stepQuantity(5,-1),4);
});

test('超收嚴格大於百分之十、零預計及整數百分比使用 BigInt',()=>{
 assert.equal(overReceipt(110,'100'),null);assert.deepEqual(overReceipt(111,'100'),{percent:11n});assert.deepEqual(overReceipt(4,'3'),{percent:33n});
 assert.deepEqual(overReceipt(1,'0'),{percent:null});assert.equal(overReceipt(0,'0'),null);assert.equal(overReceipt(1,'9007199254740993'),null);assert.equal(overReceipt('','5'),null);
 assert.equal(overReceiptLabel({percent:null}),'超收');assert.equal(overReceiptLabel({percent:33n}),'超收 33%');
});
test('原因初始化、方向變更與品況映射',()=>{
 assert.equal(initialReason('good'),'');assert.equal(initialReason('box_damaged'),'box_damaged');assert.equal(initialReason('item_damaged'),'item_damaged');
 assert.equal(applicableReason('short',1n),'');assert.equal(applicableReason('over',-1n),'');assert.equal(applicableReason('short',0n),'short');assert.equal(applicableReason('short',-1n),'short');assert.equal(applicableReason('box_damaged',1n),'box_damaged');assert.equal(applicableReason('item_damaged',-1n),'item_damaged');
 assert.equal(reasonCondition('short'),'good');assert.equal(reasonCondition('over'),'good');assert.equal(reasonCondition(''),'good');assert.equal(reasonCondition('item_damaged'),'item_damaged');
});
test('原因選項依方向與相符狀態變更，僅有效差異必填',()=>{
 assert.deepEqual(reasonOptions(-1n).map(o=>o.value),['','short','box_damaged','item_damaged']);assert.deepEqual(reasonOptions(1n).map(o=>o.value),['','over','box_damaged','item_damaged']);assert.deepEqual(reasonOptions(0n).map(o=>o.value),['good','box_damaged','item_damaged']);
 assert.deepEqual(missingReasonIndices([-1n,1n,0n,null,2n],['','over','','','']),[0,4]);
});
