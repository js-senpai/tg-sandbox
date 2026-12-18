import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {once} from 'node:events';
const suite=process.argv[2];
const cases=suite==='node'?['telegraf','grammy']:suite==='python'?['aiogram','ptb']:[];
assert.ok(cases.length,'Specify node or python');
for(const kind of cases){
 const command=JSON.parse(process.env.TG_SANDBOX_ENGINE||'["node","sdk/node/engine-cli.cjs"]');
 assert.ok(Array.isArray(command)&&command.length,'Specify an engine command');
 const child=spawn(command[0],command.slice(1),{stdio:['ignore','pipe','pipe']});
 let output='',stderr='';
 child.stdout.setEncoding('utf8');child.stderr.setEncoding('utf8');
 child.stdout.on('data',s=>{output+=s});child.stderr.on('data',s=>{stderr+=s});
 const exited=once(child,'exit');
 let fixture;
 try{
  const deadline=Date.now()+8000;
  while(!output.includes('\n')){
   if(child.exitCode!==null||Date.now()>deadline)throw Error('Runtime startup failed: '+stderr);
   await new Promise(r=>setTimeout(r,50));
  }
  const config=JSON.parse(output.split('\n')[0]);
  assert.equal(config.protocol_version,1);
  assert.match(config.api_root,/^http:\/\/127\.0\.0\.1:\d+$/);
  const root=config.api_root,token=config.bot_token,key=config.control_key;
  async function api(path,body,auth){
   const r=await fetch(root+path,{method:body?'POST':'GET',headers:{'Content-Type':'application/json',...(auth?{Authorization:'Bearer '+key}:{})},...(body?{body:JSON.stringify(body)}:{})});
   assert.equal(r.status,200);const j=await r.json();assert.equal(j.ok,true);return j.result;
  }
  await api('/sandbox/v1/messages',{text:'/start'},true);
  const cmd=suite==='node'?process.execPath:'python';
  const args=suite==='node'?['compatibility/node/fixture.mjs',kind]:['compatibility/python/fixture.py',kind];
  fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token},stdio:['ignore','pipe','pipe']});
  let log='';fixture.stdout.on('data',s=>{log+=s});fixture.stderr.on('data',s=>{log+=s});
  const timer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
  let code;try{[code]=await once(fixture,'exit')}finally{clearTimeout(timer)}
  console.log(log.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
  assert.equal(code,0,kind+' fixture failed');
  const messages=await api('/sandbox/v1/messages',null,true);
  assert.deepEqual(messages.map(m=>m.text),['/start','reply from '+kind]);
  assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
  console.log(kind+': update, real handler, reply and acknowledgement verified');
  // Telegraf 4.16.3 predates the current Business API surface.
  if(kind!=='telegraf'){
   const owner=(await api('/sandbox/v1/users',{first_name:'Business Owner'},true)).user.id;
   const peer=(await api('/sandbox/v1/users',{first_name:'Customer'},true)).user.id;
   await api('/sandbox/v1/business/eligibility',{enabled:true},true);
   await api('/sandbox/v1/business/accounts',{user_id:owner,enabled:true},true);
   const connection=await api('/sandbox/v1/business/connections',{user_id:owner,is_enabled:true,rights:{can_reply:true}},true);
   await api('/sandbox/v1/business/chats',{business_connection_id:connection.id,chat_id:peer,enabled:true},true);
   // Subscribe before injecting the fixture; allowed_updates is sticky.
   await api('/bot'+token+'/getUpdates',{allowed_updates:['business_message']});
   const incoming=await api('/sandbox/v1/business/messages',{business_connection_id:connection.id,chat_id:peer,text:'Business question'},true);
   fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token,TG_TEST_BUSINESS_ID:connection.id},stdio:['ignore','pipe','pipe']});
   let businessLog='';fixture.stdout.on('data',s=>{businessLog+=s});fixture.stderr.on('data',s=>{businessLog+=s});
   const businessTimer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
   let businessCode;try{[businessCode]=await once(fixture,'exit')}finally{clearTimeout(businessTimer)}
   console.log(businessLog.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
   assert.equal(businessCode,0,kind+' Business fixture failed');
   const history=await api('/sandbox/v1/business/messages?business_connection_id='+encodeURIComponent(connection.id),null,true);
   assert.deepEqual(history.map(m=>m.text),['Business question','business reply from '+kind]);
   assert.equal(history[0].message_id,incoming.message_id);
   assert.equal(history[1].from.id,owner);
   assert.equal(history[1].sender_business_bot.id,123456);
   assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
   assert.deepEqual((await api('/sandbox/v1/messages',null,true)).map(m=>m.text),['/start','reply from '+kind]);
   console.log(kind+': Business update dispatch, connection lookup, reply, isolation and acknowledgement verified');
  }
  // Real loopback HTTP receiver; no public endpoint or polling.
  fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token,TG_TEST_WEBHOOK:'1'},stdio:['ignore','pipe','pipe']});
  let hookLog='';fixture.stdout.on('data',s=>{hookLog+=s});fixture.stderr.on('data',s=>{hookLog+=s});
  const hookExit=once(fixture,'exit');
  const hookTimer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
  try{
   const until=Date.now()+12000;
   while(!/WEBHOOK_READY (\d+)\n/.test(hookLog)){
    if(fixture.exitCode!==null||Date.now()>until)throw Error('Webhook receiver startup failed: '+hookLog.replaceAll(token,'[synthetic-token]'));
    await new Promise(r=>setTimeout(r,25));
   }
   const url='http://127.0.0.1:'+hookLog.match(/WEBHOOK_READY (\d+)\n/)[1]+'/hook';
   await api('/sandbox/v1/webhook/allow',{url},true);
   await api('/bot'+token+'/setWebhook',{url,secret_token:'fixture_secret',allowed_updates:['message']});
   await api('/sandbox/v1/messages',{text:'/start'},true);
   const [hookCode]=await hookExit;
   assert.equal(hookCode,0,kind+' webhook fixture failed');
   const deadline=Date.now()+5000;
   while((await api('/bot'+token+'/getWebhookInfo',{})).pending_update_count!==0){
    if(Date.now()>deadline)throw Error('Webhook acknowledgement missing');
    await new Promise(r=>setTimeout(r,25));
   }
   await api('/bot'+token+'/deleteWebhook',{});
   await api('/sandbox/v1/webhook/allow',{url:''},true);
   assert.deepEqual((await api('/sandbox/v1/messages',null,true)).map(m=>m.text),['/start','reply from '+kind,'/start','webhook reply from '+kind]);
   assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
   console.log(kind+': HTTP webhook secret, handler, reply and acknowledgement verified');
  }finally{
   clearTimeout(hookTimer);
   console.log(hookLog.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
  }
  fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token,TG_TEST_MEDIA:'1'},stdio:['ignore','pipe','pipe']});
  let mediaLog='';fixture.stdout.on('data',s=>{mediaLog+=s});fixture.stderr.on('data',s=>{mediaLog+=s});
  const mediaTimer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
  let mediaCode;try{[mediaCode]=await once(fixture,'exit')}finally{clearTimeout(mediaTimer)}
  console.log(mediaLog.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
  assert.equal(mediaCode,0,kind+' media fixture failed');
  const mediaHistory=(await api('/sandbox/v1/messages',null,true)).slice(-3);
  assert.equal(mediaHistory[0].document.file_name,'fixture.txt');
  assert.equal(mediaHistory[1].photo[0].width,1);
  assert.equal(mediaHistory[2].document.file_id,mediaHistory[0].document.file_id);
  assert.equal(mediaHistory[2].caption,'reused');
  console.log(kind+': native media upload, file lookup, download bytes and reuse verified');
  const groupOwner=(await api('/sandbox/v1/users',{first_name:'Group Owner'},true)).user.id;
  const groupPeer=(await api('/sandbox/v1/users',{first_name:'Group Member'},true)).user.id;
  const group=(await api('/sandbox/v1/groups',{title:'Framework Group',type:'supergroup',owner_id:groupOwner},true)).chat;
  const groupPath='/sandbox/v1/groups/'+group.id;
  await api('/bot'+token+'/getUpdates',{allowed_updates:['message']});
  await api(groupPath+'/members',{user_id:groupPeer,status:'member'},true);
  await api(groupPath+'/members',{user_id:123456,status:'administrator',rights:{can_restrict_members:true}},true);
  await api(groupPath+'/messages',{user_id:groupPeer,text:'/start'},true);
  fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token,TG_TEST_GROUP_ID:String(group.id)},stdio:['ignore','pipe','pipe']});
  let groupLog='';fixture.stdout.on('data',s=>{groupLog+=s});fixture.stderr.on('data',s=>{groupLog+=s});
  const groupTimer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
  let groupCode;try{[groupCode]=await once(fixture,'exit')}finally{clearTimeout(groupTimer)}
  console.log(groupLog.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
  assert.equal(groupCode,0,kind+' group fixture failed');
  const groupHistory=await api('/sandbox/v1/messages?chat_id='+group.id,null,true);
  assert.deepEqual(groupHistory.map(m=>m.text),['/start','edited group reply from '+kind]);
  assert.equal(groupHistory[1].reply_to_message.message_id,groupHistory[0].message_id);
  assert.equal(groupHistory[1].chat.type,'supergroup');
  assert.equal((await api('/bot'+token+'/getChatMember',{chat_id:group.id,user_id:groupPeer})).status,'kicked');
  assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
  console.log(kind+': native group command, membership, reply, edit and moderation verified');
  const channelOwner=(await api('/sandbox/v1/users',{first_name:'Channel Owner'},true)).user.id;
  const channel=(await api('/sandbox/v1/groups',{title:'Framework Channel',type:'channel',owner_id:channelOwner},true)).chat;
  const channelPath='/sandbox/v1/groups/'+channel.id;
  await api('/bot'+token+'/getUpdates',{allowed_updates:['channel_post','edited_channel_post']});
  await api(channelPath+'/members',{user_id:123456,status:'administrator',rights:{can_post_messages:true,can_edit_messages:true,can_delete_messages:true,can_change_info:true}},true);
  await api('/sandbox/v1/groups/privacy',{enabled:true},true);
  const post=await api(channelPath+'/messages',{user_id:channelOwner,text:'Channel announcement'},true);
  await api(channelPath+'/edit',{user_id:channelOwner,message_id:post.message_id,text:'Edited announcement'},true);
  fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token,TG_TEST_CHANNEL_ID:String(channel.id)},stdio:['ignore','pipe','pipe']});
  let channelLog='';fixture.stdout.on('data',s=>{channelLog+=s});fixture.stderr.on('data',s=>{channelLog+=s});
  const channelTimer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
  let channelCode;try{[channelCode]=await once(fixture,'exit')}finally{clearTimeout(channelTimer)}
  console.log(channelLog.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
  assert.equal(channelCode,0,kind+' channel fixture failed');
  const channelState=await api(channelPath,null,true);
  assert.equal(channelState.chat.title,'Renamed by '+kind);
  assert.equal(channelState.description,'Local description from '+kind);
  assert.equal(channelState.members['123456'].status,'left');
  const channelHistory=await api('/sandbox/v1/messages?chat_id='+channel.id,null,true);
  assert.deepEqual(channelHistory.map(m=>m.text),['Edited announcement','edited channel reply from '+kind]);
  for(const m of channelHistory){assert.equal(m.from,undefined);assert.equal(m.sender_chat.id,channel.id)}
  await api(channelPath+'/messages',{user_id:channelOwner,text:'After departure'},true);
  assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
  console.log(kind+': native channel post/edit dispatch, posting rights, metadata, deletion and departure verified');
  await api('/bot'+token+'/getUpdates',{allowed_updates:['message','pre_checkout_query']});
  await api('/sandbox/v1/payments/balance',{user_id:100001,balance:100},true);
  async function paymentPhase(phase,charge='',expiry=''){
   fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token,TG_TEST_PAYMENT:phase,TG_TEST_PAYMENT_CHARGE:charge,TG_TEST_SUBSCRIPTION_EXPIRY:String(expiry)},stdio:['ignore','pipe','pipe']});
   let log='';fixture.stdout.on('data',s=>{log+=s});fixture.stderr.on('data',s=>{log+=s});
   const timer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
   let code;try{[code]=await once(fixture,'exit')}finally{clearTimeout(timer)}
   console.log(log.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
   assert.equal(code,0,kind+' payment '+phase+' failed');
  }
  await paymentPhase('invoice');
  const invoice=(await api('/sandbox/v1/messages?chat_id=100001',null,true)).at(-1);
  assert.equal(invoice.invoice.total_amount,25);
  await api('/sandbox/v1/payments/checkout',{user_id:100001,message_id:invoice.message_id},true);
  await paymentPhase('settle');
  if(kind==='aiogram'||kind==='ptb'){
   assert.equal((await api('/sandbox/v1/payments/balance?user_id=100001',null,true)).balance,75);
   assert.equal((await api('/bot'+token+'/getMyStarBalance',{})).amount,25);
   const paid=(await api('/sandbox/v1/messages?chat_id=100001',null,true)).at(-1).successful_payment;
   await paymentPhase('refund',paid.telegram_payment_charge_id);
  }
  const receipts=(await api('/sandbox/v1/messages?chat_id=100001',null,true)).slice(-2);
  assert.equal(receipts[0].successful_payment.invoice_payload,'framework-order');
  assert.equal(receipts[1].refunded_payment.telegram_payment_charge_id,receipts[0].successful_payment.telegram_payment_charge_id);
  assert.equal((await api('/sandbox/v1/payments/balance?user_id=100001',null,true)).balance,100);
  assert.equal((await api('/bot'+token+'/getMyStarBalance',{})).amount,0);
  assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
  console.log(kind+': native Stars invoice, checkout, receipt, refund and acknowledgement verified');
  // Invoice creation and cancellation are driven by the trusted harness.
  // The real framework must dispatch and deserialize both recurring receipts.
  const link=await api('/bot'+token+'/createInvoiceLink',{title:'Monthly',description:'Local subscription',payload:'framework-monthly',currency:'XTR',subscription_period:2592000,prices:[{label:'Month',amount:10}]});
  const checkout=await api('/sandbox/v1/payments/link-checkout',{user_id:100001,link},true);
  assert.ok(checkout.pre_checkout_query.id);
  const start=(await api('/sandbox/v1/payments/clock',null,true)).unix_time;
  await paymentPhase('subscription-first','',start+2592000);
  const first=(await api('/sandbox/v1/messages?chat_id=100001',null,true)).at(-1).successful_payment;
  assert.equal(first.is_first_recurring,true);
  assert.equal((await api('/sandbox/v1/payments/balance?user_id=100001',null,true)).balance,90);
  const advanced=await api('/sandbox/v1/payments/clock',{advance_seconds:2592000},true);
  assert.equal(advanced.renewed_subscriptions,1);
  await paymentPhase('subscription-renewal','',start+2*2592000);
  const renewal=(await api('/sandbox/v1/messages?chat_id=100001',null,true)).at(-1).successful_payment;
  assert.notEqual(renewal.telegram_payment_charge_id,first.telegram_payment_charge_id);
  assert.equal((await api('/sandbox/v1/payments/balance?user_id=100001',null,true)).balance,80);
  await api('/bot'+token+'/editUserStarSubscription',{user_id:100001,telegram_payment_charge_id:first.telegram_payment_charge_id,is_canceled:true});
  assert.equal((await api('/sandbox/v1/payments/clock',{advance_seconds:2592000},true)).ended_subscriptions,1);
  assert.equal((await api('/bot'+token+'/getMyStarBalance',{})).amount,20);
  assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
  console.log(kind+': recurring Stars first and renewal receipt dispatch, exact expiry, cancellation and acknowledgement verified');
 }finally{
  if(fixture?.exitCode===null&&fixture?.signalCode===null)fixture.kill('SIGKILL');
  child.kill('SIGTERM');
  const timer=setTimeout(()=>child.kill('SIGKILL'),6000);timer.unref();
  await exited;clearTimeout(timer);
 }
}

