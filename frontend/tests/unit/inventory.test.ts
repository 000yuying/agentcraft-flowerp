import {test} from 'node:test';import assert from 'node:assert/strict';
import {stockStatus,stockAfter,formatNumber,validateLines,chartGeometry} from '../../src/lib/inventory.ts';
test('庫存界線與零安全庫存',()=>{assert.equal(stockStatus('0','0'),'danger');assert.equal(stockStatus('20','20'),'warning');assert.equal(stockStatus('21','20'),'success');assert.equal(stockStatus('9007199254740993','9007199254740992'),'success')});
test('數字格式保留大整數',()=>assert.equal(formatNumber('9007199254740993'),'9,007,199,254,740,993'));
test('點收損壞、零件數與庫存溢位',()=>{assert.equal(stockAfter('9007199254740993',5,'good'),'9007199254740998');assert.equal(stockAfter('10',5,'item_damaged'),'10');assert.equal(stockAfter('10',0,'good'),'10');assert.throws(()=>stockAfter('9223372036854775807',1,'good'));assert.throws(()=>stockAfter('10',1.5,'good'))});
test('表單拒絕重複、空白與越界',()=>{assert.ok(validateLines([]));assert.ok(validateLines([{product_id:1,expected_quantity:1},{product_id:1,expected_quantity:2}]));assert.ok(validateLines([{product_id:1,expected_quantity:0}]));assert.ok(validateLines(Array.from({length:51},(_,i)=>({product_id:i+1,expected_quantity:1}))));assert.equal(validateLines([{product_id:1,expected_quantity:1000000}]),'')});
test('圖表空資料、全零與最高值座標',()=>{assert.equal(chartGeometry([]).bars.length,0);const zero=chartGeometry(['0','0']);assert.equal(zero.bars[0]?.height,0);assert.ok(zero.top>0);const data=chartGeometry(['5','10'],100,100);assert.equal(data.bars[1]?.y,0);assert.equal(data.bars[0]?.height,50)});

test('建立單據接受數量 5，拒絕未選商品及無效數量',()=>{
 assert.equal(validateLines([{product_id:1,expected_quantity:5}]),'');
 assert.ok(validateLines([{product_id:0,expected_quantity:5}]));
 for(const quantity of [NaN,1.5,-1,1000001])assert.ok(validateLines([{product_id:1,expected_quantity:quantity}]));
});
