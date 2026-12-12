const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../index.cjs');
const binary=process.env.TG_SANDBOX_BINARY;
test('owned process, attached client, actual bot reply and isolation',async()=>{
 const a=await Sandbox.start({binary});
 try{
  const b=await Sandbox.attach(a.config);
  try{
   assert.equal(a.config.protocol_version,1);
   assert.equal((await b.botApi('getMe')).is_bot,true);
   await b.sendMessage('/start');
   const updates=await a.botApi('getUpdates',{timeout:0});
   assert.equal(updates[0].message.text,'/start');
   await a.botApi('sendMessage',{chat_id:100001,text:'Hello'});
   assert.deepEqual((await b.messages()).map(m=>m.text),['/start','Hello']);
   assert.equal(a.adapters.telegraf().telegram.apiRoot,a.config.api_root);
   assert.equal(a.adapters.grammy().client.apiRoot,a.config.api_root);
   await assert.rejects(Sandbox.attach({...a.config,control_key:'bad'}));
   await assert.rejects(Sandbox.attach({...a.config,api_root:'https://example.com'}));
  }finally{await b.stop()}
  assert.equal((await a.messages()).length,2);
  const c=await Sandbox.start({binary});
  try{assert.deepEqual(await c.messages(),[])}finally{await c.stop()}
 }finally{await a.stop();await a.stop()}
 await assert.rejects(a.messages());
});
test('missing executable rejects without hanging',async()=>{await assert.rejects(Sandbox.start({binary:binary+'.missing'}))});


test('inline keyboard and callback answer through SDK',async()=>{
 const s=await Sandbox.start({binary});
 try{
  const m=await s.botApi('sendMessage',{chat_id:100001,text:'Choose',reply_markup:{inline_keyboard:[[{text:'Confirm',callback_data:'confirm'}]]}});
  const q=await s.clickButton(m.message_id,0,0);
  assert.equal(q.data,'confirm');
  const updates=await s.botApi('getUpdates',{timeout:0});
  assert.equal(updates[0].callback_query.id,q.id);
  await s.botApi('answerCallbackQuery',{callback_query_id:q.id,text:'Confirmed'});
  assert.deepEqual(await s.callbacks(),[{id:q.id,answered:true,text:'Confirmed',show_alert:false}]);
 }finally{await s.stop()}
});
