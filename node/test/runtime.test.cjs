'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../../sdk/node/index.cjs');

test('standalone SDK starts a local runtime and handles a conversation',async()=>{
 const sandbox=await Sandbox.start();
 try {
  assert.equal((await sandbox.botApi('getMe')).is_bot,true);
  await sandbox.sendMessage('/start');
  const updates=await sandbox.botApi('getUpdates');
  assert.equal(updates[0].message.text,'/start');
  await sandbox.botApi('sendMessage',{chat_id:100001,text:'Hello'});
  assert.deepEqual((await sandbox.messages()).map(m=>m.text),['/start','Hello']);
 } finally {await sandbox.stop()}
});

test('getMe reports capabilities for the selected bot without changing User projections',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Child',username:'child_fixture_bot'});
  try{
   const check=async(s,privacy,eligible)=>{
    const me=await s.botApi('getMe');
    assert.equal(me.can_join_groups,true);
    assert.equal(me.can_read_all_group_messages,!privacy);
    assert.equal(me.can_connect_to_business,eligible);
    for(const flag of ['supports_guest_queries','supports_inline_queries','needs_inline_query_location','has_main_web_app','has_topics_enabled','allows_users_to_create_topics','has_topic_sidebar','can_manage_bots','supports_join_request_queries'])assert.equal(me[flag],false,flag);
   };
   await check(root,false,false);await check(child,false,false);
   await root.setBusinessEligibility(true);
   await fetch(root.apiRoot+'/sandbox/v1/groups/privacy',{method:'POST',headers:{authorization:'Bearer '+root.config.control_key,'content-type':'application/json'},body:'{"enabled":true}'}).then(r=>assert.equal(r.status,200));
   await check(root,true,true);await check(child,false,false);
   assert.equal((await root.listBots()).some(b=>Object.hasOwn(b,'can_join_groups')),false);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('created users have shared identities and missing chats report chat not found',async()=>{
 const s=await Sandbox.start();
 try{
  const user=await s.createUser({first_name:'Alice'});
  assert.equal(user.shared_identity,true);
  const r=await fetch(s.apiRoot+'/bot'+s.token+'/sendMessage',{method:'POST',headers:{'content-type':'application/json'},body:'{"chat_id":999999,"text":"hello"}'});
  assert.equal(r.status,400);assert.equal((await r.json()).description,'Bad Request: chat not found');
 }finally{await s.stop()}
});
