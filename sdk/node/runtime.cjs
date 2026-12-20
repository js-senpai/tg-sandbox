'use strict';
// Local HTTP engine. All state changes are synchronous between awaits.
const http=require('node:http');
const {randomBytes,timingSafeEqual}=require('node:crypto');
const fs=require('node:fs');
const path=require('node:path');
const {DatabaseSync}=require('node:sqlite');
const {TextDecoder}=require('node:util');
const {format}=require('./formatting.cjs');
const clone=x=>structuredClone(x);
const secret=()=>randomBytes(24).toString('hex');
function validCredentials(credentials,states){
 if(!credentials||typeof credentials!=='object'||Array.isArray(credentials))return false;
 const ids=new Set(Object.keys(states).map(String));
 return Object.keys(credentials).length<=ids.size&&Object.entries(credentials).every(([id,token])=>ids.has(id)&&typeof token==='string'&&new RegExp('^'+id+':[a-f0-9]{48}$').test(token));
}
class Failure extends Error {
 constructor(status,message,extra){super(message);this.status=status;this.extra=extra}
}
const fail=(status,message,extra)=>{throw new Failure(status,message,extra)};
const bad=message=>fail(400,'Bad Request: '+message);
const textOK=t=>typeof t==='string'&&t.trim()!==''&&Array.from(t).length<=4096;
const nameOK=t=>typeof t==='string'&&t.trim()!==''&&Array.from(t).length<=64;
const idOK=n=>Number.isSafeInteger(n)&&n>0;
const faultMethods=new Set(('getMe getUpdates getWebhookInfo setWebhook deleteWebhook sendMessage editMessageText editMessageReplyMarkup deleteMessage deleteMessages answerCallbackQuery sendDocument sendPhoto sendVideo sendAudio sendVoice sendAnimation sendVideoNote sendSticker sendMediaGroup sendPoll stopPoll setMessageReaction answerInlineQuery editMessageCaption getFile getChat getChatMember getChatMemberCount getChatAdministrators banChatMember unbanChatMember restrictChatMember promoteChatMember setChatPermissions setChatTitle setChatDescription leaveChat getBusinessConnection readBusinessMessage deleteBusinessMessages setMyName getMyName setMyDescription getMyDescription setMyShortDescription getMyShortDescription setMyCommands getMyCommands deleteMyCommands createInvoiceLink sendInvoice answerPreCheckoutQuery getMyStarBalance refundStarPayment getStarTransactions editUserStarSubscription').split(' '));
for(const method of ['sendChatAction','sendLocation','sendContact','sendVenue','forwardMessage','copyMessage','forwardMessages','copyMessages'])faultMethods.add(method);
const canonicalMethod=new Map([...faultMethods].map(method=>[method.toLowerCase(),method]));
const tokenEqual=(a,b)=>typeof a==='string'&&typeof b==='string'&&Buffer.byteLength(a)===Buffer.byteLength(b)&&timingSafeEqual(Buffer.from(a),Buffer.from(b));
function validLocalUrl(raw){
 if(typeof raw!=='string'||raw.length>2048||!/^http:\/\/127\.0\.0\.1:[1-9][0-9]{0,4}\/[A-Za-z0-9._/-]*$/.test(raw))return false;
 try{const u=new URL(raw);return +u.port>0&&+u.port<=65535&&!raw.split('/').some(p=>p==='.'||p==='..')}catch{return false}
}
const userChat=u=>({id:u.id,type:'private',first_name:u.first_name,...(u.username?{username:u.username}:{})});
function textEntities(txt,commands=false){
 const entities=[];
 const command=commands&&txt.match(/^(\/[A-Za-z0-9_]{1,32}(?:@[A-Za-z0-9_]{1,32})?)(?:\s|$)/);
 if(command)entities.push({type:'bot_command',offset:0,length:command[1].length});
 for(const match of txt.matchAll(/(?<![\p{L}\p{N}_])https?:\/\/[^\s<>"\x00-\x1f]+/giu)){
  let url=match[0];
  while(url){
   const last=url.at(-1),open={')':'(',']':'[','}':'{'}[last];
   if('.,!?;:'.includes(last)||open&&url.split(last).length>url.split(open).length)url=url.slice(0,-1);
   else break;
  }
  try{if(/^https?:\/\/[^/\\?#]+/i.test(url)&&!url.includes('\\')&&!new URL(url).hostname.startsWith('.')&&new URL(url).hostname)entities.push({type:'url',offset:match.index,length:url.length})}catch{}
 }
 return entities;
}
function updateEntities(m,txt,commands=false){
 const entities=textEntities(txt,commands);
 if(entities.length)m.entities=entities;
 else delete m.entities;
}
function formatted(q,key='text'){
 const field=key==='caption'?'caption_entities':'entities';
 try{
  const result=format(q[key]??(key==='caption'?'':undefined),q.parse_mode,q[field]);
  if(key==='text'&&!textOK(result.text)||key==='caption'&&Array.from(result.text).length>1024)bad('invalid formatted text');
  return {...result,entities:result.entities??textEntities(result.text)};
 }catch{bad('invalid message entities or parse mode')}
}
function applyFormatted(m,result,key='text'){
 const field=key==='caption'?'caption_entities':'entities';
 m[key]=result.text;
 if(result.entities.length)m[field]=result.entities;
 else delete m[field];
}
function partition(id,name='Sandbox Bot',username='sandbox_fixture_bot'){
 return {bot:{id,is_bot:true,first_name:name,username},accounts:{100001:{user:{id:100001,is_bot:false,first_name:'Test User'},started:true,blocked:false}},nextUser:100001,nextMessage:0,nextUpdate:0,nextCallback:0,messages:[],updates:[],callbacks:[],keyboards:{},commands:{},profile:{},faults:{},snapshots:{},groups:{},nextGroup:0,messageUpdates:true,callbackUpdates:true,allowed:{},business:{},payments:null,miniAppStorage:{},miniAppAllowed:'',webhookAllowed:'',webhook:null};
}
function createEngine({databasePath,port=0}={}){
 let states={123456:partition(123456)},db=null,revision=0,closed=false;
 const tokens={},key=secret(), transient={},traces={};
 if(databasePath!==undefined){
  if(typeof databasePath!=='string'||!databasePath)throw Error('Invalid database path');
  const filename=path.resolve(databasePath);
  function privateFile(file){
   let stat;try{stat=fs.lstatSync(file)}catch(e){if(e.code==='ENOENT')return;throw e}
   if(!stat.isFile()||process.platform!=='win32'&&(stat.mode&0o077))throw Error('Database and sidecars must be private regular files');
   return stat;
  }
  for(const suffix of ['-journal','-wal','-shm'])privateFile(filename+suffix);
  const before=privateFile(filename);
  const fd=fs.openSync(filename,before?fs.constants.O_RDWR|(fs.constants.O_NOFOLLOW??0):fs.constants.O_RDWR|fs.constants.O_CREAT|fs.constants.O_EXCL,0o600);
  try{
   const opened=fs.fstatSync(fd),after=privateFile(filename);
   if(!after||opened.dev!==after.dev||opened.ino!==after.ino||before&&(before.dev!==opened.dev||before.ino!==opened.ino))throw Error('Database changed during open');
   if(opened.size){
    const header=Buffer.alloc(100),length=fs.readSync(fd,header,0,100,0);
    if(length<100||header.subarray(0,16).toString('binary')!=='SQLite format 3\0'||header[18]!==1||header[19]!==1)
     throw Error('Unsupported database format');
   }
  }finally{fs.closeSync(fd)}
  // Inspect existing databases read only before changing journal mode or DDL.
  // Go stores use schema_version and a BLOB payload and cannot be opened here.
  if(before){
   const inspect=new DatabaseSync(filename,{readOnly:true});
   try{
    const objects=inspect.prepare("SELECT type,name FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%'").all();
    if(objects.length){
     if(objects.length!==1||objects[0].type!=='table'||objects[0].name!=='sandbox_state')throw Error('Unsupported database format');
     let row;try{row=inspect.prepare("SELECT version,revision,typeof(payload) AS payload_type,payload FROM sandbox_state WHERE id=1 AND length(CAST(payload AS BLOB))<=67108864").get()}
     catch{throw Error('Unsupported database format')}
     if(!row||row.version!==1||row.revision<0||row.payload_type!=='text')throw Error('Unsupported database format');
     let payload;try{payload=JSON.parse(row.payload)}catch{throw Error('Unsupported database format')}
     const credentials=payload?._credentials??{};
     const state=payload&&typeof payload==='object'?Object.fromEntries(Object.entries(payload).filter(([k])=>k!=='_credentials')):null;
     if(!state||!state[123456]||Object.keys(state).length>32||!validCredentials(credentials,state))throw Error('Unsupported database format');
    }
   }finally{inspect.close()}
   const after=privateFile(filename);
   if(!after||after.dev!==before.dev||after.ino!==before.ino)throw Error('Database changed during open');
  }
  db=new DatabaseSync(filename);
  try{
   db.exec('PRAGMA journal_mode=DELETE; CREATE TABLE IF NOT EXISTS sandbox_state (id INTEGER PRIMARY KEY CHECK(id=1), version INTEGER NOT NULL, revision INTEGER NOT NULL, payload TEXT NOT NULL)');
   const row=db.prepare('SELECT version,revision,payload FROM sandbox_state WHERE id=1').get();
   if(row){if(row.version!==1||row.revision<0||Buffer.byteLength(row.payload)>67108864)throw Error('Unsupported database version');const payload=JSON.parse(row.payload);if(!payload||typeof payload!=='object'||Array.isArray(payload))throw Error('Invalid database state');const credentials=payload._credentials??{};states=Object.fromEntries(Object.entries(payload).filter(([k])=>k!=='_credentials'));if(!states[123456]||Object.keys(states).length>32||!validCredentials(credentials,states))throw Error('Invalid database state');Object.assign(tokens,credentials);revision=row.revision;}
   else db.prepare('INSERT INTO sandbox_state VALUES(1,1,0,?)').run(JSON.stringify(states));
  }catch(e){db.close();throw e}
 }
 function persist(){
  if(!db)return;
  const durable=clone(states);
  for(const p of Object.values(durable)){p.webhook=null;p.webhookAllowed='';p.miniAppAllowed='';p.faults={};p.snapshots={}}
  durable._credentials=clone(tokens);
  const r=db.prepare('UPDATE sandbox_state SET payload=?, revision=revision+1 WHERE id=1 AND revision=?').run(JSON.stringify(durable),revision);
  if(r.changes!==1)throw Error('Stale database revision');
  revision++;
 }
 function tokenFor(id){if(!tokens[id]){tokens[id]=id+':'+secret();persist()}return tokens[id]}
 function bot(p,language=''){return {...p.bot,first_name:p.profile['name:'+language]??p.profile['name:']??p.bot.first_name}}
 function enqueue(p,kind,m){
  if(kind==='message'&&!p.messageUpdates||kind==='callback_query'&&!p.callbackUpdates||p.allowed[kind]===false)return;
  if(p.updates.length>=10000)fail(429,'Sandbox capacity reached');
  p.updates.push({update_id:++p.nextUpdate,[kind]:clone(m)});
  const wakes=transient[p.bot.id]?.wakes||[];for(const wake of wakes)wake();
  if(p.webhook)queueMicrotask(()=>deliver(p.bot.id));
 }
 const updateKinds=['message','callback_query','business_connection','business_message','edited_business_message','deleted_business_messages','chat_member','my_chat_member','edited_message','channel_post','edited_channel_post','pre_checkout_query','poll','poll_answer','inline_query','message_reaction','message_reaction_count'];
 function setAllowed(p,value){
  let kinds=value;if(typeof kinds==='string'){try{kinds=JSON.parse(kinds)}catch{bad('invalid allowed_updates')}}
  if(!Array.isArray(kinds)||kinds.some(k=>typeof k!=='string'||!k))bad('invalid allowed_updates');
  p.allowed=Object.fromEntries(updateKinds.map(k=>[k,kinds.length===0?!['chat_member','message_reaction','message_reaction_count'].includes(k):kinds.includes(k)]));
  p.messageUpdates=p.allowed.message;p.callbackUpdates=p.allowed.callback_query;
 }
 function message(p,from,chat,txt){
  if(p.messages.length>=10000)fail(429,'Sandbox capacity reached');
  const m={message_id:++p.nextMessage,from:clone(from),chat:clone(chat),date:Math.floor(Date.now()/1000)};
  if(txt!==undefined)m.text=txt;
  if(txt)updateEntities(m,txt,!from.is_bot);
  p.messages.push(m);return m;
 }
 function account(p,id=100001){if(!idOK(id)||!Object.hasOwn(p.accounts,id))bad('user not found');return p.accounts[id]}
 function markup(v){
  if(typeof v==='string'){try{v=JSON.parse(v)}catch{bad('invalid reply_markup')}}
  if(!v||typeof v!=='object'||Array.isArray(v))bad('invalid reply_markup');
  if(Object.keys(v).length===1&&v.remove_keyboard===true)return {remove:true};
  if(Array.isArray(v.inline_keyboard)&&Object.keys(v).length===1){
   if(!v.inline_keyboard.length||v.inline_keyboard.length>100)bad('invalid reply_markup');
   let count=0;for(const row of v.inline_keyboard){if(!Array.isArray(row)||!row.length||row.length>8)bad('invalid reply_markup');for(const b of row){if(!b||Object.keys(b).length!==2||!nameOK(b.text)||typeof b.callback_data!=='string'||!Buffer.byteLength(b.callback_data)||Buffer.byteLength(b.callback_data)>64||++count>100)bad('invalid reply_markup')}}
   return {inline:clone(v)};
  }
  if(Array.isArray(v.keyboard)&&Object.keys(v).every(k=>['keyboard','one_time_keyboard','resize_keyboard'].includes(k))){
   let count=0;const rows=v.keyboard.map(row=>{if(!Array.isArray(row)||!row.length||row.length>8)bad('invalid reply_markup');return row.map(c=>{const t=typeof c==='string'?c:c?.text;if(typeof t!=='string'||!t.trim()||Array.from(t).length>256||++count>100)bad('invalid reply_markup');return t})});
   if(!rows.length||rows.length>100)bad('invalid reply_markup');
   return {keyboard:{keyboard:rows,one_time_keyboard:!!v.one_time_keyboard,resize_keyboard:!!v.resize_keyboard,hidden:false}};
  }
  bad('invalid reply_markup');
 }
 function bodyJSON(buf){
  try{
   if(buf.length>65536)throw 0;
   const raw=new TextDecoder('utf-8',{fatal:true}).decode(buf);
   const value=JSON.parse(raw);if(!value||typeof value!=='object'||Array.isArray(value))throw 0;
   let i=0;const ws=()=>{while(/\s/.test(raw[i]??'')&&i<raw.length)i++};
   function string(){const start=i++;while(i<raw.length){if(raw[i]==='\\'){i+=2;continue}if(raw[i++]==='"')return JSON.parse(raw.slice(start,i))}throw 0}
   function scan(depth){
    ws();const c=raw[i];
    if(c==='"'){string();return}
    if(c==='{'||c==='['){
     if(depth>=32)throw 0;i++;ws();const end=c==='{'?'}':']',keys=new Set();
     if(raw[i]===end){i++;return}
     for(;;){
      if(c==='{'){ws();if(raw[i]!=='"')throw 0;const k=string().toUpperCase();if(keys.has(k))throw 0;keys.add(k);ws();if(raw[i++]!==':')throw 0}
      scan(depth+1);ws();if(raw[i]===end){i++;return}if(raw[i++]!==',')throw 0;
     }
    }
    const start=i;while(i<raw.length&&!/[\s,\]}]/.test(raw[i]))i++;if(start===i)throw 0;
   }
   scan(0);ws();if(i!==raw.length)throw 0;return value;
  }catch{bad('invalid parameters')}
 }
 async function read(req,url){
  if(req.method==='GET'||(req.headers['content-type']||'').startsWith('application/x-www-form-urlencoded')){
   const chunks=[];let size=0;for await(const c of req){size+=c.length;if(size>65536)bad('invalid parameters');chunks.push(c)}
   let raw;try{raw=new TextDecoder('utf-8',{fatal:true}).decode(Buffer.concat(chunks))}catch{bad('invalid parameters')}
   const encoded=url.search.slice(1)+(raw?(url.search?'&':'')+raw:'');
   try{for(const part of encoded.split('&'))decodeURIComponent(part.replace(/\+/g,' '))}catch{bad('invalid parameters')}
   const query=new URLSearchParams(encoded);const out={};
   for(const [k,v] of query){if(Object.hasOwn(out,k)||['_files','__proto__','constructor','prototype'].includes(k))bad('invalid parameters');out[k]=v}return out;
  }
  const chunks=[];let size=0;for await(const c of req){size+=c.length;if(size>12*1024*1024)fail(413,'Sandbox document exceeds size limit');chunks.push(c)}
  if((req.headers['content-type']||'').startsWith('multipart/form-data')){
   try{return require('./multipart.cjs').parseMultipart(Buffer.concat(chunks),req.headers['content-type'])}
   catch(e){if(e.code==='MEDIA_TOO_LARGE')fail(413,'Sandbox document exceeds size limit');bad('invalid document upload')}
  }
  const value=size?bodyJSON(Buffer.concat(chunks)):{};if(Object.hasOwn(value,'_files'))bad('invalid parameters');return value;
 }
 const number=(v,def=0)=>v===undefined?def:typeof v==='number'&&Number.isSafeInteger(v)?v:typeof v==='string'&&/^-?\d+$/.test(v)&&Number.isSafeInteger(Number(v))?Number(v):NaN;
 const boolValue=v=>v===true||v==='true'||v==='1'?true:v===false||v==='false'||v==='0'?false:undefined;
 function only(o,keys){return Object.keys(o).every(k=>keys.includes(k))}
 function validateBotShape(method,q){
  const id=k=>number(q[k]), present=k=>Object.hasOwn(q,k);
  const invalid=message=>bad(message);
  if(method==='setWebhook'&&!present('url'))invalid('invalid or unsupported local webhook configuration');
  if(['editMessageText','editMessageReplyMarkup','deleteMessage','editMessageCaption'].includes(method)&&
     !(method==='editMessageText'&&present('business_connection_id'))&&
     (!Number.isSafeInteger(id('chat_id'))||id('chat_id')===0||!(id('message_id')>=1)))invalid('invalid chat or message');
  if(method==='deleteMessages'&&Object.keys(q).length!==2)invalid('invalid deletion parameters');
  if(method==='answerCallbackQuery'&&!q.callback_query_id)invalid('invalid or unsupported callback answer');
  if(['sendDocument','sendPhoto','sendVideo','sendAudio','sendVoice','sendAnimation','sendVideoNote','sendSticker','sendMediaGroup'].includes(method)&&!(id('chat_id')>=1))invalid('invalid chat');
  if(method==='getFile'&&Object.keys(q).length!==1)invalid('invalid file parameters');
  if(['getChat','getChatMember','getChatMemberCount','getChatAdministrators'].includes(method)&&
     (!Number.isSafeInteger(id('chat_id'))||id('chat_id')===0||Object.keys(q).length!==(method==='getChatMember'?2:1)))invalid('invalid chat parameters');
  if(['banChatMember','unbanChatMember','restrictChatMember','promoteChatMember','setChatPermissions'].includes(method)&&
     (!(id('chat_id')<0)||method!=='setChatPermissions'&&!(id('user_id')>=1)))invalid('invalid chat or user');
  if(['setChatTitle','setChatDescription','leaveChat'].includes(method)&&!(id('chat_id')<0))invalid('invalid group or channel ID');
  if(method==='getBusinessConnection'&&Object.keys(q).length!==1)invalid('invalid business connection parameters');
  if(method==='readBusinessMessage'&&(!q.business_connection_id||!(id('chat_id')>=1)||!(id('message_id')>=1)||Object.keys(q).length!==3))invalid('invalid read parameters');
  if(method==='deleteBusinessMessages'&&Object.keys(q).length!==2)invalid('invalid business delete parameters');
  if(method==='setMyCommands'&&!present('commands'))invalid('invalid or unsupported bot commands');
  if(method==='createInvoiceLink'&&['title','description','payload','currency','prices'].some(k=>!present(k)))invalid('invalid Stars invoice link');
  if(method==='answerPreCheckoutQuery'&&(!q.pre_checkout_query_id||!present('ok')))invalid('invalid checkout answer');
  if(method==='refundStarPayment'&&(!(id('user_id')>=1)||!q.telegram_payment_charge_id||Object.keys(q).length!==2))invalid('invalid refund parameters');
  if(method==='editUserStarSubscription'&&(!(id('user_id')>=1)||!q.telegram_payment_charge_id||!present('is_canceled')||Object.keys(q).length!==3))invalid('invalid subscription parameters');
 }
 function botCall(p,method,q){
  validateBotShape(method,q);
  if(['sendPoll','stopPoll','setMessageReaction','answerInlineQuery'].includes(method))return interactions.bot(p,method,q);
  if(['sendChatAction','sendLocation','sendContact','sendVenue','forwardMessage','copyMessage','forwardMessages','copyMessages'].includes(method))return extraMessages.send(p,method,q);
  const social=extensions.socialBot(p,method,q);if(social!==undefined)return social;
  switch(method){
   case 'getMe':return {...bot(p),can_join_groups:true,can_connect_to_business:!!p.business?.eligible,
    can_read_all_group_messages:!p.groupPrivacy,supports_guest_queries:false,supports_inline_queries:false,
    needs_inline_query_location:false,has_main_web_app:false,has_topics_enabled:false,
    allows_users_to_create_topics:false,has_topic_sidebar:false,can_manage_bots:false,supports_join_request_queries:false};
   case 'sendMessage':{
    if(!only(q,['chat_id','text','reply_markup','reply_parameters','reply_to_message_id','allow_sending_without_reply','business_connection_id','parse_mode','entities']))bad('unsupported sendMessage parameter');
    const id=number(q.chat_id),result=formatted(q);if(!Number.isSafeInteger(id))bad('invalid chat or text');
    if(!idOK(id)||!Object.hasOwn(p.accounts,id))bad('chat not found');
    const a=account(p,id);if(!a.started||a.blocked)fail(403,'Forbidden: bot cannot send to this user');
    const mark=q.reply_markup===undefined?{}:markup(q.reply_markup);
    let rp=q.reply_parameters;if(typeof rp==='string'){try{rp=JSON.parse(rp)}catch{bad('invalid reply parameters')}}
    if(rp!==undefined&&(q.reply_to_message_id!==undefined||q.allow_sending_without_reply!==undefined||!rp||!only(rp,['message_id','allow_sending_without_reply'])))bad('invalid or unsupported reply parameters');
    const replyId=number(rp?.message_id??q.reply_to_message_id);if(!Number.isSafeInteger(replyId)||replyId<0)bad('invalid or unsupported reply parameters');
    const reply=replyId?p.messages.find(m=>m.message_id===replyId&&m.chat.id===id):undefined;
    if(replyId&&!reply&&!(rp?.allow_sending_without_reply??q.allow_sending_without_reply))bad('message to reply not found');
    const m=message(p,bot(p),userChat(a.user),result.text);applyFormatted(m,result);if(mark.inline)m.reply_markup=mark.inline;if(reply){m.reply_to_message=clone(reply);delete m.reply_to_message.reply_to_message}
    if(mark.keyboard)p.keyboards[id]=mark.keyboard;if(mark.remove)delete p.keyboards[id];return m;
   }
   case 'editMessageText':case 'editMessageReplyMarkup':case 'deleteMessage':{
    const id=number(q.chat_id),mid=number(q.message_id),idx=p.messages.findIndex(m=>m.chat.id===id&&m.message_id===mid);
    if(idx<0)bad('message not found');const m=p.messages[idx];
    if(method==='deleteMessage'){if(Date.now()/1000-m.date>=172800)bad('message cannot be deleted');p.messages.splice(idx,1);return true}
    if(!m.from.is_bot||m.from.id!==p.bot.id)bad('message cannot be edited');
    const result=method==='editMessageText'?formatted(q):undefined;
    const mark=q.reply_markup===undefined?{}:markup(q.reply_markup);
    if(method==='editMessageText'&&m.text===result.text&&JSON.stringify(m.entities??[])===JSON.stringify(result.entities)&&JSON.stringify(m.reply_markup)===JSON.stringify(mark.inline))bad('message is not modified');
    const n=clone(m);if(result)applyFormatted(n,result)
    if(mark.inline)n.reply_markup=mark.inline;else delete n.reply_markup;n.edit_date=Math.floor(Date.now()/1000);p.messages[idx]=n;return n;
   }
   case 'answerCallbackQuery':{
    const cb=p.callbacks.find(c=>c.id===q.callback_query_id);if(!cb)bad('callback query not found');
    if(q.text!==undefined&&(typeof q.text!=='string'||Array.from(q.text).length>200))bad('invalid callback answer text');
    cb.answered=true;cb.show_alert=q.show_alert===true;if(q.text)cb.text=q.text;return true;
   }
   case 'getWebhookInfo':return {url:p.webhook?.url||'',has_custom_certificate:false,pending_update_count:p.updates.length,...(p.webhook?{max_connections:1,ip_address:'127.0.0.1'}:{}),...(p.webhook?.error?{last_error_message:p.webhook.error,last_error_date:p.webhook.errorDate}:{}),allowed_updates:updateKinds.filter(k=>p.allowed[k]??!['chat_member','message_reaction','message_reaction_count'].includes(k))};
   case 'deleteWebhook':if(transient[p.bot.id]?.inFlight)fail(409,'Conflict: webhook delivery active');p.webhook=null;if(q.drop_pending_updates===true)p.updates=[];return true;
   case 'setWebhook':
    if(!only(q,['url','secret_token','drop_pending_updates','allowed_updates','max_connections']))bad('unsupported webhook parameter');
    if(q.url===''){if(transient[p.bot.id]?.inFlight)fail(409,'Conflict: webhook delivery active');if(!only(q,['url','drop_pending_updates']))bad('unsupported empty webhook parameters');p.webhook=null;if(q.drop_pending_updates===true)p.updates=[];return true}
    if(!validLocalUrl(q.url)||q.max_connections!==undefined&&number(q.max_connections)!==1||q.secret_token!==undefined&&!/^[A-Za-z0-9_-]{1,256}$/.test(q.secret_token))bad('invalid webhook parameters');
    if(q.url!==p.webhookAllowed)fail(403,'Forbidden: webhook destination is not authorized');
    if(transient[p.bot.id]?.polling||transient[p.bot.id]?.inFlight)fail(409,'Conflict: polling or webhook delivery active');
    if(q.allowed_updates!==undefined)setAllowed(p,q.allowed_updates);
    p.webhook={url:q.url,secret:q.secret_token??''};if(q.drop_pending_updates===true)p.updates=[];
    queueMicrotask(()=>deliver(p.bot.id));return true;
   default:return extendedBot(p,method,q);
  }
 }
 function extendedBot(p,method,q){return extensions.bot(p,method,q)}
 function control(p,route,q,method){
  if(['polls/votes','inline-queries','reactions'].includes(route))return interactions.control(p,route,q,method);
  switch(route){
   case 'messages':
    if(method==='GET'){const id=q.chat_id===undefined?0:number(q.chat_id);if(id>0&&!p.accounts[id]||id<0&&!p.groups[id])bad('chat not found');return clone(p.messages.filter(m=>!id||m.chat.id===id))}
    if(!textOK(q.text))bad('invalid text');
    {const a=account(p,q.user_id);if(a.blocked)fail(403,'Forbidden: virtual user has blocked bot');a.started=true;const m=message(p,a.user,userChat(a.user),q.text);enqueue(p,'message',m);return m}
   case 'users':
    if(method==='GET')return Object.values(p.accounts).sort((a,b)=>a.user.id-b.user.id);
    if(!nameOK(q.first_name)||q.username&&!/^[A-Za-z0-9_]{5,32}$/.test(q.username)||q.language_code&&!/^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$/.test(q.language_code))bad('invalid virtual user profile');
    if(Object.keys(p.accounts).length>=1000)fail(429,'Sandbox capacity reached');
    {const id=Math.max(...Object.values(states).map(x=>x.nextUser))+1;p.nextUser=id;const u={id,is_bot:false,first_name:q.first_name,...(q.username?{username:q.username}:{}),...(q.language_code?{language_code:q.language_code}:{}),...(q.is_premium?{is_premium:true}:{})};return p.accounts[id]={user:u,started:false,blocked:false,shared_identity:true}}
   case 'callbacks':
    if(method==='GET')return p.callbacks;
    {const m=p.messages.find(m=>m.message_id===q.message_id),b=m?.reply_markup?.inline_keyboard?.[q.row]?.[q.column];
    if(!b||!Number.isInteger(q.row)||!Number.isInteger(q.column)||!m.from.is_bot)bad('button not found');
    const a=account(p,m.chat.id);if(!a.started||a.blocked)fail(403,'Forbidden: virtual user cannot interact with bot');
    const id='callback-'+(++p.nextCallback),result={id,from:a.user,message:clone(m),chat_instance:'sandbox-private-'+m.chat.id,data:b.callback_data};
    p.callbacks.push({id,answered:false,show_alert:false});enqueue(p,'callback_query',result);return result}
   case 'keyboards':
    {const id=number(q.chat_id);const a=account(p,id);if(method==='GET')return p.keyboards[id]??null;
    const k=p.keyboards[id],txt=k?.keyboard?.[q.row]?.[q.column];if(!txt)bad('button not found');if(!a.started||a.blocked)fail(403,'Forbidden: virtual user cannot interact with bot');
    const m=message(p,a.user,userChat(a.user),txt);if(k.one_time_keyboard)k.hidden=!k.hidden;enqueue(p,'message',m);return m}
   case 'faults':
    if(method==='GET')return Object.values(p.faults).sort((a,b)=>a.method.localeCompare(b.method));
    if(q.clear===true){p.faults={};return true}
    if(!faultMethods.has(q.method)||!idOK(q.count)||q.count>100||!['error','delay','rate_limit'].includes(q.kind))bad('invalid fault rule');
    const keys={error:['method','kind','count','status'],delay:['method','kind','count','delay_ms'],rate_limit:['method','kind','count','retry_after']}[q.kind];
    if(!only(q,keys))bad('invalid fault rule');
    if(q.kind==='error'&&![500,503].includes(q.status)||q.kind==='delay'&&(!idOK(q.delay_ms)||q.delay_ms>2000)||q.kind==='rate_limit'&&(!idOK(q.retry_after)||q.retry_after>60))bad('invalid fault rule');
    if(p.faults[q.method])fail(409,'Conflict: fault rule already exists');return p.faults[q.method]=clone(q);
   case 'webhook/allow':
    if(method==='GET')return {url:p.webhookAllowed};
    {if(q.url!==''&&!validLocalUrl(q.url))bad('invalid webhook URL');
     if(p.webhook&&p.webhookAllowed!==q.url)fail(409,'Conflict: delete webhook before changing authorization');
     p.webhookAllowed=q.url;return {url:q.url}}
   default:return extendedControl(p,route,q,method);
  }
 }
 function extendedControl(p,route,q,method){
  const match=route.match(/^users\/(\d+)\/(settings|attach)$/);
  if(match){
   const id=Number(match[1]);if(method!=='POST')fail(405,'Method not allowed');
   if(match[2]==='attach'){
    const src=states[q.source_bot_id]?.accounts[id];if(!src||p.accounts[id]||id===100001)bad('invalid shared user');
    src.shared_identity=true;
    extensions.shareBusinessOwner(states[q.source_bot_id],p,id);
    return p.accounts[id]={user:clone(src.user),started:false,blocked:false,shared_identity:true};
   }
   const a=account(p,id);
   if(typeof q.blocked!=='boolean'&&typeof q.is_premium!=='boolean')bad('invalid account settings');
   if(typeof q.blocked==='boolean')a.blocked=q.blocked;
   if(typeof q.is_premium==='boolean'){
    for(const state of Object.values(states)){const member=state.accounts[id];if(member&&(state===p||a.shared_identity&&member.shared_identity)){const u=member.user;if(q.is_premium)u.is_premium=true;else delete u.is_premium}}
   }
   return a;
  }
  return extensions.control(p,route,q,method);
 }
 function scoped(id,route,q,method){return control(states[id],route,q,method)}
 function deliver(id){
  const p=states[id],t=transient[id]??={wakes:new Set()};
  if(closed||!p?.webhook||t.inFlight||t.retry||!p.updates.length)return;
  const run=p.webhook,u=new URL(run.url),data=Buffer.from(JSON.stringify(p.updates[0]));
  t.inFlight=true;
  const done=problem=>{
   t.inFlight=false;t.request=null;
   const current=states[id];if(!current||current.webhook!==run||closed)return;
   if(problem){run.error=problem;run.errorDate=Math.floor(Date.now()/1000);t.delay=Math.min((t.delay||125)*2,5000);t.retry=setTimeout(()=>{t.retry=null;deliver(id)},t.delay);t.retry.unref();return}
   const before=clone(current.updates);current.updates.shift();
   try{persist()}catch{current.updates=before;run.error='Webhook acknowledgement could not be saved';return}
   delete run.error;delete run.errorDate;t.delay=0;queueMicrotask(()=>deliver(id));
  };
  let finished=false;const finish=problem=>{if(!finished){finished=true;done(problem)}};
  const req=http.request({hostname:'127.0.0.1',port:+u.port,path:u.pathname,method:'POST',agent:false,headers:{'Content-Type':'application/json','Content-Length':data.length,...(run.secret?{'X-Telegram-Bot-Api-Secret-Token':run.secret}:{})}},res=>{
   const code=res.statusCode;res.destroy();finish(code>=200&&code<300?'':'Webhook returned HTTP '+code);
  });
  t.request=req;req.setTimeout(3000,()=>req.destroy());req.on('error',()=>finish('Webhook connection or timeout failure'));req.end(data);
 }
 function controlRoute(id,route,q,method){
  const p=states[id];
  if(route==='api-traces'){
   if(method==='GET')return clone(traces[id]??[]);
   if(q.clear!==true)bad('invalid trace clear');traces[id]=[];return true;
  }
  if(route==='bot-profile')return extendedControl(p,route,q,method);
  if(route==='snapshots'){
   if(method==='POST'&&q.action!=='delete'&&(extensions.isRunning()||Object.values(states).some(p=>p.webhook||transient[p.bot.id]?.polling)))fail(409,'Conflict: stop polling, webhook delivery and scenarios first');
   const root=states[123456];
   if(method==='GET')return Object.entries(root.snapshots).map(([name,data])=>({name,bytes:Buffer.byteLength(JSON.stringify(data))})).sort((a,b)=>a.name.localeCompare(b.name));
   if(!/^[A-Za-z0-9_-]{1,64}$/.test(q.name)||!['create','restore','delete'].includes(q.action))bad('invalid snapshot operation');
   if(q.action==='create'){
    if(Object.hasOwn(root.snapshots,q.name))fail(409,'Conflict: snapshot name already exists');
    if(Object.keys(root.snapshots).length>=4)fail(429,'Sandbox snapshot capacity reached');
    const state=clone(states);for(const v of Object.values(state)){v.snapshots={};v.faults={};v.webhookAllowed='';v.miniAppAllowed='';v.webhook=null}
    const bytes=Buffer.byteLength(JSON.stringify(state));Object.defineProperty(root.snapshots,q.name,{value:state,enumerable:true,writable:true,configurable:true});return {name:q.name,bytes};
   }
   if(!Object.hasOwn(root.snapshots,q.name))fail(404,'Snapshot not found');
   const saved=root.snapshots[q.name];
   if(q.action==='delete'){delete root.snapshots[q.name];return true}
   if(Object.keys(saved).sort().join()!==Object.keys(states).sort().join())fail(409,'Conflict: snapshot bot topology changed');
   const snapshots=root.snapshots;states=clone(saved);states[123456].snapshots=snapshots;extensions.reconcileSharedOwners();return true;
  }
  if(route==='bots'){
   if(method==='GET')return Object.values(states).map(x=>bot(x)).sort((a,b)=>a.id-b.id);
   if(!nameOK(q.first_name)||typeof q.username!=='string'||!/^[A-Za-z0-9_]{5,32}$/.test(q.username)||!q.username.toLowerCase().endsWith('bot'))bad('invalid bot profile');
   if(Object.keys(states).length>=32)fail(429,'Sandbox bot capacity reached');
   if(Object.values(states).some(x=>x.bot.username.toLowerCase()===q.username.toLowerCase()))bad('username already exists');
   const id=Math.max(...Object.keys(states).map(Number))+1;states[id]=partition(id,q.first_name,q.username);return {bot:bot(states[id]),bot_token:tokenFor(id)};
  }
  return control(p,route,q,method);
 }
 async function polling(p,q,req,res){
  if(!only(q,['offset','limit','timeout','allowed_updates']))bad('unsupported parameter');
  const offset=number(q.offset),limit=number(q.limit,100),timeout=number(q.timeout);
  if(!Number.isSafeInteger(offset)||!Number.isSafeInteger(limit)||limit<1||limit>100||!Number.isSafeInteger(timeout)||timeout<0||timeout>50)bad('invalid offset, limit or timeout (0-50 seconds)');
  const t=transient[p.bot.id]??={wakes:new Set()};
  if(p.webhook)fail(409,'Conflict: another getUpdates request is active');
  // Some clients abort a long poll and immediately acknowledge its offset.
  // Give the socket close a short chance to reach the server.
  if(t.polling&&timeout===0&&offset>0){
   let timer;try{await Promise.race([t.pollDone,new Promise(r=>{timer=setTimeout(r,100)})])}finally{clearTimeout(timer)}
  }
  if(t.polling||p.webhook)fail(409,'Conflict: another getUpdates request is active');
  const previous=clone(p);
  if(q.allowed_updates!==undefined){
   let kinds=q.allowed_updates;if(typeof kinds==='string'){try{kinds=JSON.parse(kinds)}catch{bad('invalid allowed_updates')}}
   if(!Array.isArray(kinds)||kinds.some(k=>typeof k!=='string'||!k))bad('invalid allowed_updates');
   setAllowed(p,kinds);
  }
  if(offset<0){if(offset>-p.updates.length)p.updates=p.updates.slice(offset)}else p.updates=p.updates.filter(u=>u.update_id>=offset);
  try{persist()}catch(e){Object.assign(p,previous);throw e}
  if(p.updates.length||!timeout)return p.updates.slice(0,limit);
  t.polling=true;t.pollDone=new Promise(resolve=>{t.finishPoll=resolve});
  try{
   await new Promise(resolve=>{
    let timer;
    const done=()=>{clearTimeout(timer);t.wakes.delete(done);res.off('close',done);resolve()};
    t.wakes.add(done);res.once('close',done);timer=setTimeout(done,timeout*1000);
   });
   return p.updates.slice(0,limit);
  }finally{t.polling=false;t.finishPoll();delete t.finishPoll;delete t.pollDone}
 }
 function respond(res,status,result,extra){
  if(res.destroyed||res.writableEnded)return;
  res.writeHead(status,{'Content-Type':'application/json','Cache-Control':'no-store','X-Content-Type-Options':'nosniff','X-Frame-Options':'DENY','Referrer-Policy':'no-referrer',"Content-Security-Policy":"default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"});
  const data=JSON.stringify(status>=400?{ok:false,error_code:status,description:result,...extra}:{ok:true,result});
  if(res.trace){res.trace.http_status=status;res.trace.response_bytes=Buffer.byteLength(data);res.trace.duration_ms=Date.now()-res.trace.started_at_ms}
  res.end(data);
 }
 const assets={'/studio/':['index.html','text/html; charset=utf-8'],'/studio/app.js':['app.js','text/javascript; charset=utf-8'],'/studio/brand.css':['brand.css','text/css; charset=utf-8'],'/studio/style.css':['style.css','text/css; charset=utf-8'],'/studio/logo.svg':['logo.svg','image/svg+xml']};
 const extensions=require('./extensions.cjs').create({clone,fail,bad,textOK,nameOK,idOK,number,only,account,message,updateEntities,formatted,applyFormatted,enqueue,bot,userChat,markup,tokenFor,control,persist,getStates:()=>states});
 const extraMessages=require('./messages-extra.cjs').create({clone,bad,fail,number,only,account,message,bot,userChat,
  groupSend:(p,id,text)=>extensions.socialGroup(p,id,p.bot.id,text),groupHistory:extensions.linkedGroups});
 const interactions=require('./interactions.cjs').create({clone,bad,fail,number,only,account,message,bot,userChat,enqueue,
  groupSend:(p,id,text)=>extensions.socialGroup(p,id,p.bot.id,text),groupHistory:extensions.linkedGroups});
 extensions.reconcileSharedOwners();
 const server=http.createServer(async(req,res)=>{
  let checkpoint;
  try{
   const address=server.address(),host='127.0.0.1:'+address.port;
   const headerCount=name=>req.rawHeaders.reduce((n,v,i)=>n+(i%2===0&&v.toLowerCase()===name?1:0),0);
   if(headerCount('host')!==1)fail(403,'Forbidden: invalid host');
   if(req.headers.host!==host&&req.headers.host!=='localhost:'+address.port)fail(403,'Forbidden: invalid host');
   if(headerCount('origin')>1||headerCount('origin')===1&&req.headers.origin!=='http://'+req.headers.host)fail(403,'Forbidden: cross-origin request');
   const url=new URL(req.url,'http://'+host),route=url.pathname;
   if(route==='/health'&&req.method==='GET'){respond(res,200,{status:'ready',protocol_version:1});return}
   if(route==='/'&&req.method==='GET'){res.writeHead(303,{Location:'/studio/'});res.end();return}
   if(assets[route]&&req.method==='GET'){
    const [file,type]=assets[route];res.writeHead(200,{'Content-Type':type,'Cache-Control':'no-store','X-Content-Type-Options':'nosniff','X-Frame-Options':'DENY',"Content-Security-Policy":"default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"});res.end(fs.readFileSync(path.join(__dirname,'studio',file)));return;
   }
   const fileMatch=route.match(/^\/file\/bot([^/]+)\/(documents|photos)\/(sandbox-(?:doc|photo)-[a-f0-9]{64})$/);
   if(fileMatch){
    const fileToken=fileMatch[1].replace(/%3a/ig,':'),id=Number(fileToken.split(':')[0]),p=states[id];
    if(!p||!tokenEqual(fileToken,tokenFor(id)))fail(401,'Unauthorized');
    const stored=p.documents?.[fileMatch[3]];
    if(req.method!=='GET'||url.search||!stored||(stored.photo?'photos':'documents')!==fileMatch[2])fail(404,'Not Found');
    const bytes=Buffer.from(stored.data,'base64');res.writeHead(200,{'Content-Type':'application/octet-stream','Content-Length':bytes.length,'Cache-Control':'no-store'});res.end(bytes);return;
   }
   let id,method,controlName;
   if(route.startsWith('/sandbox/v1/')){
    if(headerCount('authorization')!==1||!tokenEqual(req.headers.authorization,'Bearer '+key))fail(401,'Unauthorized');
    controlName=route.slice('/sandbox/v1/'.length);id=123456;
    const credential=controlName.match(/^bots\/(\d+)$/);
    if(credential&&req.method==='GET'){
     const n=Number(credential[1]),p=states[n];if(!p)fail(404,'Sandbox bot not found');
     respond(res,200,{bot:bot(p),bot_token:tokenFor(n)});return;
    }
    const match=controlName.match(/^bots\/(\d+)\/(.+)$/);if(match){id=Number(match[1]);controlName=match[2];if(!states[id])fail(404,'Sandbox bot not found');if(controlName==='snapshots')fail(404,'Unknown scoped control method')}
    if(!['GET','POST'].includes(req.method))fail(405,'Method not allowed');
   }else{
    const match=route.match(/^\/bot([^/]+)\/([A-Za-z][A-Za-z0-9]*)$/);
    if(!match)fail(404,'Not Found');
    const botToken=match[1].replace(/%3a/ig,':');
    id=Number(botToken.split(':')[0]);if(!states[id]||!tokenEqual(botToken,tokenFor(id)))fail(401,'Unauthorized');
    method=canonicalMethod.get(match[2].toLowerCase())??match[2];if(!['GET','POST'].includes(req.method))fail(405,'Method not allowed');
   }
  const q=await read(req,url);
   if(method){
    for(const k of ['ok','is_canceled','drop_pending_updates','show_alert','allow_sending_without_reply','only_if_banned','use_independent_chat_permissions','can_restrict_members','can_promote_members','can_delete_messages','can_change_info','can_post_messages','can_edit_messages']){
     if(Object.hasOwn(q,k)){const value=boolValue(q[k]);if(value===undefined)bad('invalid boolean parameter');q[k]=value}
    }
   }
   const p=states[id];
   if(method){
    const format=(req.headers['content-type']??'').split(';')[0];
    const list=traces[id]??=[];const entry={id:(transient[id]??={wakes:new Set()}).traceSeq=((transient[id]?.traceSeq)??0)+1,method:faultMethods.has(method)?method:'unknown',http_method:req.method,started_at_ms:Date.now(),duration_ms:0,http_status:0,request_bytes:Number(req.headers['content-length']??-1),response_bytes:0,format:({'application/json':'json','application/x-www-form-urlencoded':'form','multipart/form-data':'multipart','':'unspecified'})[format]??'other',cancelled:false};
    res.trace=entry;res.once('finish',()=>{list.unshift(entry);if(list.length>256)list.pop()});
   }
   checkpoint=clone(states);
    if(method&&Object.hasOwn(p.faults,method)){
    const f=p.faults[method];if(--f.count===0)delete p.faults[method];
    if(res.trace){res.trace.fault=f.kind;if(f.kind==='rate_limit')res.trace.retry_after=f.retry_after}
    if(f.kind==='error'){persist();checkpoint=null;fail(f.status,'Sandbox injected temporary Bot API failure')}
    if(f.kind==='rate_limit'){persist();checkpoint=null;fail(429,'Too Many Requests: retry after '+f.retry_after,{parameters:{retry_after:f.retry_after}})}
    if(f.kind==='delay'){persist();checkpoint=null;await new Promise(r=>setTimeout(r,f.delay_ms));checkpoint=clone(states)}
   }
   if(method==='getUpdates'){checkpoint=null;const result=await polling(p,q,req,res);respond(res,200,result);return}
   let result=method?botCall(states[id],method,q):controlRoute(id,controlName,q,req.method);
   if(result&&typeof result.then==='function'){checkpoint=null;result=await result}
   if(method?!method.startsWith('get'):req.method==='POST'&&!controlName?.startsWith('scenarios/'))persist();
   checkpoint=null;respond(res,200,result);
  }catch(e){
   if(checkpoint)states=checkpoint;
   if(e instanceof Failure)respond(res,e.status,e.message,e.extra);
   else respond(res,503,'Sandbox request could not be completed');
  }
 });
 server.requestTimeout=10000;server.headersTimeout=5000;
 return {
  async start(){
   await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,'127.0.0.1',()=>{server.off('error',reject);resolve()})});
   return {protocol_version:1,api_root:'http://127.0.0.1:'+server.address().port,bot_token:tokenFor(123456),control_key:key};
  },
  async close(){
   if(closed)return;closed=true;
   for(const t of Object.values(transient)){for(const wake of t.wakes||[])wake();clearTimeout(t.retry);t.request?.destroy()}
   await new Promise(resolve=>{server.close(resolve);server.closeAllConnections()});
   if(db){db.close();db=null}
  }
 };
}
module.exports={createEngine};
