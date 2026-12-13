import assert from 'node:assert/strict';
import http from 'node:http';
import {once} from 'node:events';
import {Telegraf} from 'telegraf';
import {Bot,InputFile} from 'grammy';

const {TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token}=process.env;
assert.match(root,/^http:\/\/127\.0\.0\.1:\d+$/);
assert.match(token,/^123456:[a-f0-9]+$/);
const kind=process.argv[2];
const reply='reply from '+kind;
const businessId=process.env.TG_TEST_BUSINESS_ID;
if(process.env.TG_TEST_PAYMENT){
 const phase=process.env.TG_TEST_PAYMENT;
 const params={chat_id:100001,title:'Framework item',description:'Local only',payload:'framework-order',currency:'XTR',provider_token:'',prices:[{label:'Item',amount:25}]};
 let bot,call;
 if(kind==='telegraf'){
  bot=new Telegraf(token,{telegram:{apiRoot:root}});
  bot.botInfo=await bot.telegram.getMe();
  call=(method,p)=>bot.telegram.callApi(method,p);
 }else if(kind==='grammy'){
  bot=new Bot(token,{client:{apiRoot:root}});await bot.init();
  call=(method,p)=>bot.api.raw[method](p);
 }else throw Error('Unknown fixture');
 if(phase==='subscription-first'||phase==='subscription-renewal'){
  const first=phase==='subscription-first';
  const handled=[];
  bot.on('pre_checkout_query',async ctx=>{
   assert.equal(first,true,'renewal must not require checkout');
   const q=ctx.update.pre_checkout_query;
   assert.equal(q.invoice_payload,'framework-monthly');
   assert.equal(q.currency,'XTR');
   assert.equal(q.total_amount,10);
   await call('answerPreCheckoutQuery',{pre_checkout_query_id:q.id,ok:true});
   handled.push('checkout');
  });
  bot.on('message',async ctx=>{
   const m=ctx.update.message,p=m.successful_payment;
   assert.ok(p);
   assert.equal(m.chat.id,100001);
   assert.equal(p.invoice_payload,'framework-monthly');
   assert.equal(p.currency,'XTR');
   assert.equal(p.total_amount,10);
   assert.equal(p.is_recurring,true);
   assert.equal(Boolean(p.is_first_recurring),first);
   assert.equal(p.subscription_expiration_date,Number(process.env.TG_TEST_SUBSCRIPTION_EXPIRY));
   assert.equal((await call('getMyStarBalance',{})).amount,first?10:20);
   handled.push('receipt');
  });
  let offset=0;
  const expected=first?['checkout','receipt']:['receipt'];
  for(const _ of expected){
   const updates=await call('getUpdates',{offset,timeout:1,allowed_updates:['message','pre_checkout_query']});
   assert.equal(updates.length,1);
   await bot.handleUpdate(updates[0]);
   offset=updates[0].update_id+1;
  }
  assert.deepEqual(handled,expected);
  assert.deepEqual(await call('getUpdates',{offset,timeout:0}),[]);
 }else if(phase==='invoice'){
  const m=await call('sendInvoice',params);
  assert.equal(m.invoice.currency,'XTR');
 }else{
  let handled=[];
  bot.on('pre_checkout_query',async ctx=>{
   const q=ctx.update.pre_checkout_query;
   assert.equal(q.invoice_payload,'framework-order');
   assert.equal(q.total_amount,25);
   await call('answerPreCheckoutQuery',{pre_checkout_query_id:q.id,ok:true});
   handled.push('checkout');
  });
  bot.on('message',async ctx=>{
   const m=ctx.update.message;
   if(m.successful_payment){
    assert.equal(m.successful_payment.total_amount,25);
    assert.equal((await call('getMyStarBalance',{})).amount,25);
    await call('refundStarPayment',{user_id:100001,telegram_payment_charge_id:m.successful_payment.telegram_payment_charge_id});
    handled.push('paid');
   }else if(m.refunded_payment){assert.equal(m.refunded_payment.total_amount,25);handled.push('refunded')}
  });
  let offset=0;
  for(let i=0;i<3;i++){
   const updates=await call('getUpdates',{offset,timeout:1,allowed_updates:['message','pre_checkout_query']});
   assert.equal(updates.length,1);
   await bot.handleUpdate(updates[0]);
   offset=updates[0].update_id+1;
  }
  assert.deepEqual(handled,['checkout','paid','refunded']);
  assert.deepEqual(await call('getUpdates',{offset,timeout:0}),[]);
 }
}else if(process.env.TG_TEST_CHANNEL_ID){
 const channelId=Number(process.env.TG_TEST_CHANNEL_ID);
 assert.ok(Number.isSafeInteger(channelId)&&channelId<0);
 let bot,api,getUpdates,handled=[];
 const receive=async(ctx,edited)=>{
  const msg=edited?ctx.update.edited_channel_post:ctx.update.channel_post;
  assert.equal(msg.chat.id,channelId);
  assert.equal(msg.chat.type,'channel');
  assert.equal(msg.sender_chat.id,channelId);
  assert.equal(msg.from,undefined);
  assert.equal(msg.text,edited?'Edited announcement':'Channel announcement');
  handled.push(msg.message_id);
  if(!edited)return;
  const membership=await api.getChatMember(channelId,123456);
  assert.equal(membership.status,'administrator');
  assert.equal(membership.can_post_messages,true);
  assert.equal(membership.can_change_info,true);
  const response=await api.sendMessage(channelId,'channel reply from '+kind);
  assert.equal(response.sender_chat.id,channelId);
  await api.editMessageText(channelId,response.message_id,'edited channel reply from '+kind);
  const temporary=await api.sendMessage(channelId,'temporary channel post');
  await api.deleteMessage(channelId,temporary.message_id);
  await api.setChatTitle(channelId,'Renamed by '+kind);
  await api.setChatDescription(channelId,'Local description from '+kind);
 };
 if(kind==='telegraf'){
  bot=new Telegraf(token,{telegram:{apiRoot:root}});
  const telegram=bot.telegram;
  api={getChatMember:(...a)=>telegram.getChatMember(...a),sendMessage:(...a)=>telegram.sendMessage(...a),editMessageText:(id,mid,text)=>telegram.editMessageText(id,mid,undefined,text),deleteMessage:(...a)=>telegram.deleteMessage(...a),setChatTitle:(...a)=>telegram.setChatTitle(...a),setChatDescription:(...a)=>telegram.setChatDescription(...a),leaveChat:id=>telegram.leaveChat(id)};
  bot.botInfo=await telegram.getMe();
  getUpdates=opts=>telegram.callApi('getUpdates',opts);
 }else if(kind==='grammy'){
  bot=new Bot(token,{client:{apiRoot:root}});api=bot.api;await bot.init();
  getUpdates=opts=>api.getUpdates(opts);
 }else throw Error('Unknown fixture');
 bot.on('channel_post',ctx=>receive(ctx,false));
 bot.on('edited_channel_post',ctx=>receive(ctx,true));
 const updates=await getUpdates({timeout:1,allowed_updates:['channel_post','edited_channel_post']});
 assert.equal(updates.length,2);
 for(const update of updates)await bot.handleUpdate(update);
 assert.equal(handled.length,2);
 assert.equal(handled[0],handled[1]);
 assert.deepEqual(await getUpdates({offset:updates[1].update_id+1,timeout:0}),[]);
 await api.leaveChat(channelId);
}else if(process.env.TG_TEST_GROUP_ID){
 const groupId=Number(process.env.TG_TEST_GROUP_ID);
 assert.ok(Number.isSafeInteger(groupId)&&groupId<0);
 let handled=0;
 let bot,api,getUpdates;
 const receive=async ctx=>{
  const msg=ctx.message;
  assert.equal(msg.chat.id,groupId);
  assert.equal(msg.chat.type,'supergroup');
  assert.equal(await api.getChatMemberCount(groupId),3);
  assert.equal((await api.getChatMember(groupId,msg.from.id)).status,'member');
  const response=await api.sendMessage(groupId,'group reply from '+kind,{reply_parameters:{message_id:msg.message_id}});
  await api.editMessageText(groupId,response.message_id,'edited group reply from '+kind);
  await api.banChatMember(groupId,msg.from.id);
  assert.equal((await api.getChatMember(groupId,msg.from.id)).status,'kicked');
  handled++;
 };
 if(kind==='telegraf'){
  bot=new Telegraf(token,{telegram:{apiRoot:root}});
  // The legacy convenience method uses getChatMembersCount; call the current
  // Bot API method through Telegraf's own generic client instead.
  api={getChatMemberCount:id=>bot.telegram.callApi('getChatMemberCount',{chat_id:id}),getChatMember:(id,uid)=>bot.telegram.getChatMember(id,uid),sendMessage:(...args)=>bot.telegram.sendMessage(...args),editMessageText:(id,mid,text)=>bot.telegram.editMessageText(id,mid,undefined,text),banChatMember:(id,uid)=>bot.telegram.banChatMember(id,uid)};
  bot.start(receive);bot.botInfo=await bot.telegram.getMe();
  getUpdates=opts=>bot.telegram.callApi('getUpdates',opts);
 }else if(kind==='grammy'){
  bot=new Bot(token,{client:{apiRoot:root}});api=bot.api;bot.command('start',receive);await bot.init();
  getUpdates=opts=>bot.api.getUpdates(opts);
 }else throw Error('Unknown fixture');
 const updates=await getUpdates({timeout:1,allowed_updates:['message']});
 assert.equal(updates.length,1);
 await bot.handleUpdate(updates[0]);
 assert.equal(handled,1);
 await getUpdates({offset:updates[0].update_id+1,timeout:0});
}else if(process.env.TG_TEST_MEDIA==='1'){
 const data=Buffer.from('framework media fixture');
 const png=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC','base64');
 let document,photo,lookup,reuse;
 if(kind==='telegraf'){
  const bot=new Telegraf(token,{telegram:{apiRoot:root}});
  document=await bot.telegram.sendDocument(100001,{source:data,filename:'fixture.txt'});
  photo=await bot.telegram.sendPhoto(100001,{source:png,filename:'fixture.png'});
  lookup=id=>bot.telegram.getFile(id);
  reuse=id=>bot.telegram.sendDocument(100001,id,{caption:'reused'});
 }else if(kind==='grammy'){
  const bot=new Bot(token,{client:{apiRoot:root}});
  document=await bot.api.sendDocument(100001,new InputFile(data,'fixture.txt'));
  photo=await bot.api.sendPhoto(100001,new InputFile(png,'fixture.png'));
  lookup=id=>bot.api.getFile(id);
  reuse=id=>bot.api.sendDocument(100001,id,{caption:'reused'});
 }else throw Error('Unknown fixture');
 for(const [id,expected] of [[document.document.file_id,data],[photo.photo[0].file_id,png]]){
  const file=await lookup(id);
  assert.match(file.file_path,/^(documents|photos)\/sandbox-(doc|photo)-[a-f0-9]{64}$/);
  const response=await fetch(root+'/file/bot'+token+'/'+file.file_path,{redirect:'error'});
  assert.equal(response.status,200);
  assert.deepEqual(Buffer.from(await response.arrayBuffer()),expected);
 }
 assert.equal((await reuse(document.document.file_id)).document.file_id,document.document.file_id);
}else if(process.env.TG_TEST_WEBHOOK==='1'){
 let bot;
 let handled=0;
 if(kind==='telegraf'){
  bot=new Telegraf(token,{telegram:{apiRoot:root}});
  bot.start(async ctx=>{await ctx.reply('webhook reply from '+kind);handled++});
  bot.botInfo=await bot.telegram.getMe();
 }else if(kind==='grammy'){
  bot=new Bot(token,{client:{apiRoot:root}});
  bot.command('start',async ctx=>{await ctx.reply('webhook reply from '+kind);handled++});
  await bot.init();
 }else throw Error('Unknown fixture');
 let finish,fail;
 const delivered=new Promise((resolve,reject)=>{finish=resolve;fail=reject});
 const receiver=http.createServer(async(req,res)=>{
  try{
   assert.equal(req.method,'POST');
   assert.equal(req.url,'/hook');
   assert.equal(req.headers['x-telegram-bot-api-secret-token'],'fixture_secret');
   let body='';
   for await(const chunk of req){body+=chunk;if(body.length>65536)throw Error('Too large')}
   await bot.handleUpdate(JSON.parse(body));
   assert.equal(handled,1);
   res.writeHead(204);res.end(()=>finish());
  }catch(error){res.writeHead(500);res.end();fail(error)}
 });
 receiver.listen(0,'127.0.0.1');
 await once(receiver,'listening');
 console.log('WEBHOOK_READY '+receiver.address().port);
 try{await delivered}finally{await new Promise(resolve=>receiver.close(resolve))}
}else if(businessId){
 assert.equal(kind,'grammy');
 const bot=new Bot(token,{client:{apiRoot:root}});
 let handled=0;
 bot.on('business_message',async ctx=>{
  const msg=ctx.update.business_message;
  assert.equal(msg.business_connection_id,businessId);
  const connection=await ctx.api.getBusinessConnection(businessId);
  assert.equal(connection.is_enabled,true);
  await ctx.api.sendMessage(msg.chat.id,'business reply from '+kind,{business_connection_id:businessId});
  handled++;
 });
 await bot.init();
 const updates=await bot.api.getUpdates({timeout:1,allowed_updates:['business_message']});
 assert.equal(updates.length,1);
 await bot.handleUpdate(updates[0]);
 assert.equal(handled,1);
 await bot.api.getUpdates({offset:updates[0].update_id+1,timeout:0});
}else if(kind==='telegraf'){
 const bot=new Telegraf(token,{telegram:{apiRoot:root}});
 bot.start(ctx=>ctx.reply(reply));
 assert.equal((await bot.telegram.getMe()).username,'sandbox_fixture_bot');
 await bot.telegram.deleteWebhook({drop_pending_updates:false});
 const updates=await bot.telegram.callApi('getUpdates',{timeout:1,allowed_updates:['message']});
 assert.equal(updates.length,1);
 await bot.handleUpdate(updates[0]);
 await bot.telegram.callApi('getUpdates',{offset:updates[0].update_id+1,timeout:0});
}else if(kind==='grammy'){
 const bot=new Bot(token,{client:{apiRoot:root}});
 bot.command('start',ctx=>ctx.reply(reply));
 await bot.init();
 await bot.api.deleteWebhook({drop_pending_updates:false});
 const updates=await bot.api.getUpdates({timeout:1,allowed_updates:['message']});
 assert.equal(updates.length,1);
 await bot.handleUpdate(updates[0]);
 await bot.api.getUpdates({offset:updates[0].update_id+1,timeout:0});
}else throw Error('Unknown fixture');
console.log(kind+' command dispatch passed');

