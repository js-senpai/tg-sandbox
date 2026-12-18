'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../../sdk/node/index.cjs');

test('group control responses include rights and privacy filters edited messages',async()=>{
 const s=await Sandbox.start();
 try{
  const g=await s.createGroup('Group','supergroup',100001);
  assert.deepEqual(g.members[100001].rights,{});
  assert.deepEqual(g.members[s.botId].rights,{});
  await s.setGroupPrivacy(true);
  await s.injectGroupMessage(g.chat.id,100001,'hidden');
  await s.editGroupMessage(g.chat.id,100001,1,'still hidden');
  assert.deepEqual(await s.botApi('getUpdates'),[]);
  await s.editGroupMessage(g.chat.id,100001,1,'/start');
  const updates=await s.botApi('getUpdates');
  assert.equal(updates.length,1);
  assert.equal(updates[0].edited_message.text,'/start');
 }finally{await s.stop()}
});
