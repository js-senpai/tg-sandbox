const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../index.cjs');

test('explicit press reopens a hidden one-time keyboard',async()=>{
 const s=await Sandbox.start();
 try{
  await s.sendMessage('/start');
  await s.botApi('sendMessage',{chat_id:100001,text:'Choose',reply_markup:{keyboard:[[{text:'Yes'}]],one_time_keyboard:true}});
  await s.pressReplyButton(100001,0,0);
  assert.equal((await s.replyKeyboard(100001)).hidden,true);
  assert.equal((await s.pressReplyButton(100001,0,0)).text,'Yes');
  assert.equal((await s.replyKeyboard(100001)).hidden,false);
 }finally{await s.stop()}
});

test('leaving a group twice is safe',async()=>{
 const s=await Sandbox.start();
 try{
  const owner=(await s.createUser({first_name:'Owner'})).user.id;
  const id=(await s.createGroup('Group','supergroup',owner)).chat.id;
  assert.equal(await s.botApi('leaveChat',{chat_id:id}),true);
  assert.equal(await s.botApi('leaveChat',{chat_id:id}),true);
  await assert.rejects(s.botApi('getChat',{chat_id:id}),/HTTP 403/);
 }finally{await s.stop()}
});

test('overlapping long polls conflict and release after completion',async()=>{
 const s=await Sandbox.start();
 try{
  const first=s.botApi('getUpdates',{timeout:2});
  let conflict=false;
  for(let i=0;i<30&&!conflict;i++){
   try{await s.botApi('getUpdates',{timeout:0})}catch(e){assert.match(e.message,/HTTP 409/);conflict=true}
   if(!conflict)await new Promise(r=>setTimeout(r,10));
  }
  assert.equal(conflict,true);
  await s.sendMessage('wake');
  assert.equal((await first)[0].message.text,'wake');
  assert.equal((await s.botApi('getUpdates',{timeout:0})).length,1);
 }finally{await s.stop()}
});
