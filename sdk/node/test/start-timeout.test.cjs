'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../index.cjs');
const runtime=require('../runtime.cjs');

test('startup deadline closes an engine whose listen never completes', async()=>{
 const original=runtime.createEngine;
 let closed=false;
 runtime.createEngine=()=>({start:()=>new Promise(()=>{}),close:async()=>{closed=true}});
 try {
  await assert.rejects(Sandbox.start({timeout:30}),/timed out/i);
  assert.equal(closed,true);
 } finally {runtime.createEngine=original}
});
