const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../index.cjs');
test('owned process, attached client, actual bot reply and isolation',async()=>{
 const a=await Sandbox.start();
 const firstToken=a.token;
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
  const c=await Sandbox.start();
  try{assert.notEqual(c.token,firstToken);assert.deepEqual(await c.messages(),[])}finally{await c.stop()}
 }finally{await a.stop();await a.stop()}
 await assert.rejects(a.messages());
});
test('unknown startup options are rejected',async()=>{await assert.rejects(Sandbox.start({unsupportedOption:true}))});


test('inline keyboard and callback answer through SDK',async()=>{
 const s=await Sandbox.start();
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

test('persistent history and queue survive owned process restart',async()=>{
 const fs=require('node:fs/promises'),os=require('node:os'),path=require('node:path');
 const dir=await fs.mkdtemp(path.join(os.tmpdir(),'tg-state-'));
 const databasePath=path.join(dir,'sandbox.sqlite');
 let s;
 try{
  s=await Sandbox.start({databasePath});
  const oldToken=s.token;
  await s.sendMessage('/start');
  await s.botApi('sendMessage',{chat_id:100001,text:'Saved'});
  await s.stop();
  s=await Sandbox.start({databasePath});
  assert.equal(s.token,oldToken);
  assert.equal((await fetch(s.apiRoot+'/bot'+oldToken+'/getMe')).status,200);
  assert.deepEqual((await s.messages()).map(m=>m.text),['/start','Saved']);
  assert.equal((await s.botApi('getUpdates'))[0].message.text,'/start');
  await s.botApi('getUpdates',{offset:2});
  await s.stop();
  s=await Sandbox.start({databasePath});
  assert.deepEqual(await s.botApi('getUpdates'),[]);
 }finally{if(s)await s.stop();await fs.rm(dir,{recursive:true,force:true})}
});

test('legacy persistent database mints a token once and then retains it',async()=>{
 const fs=require('node:fs/promises'),os=require('node:os'),path=require('node:path');
 const {DatabaseSync}=require('node:sqlite');
 const dir=await fs.mkdtemp(path.join(os.tmpdir(),'tg-legacy-token-'));
 const databasePath=path.join(dir,'sandbox.sqlite');let s;
 try{
  s=await Sandbox.start({databasePath});await s.stop();
  const db=new DatabaseSync(databasePath);
  const payload=JSON.parse(db.prepare('SELECT payload FROM sandbox_state WHERE id=1').get().payload);
  delete payload._credentials;
  db.prepare('UPDATE sandbox_state SET payload=? WHERE id=1').run(JSON.stringify(payload));db.close();
  s=await Sandbox.start({databasePath});const firstToken=s.token;await s.stop();
  s=await Sandbox.start({databasePath});assert.equal(s.token,firstToken);
 }finally{if(s)await s.stop();await fs.rm(dir,{recursive:true,force:true})}
});

test('Bot API errors preserve wire code, description, status, and retry delay',async()=>{
 const s=await Sandbox.start();
 try{
  await assert.rejects(s.botApi('getUpdates',{timeout:51}),e=>{
   assert.equal(e.status,400);
   assert.equal(e.error_code,400);
   assert.match(e.description,/timeout/i);
   return true;
  });
  await s.setFault({method:'sendMessage',kind:'rate_limit',count:1,retry_after:3});
  await assert.rejects(s.botApi('sendMessage',{chat_id:100001,text:'limited'}),e=>{
   assert.equal(e.status,429);
   assert.equal(e.error_code,429);
   assert.match(e.description,/retry after/i);
   assert.equal(e.retryAfter,3);
   return true;
  });
 }finally{await s.stop()}
});

test('virtual accounts, private histories and blocked state through SDK',async()=>{
 const s=await Sandbox.start();
 try{
  const alice=(await s.createUser({first_name:'Alice',is_premium:true,language_code:'en'})).user.id;
  const bob=(await s.createUser({first_name:'Bob'})).user.id;
  assert.notEqual(alice,bob);
  await assert.rejects(s.botApi('sendMessage',{chat_id:alice,text:'early'}));
  await s.sendMessage('/start',alice);
  await s.sendMessage('/start',bob);
  await s.botApi('sendMessage',{chat_id:alice,text:'Alice only'});
  assert.deepEqual((await s.messages(alice)).map(m=>m.text),['/start','Alice only']);
  assert.deepEqual((await s.messages(bob)).map(m=>m.text),['/start']);
  await s.updateUserSettings(alice,{blocked:true,is_premium:false});
  await assert.rejects(s.sendMessage('blocked',alice));
  assert.equal((await s.users()).find(a=>a.user.id===alice).blocked,true);
 }finally{await s.stop()}
});

test('reply, edit, delete and text keyboard through SDK',async()=>{
 const s=await Sandbox.start();
 try{
  const input=await s.sendMessage('question');
  const m=await s.botApi('sendMessage',{chat_id:100001,text:'draft',reply_parameters:{message_id:input.message_id}});
  assert.equal(m.reply_to_message.text,'question');
  const edited=await s.botApi('editMessageText',{chat_id:100001,message_id:m.message_id,text:'answer'});
  assert.equal(edited.text,'answer');
  await s.botApi('deleteMessage',{chat_id:100001,message_id:m.message_id});
  await s.botApi('sendMessage',{chat_id:100001,text:'Choose',reply_markup:{keyboard:[[{text:'Yes'}]],one_time_keyboard:true}});
  assert.deepEqual((await s.replyKeyboard(100001)).keyboard,[['Yes']]);
  assert.equal((await s.pressReplyButton(100001,0,0)).text,'Yes');
  assert.equal((await s.replyKeyboard(100001)).hidden,true);
  await s.botApi('sendMessage',{chat_id:100001,text:'Done',reply_markup:{remove_keyboard:true}});
  assert.equal(await s.replyKeyboard(100001),null);
  assert.deepEqual((await s.messages()).map(m=>m.text),['question','Choose','Yes','Done']);
 }finally{await s.stop()}
});

test('multiple bot clients isolate updates and persist independently',async()=>{
 const fs=require('node:fs/promises'),os=require('node:os'),path=require('node:path');
 const dir=await fs.mkdtemp(path.join(os.tmpdir(),'tg-bots-'));
 const databasePath=path.join(dir,'sandbox.sqlite');
 let root;
 try{
  root=await Sandbox.start({databasePath});
  const bot=await root.createBot({first_name:'Support',username:'support_test_bot'});
  const id=bot.botId,token=bot.token;
  await root.sendMessage('root');await bot.sendMessage('child');
  assert.equal((await bot.botApi('getMe')).username,'support_test_bot');
  assert.equal((await bot.botApi('getUpdates'))[0].message.text,'child');
  assert.equal((await root.botApi('getUpdates'))[0].message.text,'root');
  await root.botApi('getUpdates',{offset:2});
  assert.equal((await bot.botApi('getUpdates')).length,1);
  await bot.stop();assert.equal((await root.listBots()).length,2);
  await root.stop();root=await Sandbox.start({databasePath});
  const restored=await root.forBot(id);
  assert.equal(restored.token,token);
  assert.equal((await fetch(root.apiRoot+'/bot'+token+'/getMe')).status,200);
  assert.deepEqual((await restored.messages()).map(m=>m.text),['child']);
  assert.deepEqual((await root.messages()).map(m=>m.text),['root']);
  await restored.stop();
 }finally{if(root)await root.stop();await fs.rm(dir,{recursive:true,force:true})}
});


test('shared user memberships isolate chat state and propagate Premium',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Support',username:'shared_test_bot'});
  try{
   const [alice,bob]=await Promise.all([root.createUser({first_name:'Alice',is_premium:true}),child.createUser({first_name:'Bob'})]);
   assert.notEqual(alice.user.id,bob.user.id);
   const id=alice.user.id;
   const attached=await child.attachUser(id,root.botId);
   assert.equal(attached.started,false);
   assert.equal(attached.shared_identity,true);
   await child.sendMessage('child',id);
   await child.updateUserSettings(id,{blocked:true,is_premium:false});
   const member=(await root.users()).find(a=>a.user.id===id);
   assert.equal(member.blocked,false);
   assert.equal(member.started,false);
   assert.equal(Boolean(member.user.is_premium),false);
   await root.sendMessage('root',id);
   assert.deepEqual((await root.messages(id)).map(m=>m.text),['root']);
   assert.deepEqual((await child.messages(id)).map(m=>m.text),['child']);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('Business owner mode follows a shared identity attached after activation',async()=>{
 const root=await Sandbox.start();
 try{
  const owner=(await root.createUser({first_name:'Owner'})).user.id;
  await root.setBusinessAccount(owner,true);
  const child=await root.createBot({first_name:'Business',username:'business_attach_bot'});
  try{
   await child.attachUser(owner,root.botId);
   await assert.rejects(child.setBusinessConnection(owner,true),/HTTP 403/);
   await child.setBusinessEligibility(true);
   assert.equal((await child.setBusinessConnection(owner,true)).is_enabled,true);
   assert.deepEqual(await root.businessConnections(),[]);
   await root.setBusinessAccount(owner,false);
   assert.equal((await child.businessConnections())[0].is_enabled,false);
   await assert.rejects(child.setBusinessConnection(owner,true),/HTTP 403/);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('shared Business owner mode, revocation and bot eligibility survive restart',async()=>{
 const fs=require('node:fs/promises'),os=require('node:os'),path=require('node:path');
 const dir=await fs.mkdtemp(path.join(os.tmpdir(),'tg-business-state-'));
 const databasePath=path.join(dir,'state.sqlite');
 let root,child;
 try{
  root=await Sandbox.start({databasePath});
  const owner=(await root.createUser({first_name:'Owner'})).user.id;
  child=await root.createBot({first_name:'Business',username:'shared_business_bot'});
  const childId=child.botId;
  await child.attachUser(owner,root.botId);
  await child.setBusinessAccount(owner,true);
  assert.ok((await root.businessAccounts()).includes(owner));
  await root.setBusinessEligibility(true);
  await child.setBusinessEligibility(true);
  const first=await root.setBusinessConnection(owner,true);
  const second=await child.setBusinessConnection(owner,true);
  assert.notEqual(first.id,second.id);
  await child.stop();
  await root.stop();
  // Reproduce a database written by the previous attach implementation.
  const {DatabaseSync}=require('node:sqlite');
  const db=new DatabaseSync(databasePath);
  try{
   const state=JSON.parse(db.prepare('SELECT payload FROM sandbox_state WHERE id=1').get().payload);
   delete state[childId].business.owners[owner];
   delete state[childId].business.connections[owner];
   db.prepare('UPDATE sandbox_state SET payload=? WHERE id=1').run(JSON.stringify(state));
  }finally{db.close()}
  root=await Sandbox.start({databasePath});
  child=await root.forBot(childId);
  assert.equal((await child.businessConnections()).length,0);
  assert.equal((await child.setBusinessConnection(owner,true)).is_enabled,true);
  assert.equal((await child.businessConnections())[0].is_enabled,true);
  assert.ok((await child.businessAccounts()).includes(owner));
  await child.setBusinessAccount(owner,false);
  assert.equal((await root.businessConnections())[0].is_enabled,false);
  assert.equal((await child.businessConnections())[0].is_enabled,false);
  assert.deepEqual(await root.businessAccounts(),[]);
  assert.deepEqual(await child.businessAccounts(),[]);
 }finally{
  if(child)await child.stop();
  if(root)await root.stop();
  await fs.rm(dir,{recursive:true,force:true});
 }
});

test('Business SDK lifecycle, scoped history and rights',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Business',username:'business_sdk_bot'});
  try{
   const owner=(await child.createUser({first_name:'Owner'})).user.id;
   const peer=(await child.createUser({first_name:'Customer'})).user.id;
   await child.setBusinessEligibility(true);
   await child.setBusinessAccount(owner,true);
   const c=await child.setBusinessConnection(owner,true,{can_reply:true,can_read_messages:true,can_delete_sent_messages:true});
   await child.selectBusinessChat(c.id,peer,true);
   const incoming=await child.injectBusinessMessage(c.id,peer,'Question');
   await child.botApi('readBusinessMessage',{business_connection_id:c.id,chat_id:peer,message_id:incoming.message_id});
   assert.deepEqual(await child.businessReads(c.id),[incoming.message_id]);
   const reply=await child.botApi('sendMessage',{business_connection_id:c.id,chat_id:peer,text:'Answer'});
   await child.editBusinessCustomerMessage(c.id,peer,incoming.message_id,'Updated');
   assert.deepEqual((await child.businessMessages(c.id)).map(m=>m.text),['Updated','Answer']);
   assert.equal((await child.businessConnections())[0].id,c.id);
   assert.equal((await child.businessChats())[0].chat_id,peer);
   await child.advanceBusinessClock(86400);
   await assert.rejects(child.botApi('sendMessage',{business_connection_id:c.id,chat_id:peer,text:'Expired'}));
   await child.botApi('deleteBusinessMessages',{business_connection_id:c.id,message_ids:[reply.message_id]});
   await child.deleteBusinessCustomerMessages(c.id,peer,[incoming.message_id]);
   assert.deepEqual(await child.businessMessages(c.id),[]);
   assert.deepEqual(await root.businessConnections(),[]);
   await assert.rejects(root.businessMessages(c.id));
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('scoped webhook SDK authorization and configuration',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Hook',username:'webhook_sdk_bot'});
  try{
   const url='http://127.0.0.1:18081/hook';
   await assert.rejects(child.setWebhook(url),/HTTP 403/);
   await child.allowWebhook(url);
   assert.equal((await child.webhookAuthorization()).url,url);
   assert.equal((await root.webhookAuthorization()).url,'');
   assert.equal(await child.setWebhook(url,{secret_token:'fixture_secret',allowed_updates:['message']}),true);
   const info=await child.webhookInfo();
   assert.equal(info.url,url);
   assert.equal(info.secret_token,undefined);
   assert.equal((await root.webhookInfo()).url,'');
   await assert.rejects(child.botApi('getUpdates'),/HTTP 409/);
   await child.deleteWebhook();
   await child.allowWebhook('');
   assert.equal((await child.webhookInfo()).url,'');
   assert.equal((await child.webhookAuthorization()).url,'');
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('scoped media SDK byte upload, reuse and download',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Media',username:'media_sdk_bot'});
  try{
   const bytes=Buffer.from('synthetic document');
   const m=await child.injectDocument(bytes,'sample.txt',{caption:'Incoming'});
   assert.equal(m.caption,'Incoming');
   const id=m.document.file_id;
   assert.deepEqual(await child.downloadFile(id),bytes);
   assert.equal((await child.getFile(id)).file_size,bytes.length);
   assert.equal((await child.botApi('sendDocument',{chat_id:100001,document:id})).document.file_id,id);
   const png=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC','base64');
   const photo=await child.injectPhoto(png,'sample.png');
   assert.deepEqual(await child.downloadFile(photo.photo[0].file_id),png);
   assert.equal((await child.sendPhoto(100001,png,'sample.png')).photo[0].file_id,photo.photo[0].file_id);
   assert.equal((await child.sendDocument(100001,bytes,'sample.txt')).document.file_id,id);
   await assert.rejects(root.downloadFile(id),/HTTP 400/);
   await assert.rejects(child.injectDocument(Buffer.alloc(1048577),'large.txt'));
   await assert.rejects(child.injectDocument(bytes,'../bad.txt'));
   assert.equal((await root.messages()).length,0);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('native album SDK preserves order and bot scope',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Album',username:'album_sdk_bot'});
  try{
   const items=[{type:'document',bytes:Buffer.from('first'),filename:'first.txt',caption:'One'},{type:'document',bytes:Buffer.from('second'),filename:'second.txt'}];
   const messages=await child.injectMediaGroup(items);
   assert.equal(messages.length,2);
   assert.equal(messages[0].media_group_id,messages[1].media_group_id);
   assert.equal(messages[0].caption,'One');
   assert.deepEqual(await child.downloadFile(messages[1].document.file_id),Buffer.from('second'));
   const reused=await child.sendMediaGroup(100001,[{type:'document',fileId:messages[0].document.file_id},items[1]]);
   assert.equal(reused.length,2);
   assert.notEqual(reused[0].media_group_id,messages[0].media_group_id);
   await assert.rejects(child.injectMediaGroup([items[0]]));
   await assert.rejects(root.sendMediaGroup(100001,messages.map(m=>({type:'document',fileId:m.document.file_id}))));
   assert.equal((await root.messages()).length,0);
   assert.equal((await child.messages()).length,4);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('incoming group and private URLs have UTF-16 entities on creation and edit',async()=>{
 const s=await Sandbox.start();
 try{
  const owner=(await s.createUser({first_name:'Owner'})).user.id;
  const g=(await s.createGroup('Links','supergroup',owner)).chat.id;
  const text='😀 https://example.com/a?x=1, http://example.org.';
  const entities=[{type:'url',offset:3,length:25},{type:'url',offset:30,length:18}];
  const m=await s.injectGroupMessage(g,owner,text);
  assert.deepEqual(m.entities,entities);
  assert.deepEqual((await s.messages(g))[0].entities,entities);
  const edited=await s.editGroupMessage(g,owner,m.message_id,'/start https://example.com');
  assert.deepEqual(edited.entities,[{type:'bot_command',offset:0,length:6},{type:'url',offset:7,length:19}]);
  assert.deepEqual((await s.sendMessage(text,owner)).entities,entities);
 }finally{await s.stop()}
});

test('group SDK shares history and applies moderation',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Group',username:'group_sdk_bot'});
  try{
   const owner=(await root.createUser({first_name:'Owner'})).user.id;
   const peer=(await root.createUser({first_name:'Peer'})).user.id;
   for(const id of [owner,peer])await child.attachUser(id,root.botId);
   const group=await root.createGroup('SDK Group','supergroup',owner);
   const id=group.chat.id;
   assert.ok(id<0);
   assert.deepEqual(await child.groups(),[]);
   await root.attachGroup(id,child.botId);
   await root.setGroupMember(id,peer,'member');
   await root.setGroupMember(id,child.botId,'administrator',{rights:{can_delete_messages:true,can_restrict_members:true}});
   assert.deepEqual(await root.group(id),await child.group(id));
   await root.setGroupPrivacy(true);
   assert.equal((await root.groupPrivacy()).enabled,true);
   assert.equal((await child.groupPrivacy()).enabled,false);
   const m=await child.injectGroupMessage(id,peer,'original');
   await root.editGroupMessage(id,peer,m.message_id,'edited');
   const answer=await child.botApi('sendMessage',{chat_id:id,text:'answer',reply_parameters:{message_id:m.message_id}});
   assert.equal(answer.reply_to_message.text,'edited');
   assert.deepEqual((await root.messages(id)).map(m=>m.text),['edited','answer']);
   assert.deepEqual(await root.messages(id),await child.messages(id));
   await child.botApi('banChatMember',{chat_id:id,user_id:peer});
   await assert.rejects(root.injectGroupMessage(id,peer,'blocked'),/HTTP 403/);
   await child.botApi('deleteMessages',{chat_id:id,message_ids:[m.message_id,answer.message_id]});
   assert.deepEqual(await root.messages(id),[]);
   await assert.rejects(root.group(100001));
   await assert.rejects(root.group('../users'));
   await assert.rejects(root.setGroupPrivacy('true'));
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('Mini App launch is scoped and signed',async()=>{
 const root=await Sandbox.start();
 try{
  const url='http://127.0.0.1:3000/app';
  await assert.rejects(root.miniAppLaunch(100001,url),/HTTP 403/);
  await root.allowMiniApp(url);
  assert.equal((await root.miniAppAuthorization()).url,url);
  const launch=await root.miniAppLaunch(100001,url,{authDate:1700000000,startParam:'test',platform:'ios',colorScheme:'dark',viewportHeight:640,viewportWidth:390});
  assert.equal(launch.url,url);
  assert.equal(launch.platform,'ios');
  assert.equal(launch.theme_params.bg_color,'#17212b');
  const {createHmac}=require('node:crypto');
  const p=new URLSearchParams(launch.init_data);
  const hash=p.get('hash');p.delete('hash');p.sort();
  const secret=createHmac('sha256','WebAppData').update(root.token).digest();
  assert.equal(hash,createHmac('sha256',secret).update([...p].map(([k,v])=>k+'='+v).join('\n')).digest('hex'));
  assert.equal((await root.miniAppInitData(100001,{authDate:1700000000,startParam:'test'})).init_data,launch.init_data);
  await root.allowMiniApp('');
  await assert.rejects(root.miniAppLaunch(100001,url),/HTTP 403/);
 }finally{await root.stop()}
});

test('WebApp CloudStorage through native runtime and scoped SDK',async()=>{
 const {installWebApp}=await import('../webapp.mjs');
 const root=await Sandbox.start();
 const url='http://127.0.0.1:3000/app';
 try{
  const uid=(await root.createUser({first_name:'Storage User'})).user.id;
  const child=await root.createBot({first_name:'Storage Bot',username:'storage_sdk_bot'});
  try{
   await child.attachUser(uid,root.botId);
   await root.allowMiniApp(url);
   await child.allowMiniApp(url);
   const launch=await root.miniAppLaunch(uid,url);
   const target={location:{href:url}};
   const host=installWebApp(launch,{target,onStorage:op=>root.miniAppStorage(uid,url,op)});
   const storage=target.Telegram.WebApp.CloudStorage;
   const run=(method,...args)=>new Promise((resolve,reject)=>storage[method](...args,(err,value)=>err?reject(Error(err)):resolve(value)));
   assert.equal(await run('setItem','answer','42'),true);
   assert.equal(await run('getItem','answer'),'42');
   assert.deepEqual(await child.miniAppStorage(uid,url,{operation:'get',keys:['answer']}),{});
   assert.deepEqual(await root.miniAppStorage(uid,url,{operation:'get_keys'}),['answer']);
   await root.miniAppStorage(uid,url,{operation:'remove',keys:['answer']});
   assert.deepEqual(await root.miniAppStorage(uid,url,{operation:'get',keys:['answer']}),{});
   assert.equal(await run('getItem','answer'),'');
   await root.allowMiniApp('');
   await assert.rejects(run('getItem','answer'),/CloudStorage operation failed/);
   host.dispose();
   assert.deepEqual(await root.messages(),[]);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('Stars SDK funds, expiry, settlement, refunds and scope',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Payment',username:'payment_sdk_bot'});
  try{
   const uid=(await root.createUser({first_name:'Buyer'})).user.id;
   await child.attachUser(uid,root.botId);
   await root.sendMessage('/start',uid);
   await child.sendMessage('/start',uid);
   assert.equal((await root.setStarsBalance(uid,100)).available,100);
   assert.equal((await child.starsBalance(uid)).balance,0);
   const invoice=await root.sendStarsInvoice(uid,{title:'SDK item',description:'Local',payload:'sdk-order',label:'Item',amount:25});
   const first=await root.checkoutInvoice(uid,invoice.message_id);
   assert.equal((await root.starsBalance(uid)).reserved,25);
   assert.equal((await root.advancePaymentClock(10)).expired_checkouts,1);
   await assert.rejects(root.answerPreCheckout(first.id,true),/HTTP 400/);
   const query=await root.checkoutInvoice(uid,invoice.message_id);
   await root.answerPreCheckout(query.id,true);
   assert.equal((await root.myStarBalance()).amount,25);
   const charge=(await root.messages(uid)).at(-1).successful_payment.telegram_payment_charge_id;
   await assert.rejects(child.refundStarPayment(uid,charge),/HTTP 400/);
   await root.refundStarPayment(uid,charge);
   assert.equal((await root.starsBalance(uid)).balance,100);
   assert.equal((await root.starTransactions()).transactions.length,2);
   assert.equal((await root.starTransactions({offset:1,limit:1})).transactions[0].receiver.user.id,uid);
   assert.ok((await root.paymentClock()).unix_time>0);
   await assert.rejects(root.setStarsBalance(uid,-1));
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('Stars subscriptions SDK cancellation, re-enable and insufficient funds',async()=>{
 const root=await Sandbox.start();
 try{
  const uid=100001, options={title:'Membership',description:'Local',payload:'sdk-monthly',label:'Month',amount:10,subscriptionPeriod:2592000};
  await assert.rejects(root.createStarsInvoiceLink({...options,subscriptionPeriod:1}),/subscription period/i);
  await root.setStarsBalance(uid,25);
  const link=await root.createStarsInvoiceLink(options);
  const {pre_checkout_query:q}=await root.checkoutInvoiceLink(uid,link);
  await root.answerPreCheckout(q.id,true);
  const receipt=(await root.messages(uid)).at(-1).successful_payment;
  assert.equal(receipt.is_first_recurring,true);
  const charge=receipt.telegram_payment_charge_id;
  assert.equal((await root.starSubscription(uid,charge)).auto_renew,true);
  await root.editUserStarSubscription(uid,charge,true);
  await assert.rejects(root.setStarSubscriptionAutoRenew(uid,charge,true),/HTTP 409/);
  await root.editUserStarSubscription(uid,charge,false);
  assert.equal((await root.starSubscription(uid,charge)).auto_renew,false);
  await root.setStarSubscriptionAutoRenew(uid,charge,true);
  assert.equal((await root.advancePaymentClock(2592000)).renewed_subscriptions,1);
  assert.equal((await root.advancePaymentClock(2592000)).ended_subscriptions,1);
  assert.equal((await root.starSubscription(uid,charge)).ended,true);
  assert.equal((await root.starsBalance(uid)).balance,5);
  await assert.rejects(root.setStarSubscriptionAutoRenew(uid,charge,true),/HTTP 409/);
 }finally{await root.stop()}
});

test('scenario SDK report, scope and invalid plan',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Scenario',username:'scenario_sdk_bot'});
  try{
   const plan={version:1,steps:[{op:'send_message',user_id:100001,text:'/start'},{op:'expect_message',user_id:100001,text:'missing'}]};
   const report=await child.runScenario(plan);
   assert.equal(report.passed,false);
   assert.equal(report.steps.length,2);
   assert.equal(report.steps[1].code,'message_not_found');
   assert.deepEqual((await child.messages()).map(m=>m.text),['/start']);
   assert.deepEqual(await root.messages(),[]);
   await assert.rejects(child.runScenario({...plan,version:2}),/HTTP 400/);
   await assert.rejects(child.runScenario({version:1,steps:[{op:'send_message',user_id:100001,text:'never'},{op:'unknown'}]}),/HTTP 400/);
   assert.equal((await child.messages()).length,1);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('snapshot SDK restores scenario baseline, queues and balances',async()=>{
 const root=await Sandbox.start();
 try{
  const uid=100001;
  await root.setStarsBalance(uid,80);
  const info=await root.createSnapshot('baseline');
  assert.equal(info.name,'baseline');assert.ok(info.bytes>0);
  assert.deepEqual(await root.listSnapshots(),[info]);
  const plan={version:1,steps:[{op:'send_message',user_id:uid,text:'/start'},{op:'expect_message',user_id:uid,text:'missing'}]};
  async function replay(){
   const report=await root.runScenario(plan);
   const updates=await root.botApi('getUpdates');
   assert.equal(updates.length,1);
   assert.equal(updates[0].message.text,'/start');
   await root.botApi('getUpdates',{offset:updates[0].update_id+1});
   await root.setStarsBalance(uid,10);
   return {report,updateId:updates[0].update_id,messageId:updates[0].message.message_id};
  }
  const first=await replay();
  assert.equal(await root.restoreSnapshot('baseline'),true);
  assert.deepEqual(await root.messages(),[]);
  assert.deepEqual(await root.botApi('getUpdates'),[]);
  assert.equal((await root.starsBalance(uid)).balance,80);
  assert.deepEqual(await replay(),first);
  await assert.rejects(root.createSnapshot('../bad'),/HTTP 400/);
  await assert.rejects(root.createSnapshot('baseline'),/HTTP 409/);
  assert.equal(await root.deleteSnapshot('baseline'),true);
  assert.deepEqual(await root.listSnapshots(),[]);
  await assert.rejects(root.restoreSnapshot('baseline'),/HTTP 404/);
  const child=await root.createBot({first_name:'Snapshot',username:'snapshot_sdk_bot'});
  try{await assert.rejects(child.listSnapshots(),/HTTP 404/);await root.createSnapshot('multi');await child.sendMessage('child later');await root.restoreSnapshot('multi');assert.deepEqual(await child.messages(),[])}finally{await child.stop()}
 }finally{await root.stop()}
});

test('scenario JSON import/export is validated and does not execute',async()=>{
 const root=await Sandbox.start();
 try{
  const plan={version:1,steps:[{op:'send_message',user_id:100001,text:'Привет 👋'},{op:'expect_message',user_id:100001,text:'missing',timeout_ms:0}]};
  assert.deepEqual(await root.validateScenario(plan),plan);
  const json=await root.exportScenario(plan);
  assert.deepEqual(JSON.parse(json),plan);
  assert.deepEqual(await root.importScenario(json),plan);
  assert.deepEqual(await root.messages(),[]);
  for(const bad of ['{','{"version":2,"steps":[]}',json+'{}',' '.repeat(65537)+json])await assert.rejects(root.importScenario(bad),/HTTP 400|scenario document/i);
  await assert.rejects(root.exportScenario({...plan,steps:[{op:'fetch',url:'https://example.com'}]}),/HTTP 400/);
  const report=await root.runScenario(await root.importScenario(json));
  assert.equal(report.passed,false);assert.equal((await root.messages())[0].text,'Привет 👋');
 }finally{await root.stop()}
});

test('fault SDK rate limits, scope and clear',async()=>{
 const root=await Sandbox.start();
 try{
  const child=await root.createBot({first_name:'Fault',username:'fault_sdk_bot'});
  try{
   const rule={method:'sendMessage',kind:'rate_limit',count:2,retry_after:1};
   assert.deepEqual(await child.setFault(rule),rule);
   assert.deepEqual(await child.listFaults(),[rule]);
   assert.deepEqual(await root.listFaults(),[]);
   await assert.rejects(child.botApi('sendMessage',{chat_id:100001,text:'limited'}),e=>e.status===429&&e.retryAfter===1);
   assert.equal((await child.listFaults())[0].count,1);
   assert.deepEqual(await child.messages(),[]);
   await root.botApi('sendMessage',{chat_id:100001,text:'root ok'});
   assert.equal(await child.clearFaults(),true);
   await child.botApi('sendMessage',{chat_id:100001,text:'child ok'});
   assert.deepEqual(await child.listFaults(),[]);
   await assert.rejects(child.setFault({...rule,retry_after:0}),/HTTP 400/);
  }finally{await child.stop()}
 }finally{await root.stop()}
});

test('SDK rejects ambiguous local configuration before I/O',()=>{
 const good={protocol_version:1,api_root:'http://127.0.0.1:7777',bot_token:'123456:'+'a'.repeat(48),control_key:'local-test'};
 assert.doesNotThrow(()=>new Sandbox(good));
 for(const bad of [{api_root:good.api_root+'\n'},{bot_token:good.bot_token+'\n'},{control_key:'has space'},{control_key:'line\r\nbreak'},{control_key:'nonascii-é'},{control_key:'\x7f'}]){
  assert.throws(()=>new Sandbox({...good,...bad}),/Invalid local sandbox configuration/);
 }
});
