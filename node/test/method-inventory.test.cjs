'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../../sdk/node/index.cjs');

test('deleteMessages rejects invalid parameters as a supported method',async()=>{
 const sandbox=await Sandbox.start();
 try{
  const response=await fetch(sandbox.apiRoot+'/bot'+sandbox.token+'/deleteMessages',{
   method:'POST',headers:{'content-type':'application/json'},body:'{}'
  });
  assert.equal(response.status,400);
  assert.equal((await response.json()).description,'Bad Request: invalid deletion parameters');
 }finally{await sandbox.stop()}
});
