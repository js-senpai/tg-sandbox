import {test} from 'node:test';
import assert from 'node:assert/strict';
import {pages} from '../content.mjs';
test('product walkthrough tells a complete scroll-led story without requiring controls',()=>{
 const html=pages[0].body;
 assert.doesNotMatch(html,/A sandbox you can/);
 assert.match(html,/id="product-walkthrough"/);
 assert.match(html,/data-tour-scene/);
 for(const stage of ['connect','event','reply','verify']) assert.ok(html.includes('data-tour-step="'+stage+'"'),stage);
 assert.match(html,/127\.0\.0\.1/);
 assert.match(html,/getUpdates/);
 assert.match(html,/sendMessage/);
 assert.match(html,/Illustrative sequence/);
 assert.doesNotMatch(html,/id="exp-run"/);
});
test('walkthrough stage mapping is reversible and clamps at both ends',async()=>{
 const {tourStageAt}=await import('../assets/walkthrough-model.mjs');
 for(const [p,stage] of [[-1,'connect'],[0,'connect'],[.25,'event'],[.5,'reply'],[.75,'verify'],[1,'verify'],[2,'verify'],[.3,'event'],[0,'connect']]) assert.equal(tourStageAt(p),stage);
});
test('one product narrative without a second manual lab',()=>{
 const html=pages[0].body;
 assert.doesNotMatch(html,/What if the reply is blocked\?|OPTIONAL \/ TRY IT YOURSELF|id="exp-lab"/);
 assert.match(html,/class="tour-next-case"/);
 assert.match(html,/restricted business reply/i);
 assert.match(html,/transient delivery failure/i);
});
