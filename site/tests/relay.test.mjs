import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {pages} from '../content.mjs';
test('Relay brand and continuous visual narrative are server rendered',async()=>{
 const html=pages[0].body;
 assert.match(html,/data-particle-stage/);
 assert.match(html,/data-particle-canvas/);
 assert.match(html,/data-particle-fallback/);
 assert.match(html,/No real bot or API connection/);
 const logo=await readFile(new URL('../assets/logo.svg',import.meta.url),'utf8');
 assert.match(logo,/Relay Gate/);
 assert.doesNotMatch(logo,/<script|<image|href=/i);
});
test('four deterministic 3D particle targets share point count and finite coordinates',async()=>{
 const {createTargets,morphAt}=await import('../assets/particle-model.mjs');
 const a=createTargets(512),b=createTargets(512);
 assert.equal(a.length,4);
 for(let i=0;i<4;i++){assert.equal(a[i].length,1536);assert.ok(a[i].every(Number.isFinite));assert.deepEqual(a[i],b[i]);}
 assert.notDeepEqual(a[0],a[1]);assert.notDeepEqual(a[1],a[2]);assert.notDeepEqual(a[2],a[3]);
 assert.deepEqual(morphAt(0),{from:0,to:1,mix:0});
 assert.deepEqual(morphAt(1),{from:2,to:3,mix:1});
 assert.ok(morphAt(.5).mix>0&&morphAt(.5).mix<1);
});
