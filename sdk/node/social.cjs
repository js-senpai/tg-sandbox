'use strict';
// Business and group behavior for the local Node engine.
function create(ctx) {
 const {clone,fail,bad,textOK,nameOK,idOK,number,only,account,message,updateEntities,formatted,applyFormatted,enqueue,bot,userChat,getStates}=ctx;
 const rightsKeys=['can_reply','can_read_messages','can_delete_sent_messages','can_delete_all_messages'];
 const time=()=>Math.floor(Date.now()/1000);
 function business(p) {
  if(!p.business?.connections)p.business={eligible:false,owners:{},connections:{},chats:{},messages:[],reads:[],clock:0,nextMessage:0};
  return p.business;
 }
 function reconcileSharedOwners(){
  const states=Object.values(getStates()),owners=new Set();
  for(const p of states){
   for(const id of Object.keys(p.accounts)){
    if(p.accounts[id].shared_identity&&p.business?.owners?.[id])owners.add(id);
   }
  }
  for(const p of states){
   for(const id of owners){
    if(p.accounts[id]?.shared_identity)business(p).owners[id]=true;
   }
  }
 }
 function fields(q,allowed,required=[],message='invalid group parameters') {
  if(!q||typeof q!=='object'||Array.isArray(q)||!only(q,allowed)||required.some(k=>!Object.hasOwn(q,k)))bad(message);
 }
 function bool(v,message='invalid group parameters'){if(typeof v!=='boolean')bad(message);return v}
 function cid(b,id){const c=Object.values(b.connections).find(c=>c.id===id);if(!c)bad('business connection not found');return c}
 const key=(id,uid)=>id+':'+uid;
 const now=b=>b.clock||time();
 function queue(p,kind){
  if(p.allowed[kind]!==false&&p.updates.length>=10000)fail(429,'Sandbox update capacity reached');
 }
 function emit(p,kind,value){enqueue(p,kind,value)}
 function disable(p,b,ids){for(const id of ids.sort((a,b)=>a-b)){const c=b.connections[id];c.is_enabled=false;emit(p,'business_connection',c)}}
 function active(b,c,uid,recent=false){
  const ch=b.chats[key(c.id,uid)];
  return c.is_enabled&&ch?.enabled&&(!recent||(ch.last_incoming>0&&now(b)>=ch.last_incoming&&now(b)-ch.last_incoming<86400));
 }
 function find(b,c,id){const m=b.messages.find(m=>m.business_connection_id===c.id&&m.message_id===id);if(!m)bad('business message not found');return m}
 function businessControl(p,route,q,method){
  const b=business(p);
  if(method==='GET'){
   switch(route){
    case 'business/eligibility':return {enabled:b.eligible};
    case 'business/accounts':return Object.keys(b.owners).map(Number).sort((a,b)=>a-b);
    case 'business/connections':return Object.values(b.connections).sort((a,b)=>a.user_chat_id-b.user_chat_id);
    case 'business/chats':return Object.values(b.chats).sort((a,b)=>a.business_connection_id.localeCompare(b.business_connection_id)||a.chat_id-b.chat_id);
    case 'business/clock':return {unix_time:now(b)};
    case 'business/messages':case 'business/reads':{
     fields(q,['business_connection_id'],['business_connection_id'],'invalid business parameters');const c=cid(b,q.business_connection_id);
     const list=b.messages.filter(m=>m.business_connection_id===c.id);
     return route.endsWith('messages')?list:list.filter(m=>b.reads.includes(m.message_id)).map(m=>m.message_id).sort((a,b)=>a-b);
    }
    default:fail(404,'Unknown business control method');
   }
  }
  if(method!=='POST')fail(405,'Method not allowed');
  switch(route){
   case 'business/eligibility':{
    fields(q,['enabled'],['enabled'],'invalid business parameters');const enabled=bool(q.enabled,'invalid business parameters');
    const ids=Object.keys(b.connections).filter(id=>b.connections[id].is_enabled&&!enabled).map(Number);
    for(let i=0;i<ids.length;i++)queue(p,'business_connection');
    if(p.allowed.business_connection!==false&&p.updates.length+ids.length>10000)fail(429,'Sandbox update capacity reached');
    b.eligible=enabled;disable(p,b,ids);return {enabled};
   }
   case 'business/accounts':{
    fields(q,['user_id','enabled'],['user_id','enabled'],'invalid business parameters');const uid=number(q.user_id),enabled=bool(q.enabled,'invalid business parameters');
    const a=p.accounts[uid];if(!a)bad('user not found');
    const members=a.shared_identity?Object.values(getStates()).filter(v=>v.accounts[uid]?.shared_identity):[p];
    for(const v of members)if(!enabled&&business(v).connections[uid]?.is_enabled)queue(v,'business_connection');
    for(const v of members){const other=business(v);if(enabled)other.owners[uid]=true;else{delete other.owners[uid];if(other.connections[uid]?.is_enabled)disable(v,other,[uid])}}
    return {user_id:uid,enabled};
   }
   case 'business/connections':{
    fields(q,['user_id','is_enabled','rights'],['user_id','is_enabled'],'invalid business parameters');
    const uid=number(q.user_id),enabled=bool(q.is_enabled,'invalid business parameters'),a=p.accounts[uid];if(!a)bad('user not found');
    if(enabled&&(!b.eligible||!b.owners[uid]))fail(403,'Forbidden: business connection not enabled by owner or bot');
    const old=b.connections[uid];if(!old&&!enabled)bad('business connection not found');
    if(q.rights!==undefined){fields(q.rights,rightsKeys,[],'invalid business parameters');for(const v of Object.values(q.rights))bool(v,'invalid business parameters')}
    const c=old?clone(old):{id:'sandbox-business-'+p.bot.id+'-'+uid,user:clone(a.user),user_chat_id:uid,date:time(),rights:{}};
    c.is_enabled=enabled;
    if(q.rights!==undefined)c.rights=Object.fromEntries(Object.entries(q.rights).filter(([,v])=>v));
    if(JSON.stringify(c)!==JSON.stringify(old)){queue(p,'business_connection');b.connections[uid]=c;emit(p,'business_connection',c)}
    return c;
   }
   case 'business/chats':{
    fields(q,['business_connection_id','chat_id','enabled'],['business_connection_id','chat_id','enabled'],'invalid business parameters');
    const c=cid(b,q.business_connection_id),uid=number(q.chat_id),enabled=bool(q.enabled,'invalid business parameters');
    if(!p.accounts[uid]||uid===c.user_chat_id)bad('business connection or chat not found');
    if(enabled&&!c.is_enabled)fail(403,'Forbidden: business connection disabled');
    const k=key(c.id,uid);let ch=b.chats[k];
    if(!ch){if(!enabled)bad('business chat not selected');if(Object.keys(b.chats).length>=10000)fail(429,'Sandbox business chat capacity reached');ch={business_connection_id:c.id,chat_id:uid,enabled:false}}
    if(ch.enabled!==enabled)delete ch.last_incoming;
    ch.enabled=enabled;b.chats[k]=ch;return ch;
   }
   case 'business/clock':{
    fields(q,['advance_seconds'],['advance_seconds'],'invalid business parameters');const n=number(q.advance_seconds);
    if(!Number.isSafeInteger(n)||n<=0||n>366*86400||now(b)+n>253402300799)bad('invalid business clock advance');
    b.clock=now(b)+n;return {unix_time:b.clock};
   }
   case 'business/messages':{
    fields(q,['business_connection_id','chat_id','text'],['business_connection_id','chat_id','text'],'invalid business parameters');
    if(!textOK(q.text))bad('invalid business message');
    const c=cid(b,q.business_connection_id),uid=number(q.chat_id),a=p.accounts[uid];
    if(!a||uid===c.user_chat_id)bad('business connection or chat not found');
    if(!active(b,c,uid))fail(403,'Forbidden: business chat not accessible');
    if(b.messages.length>=10000)fail(429,'Sandbox business message capacity reached');
    queue(p,'business_message');b.clock=now(b);b.chats[key(c.id,uid)].last_incoming=b.clock;
    const m={message_id:++b.nextMessage,from:clone(a.user),chat:userChat(a.user),date:b.clock,text:q.text,business_connection_id:c.id};
    updateEntities(m,q.text,true);b.messages.push(m);emit(p,'business_message',m);return m;
   }
   case 'business/edit':return edit(p,b,q);
   case 'business/delete':return del(p,b,q,true);
   default:fail(404,'Unknown business control method');
  }
 }
 function edit(p,b,q){
  const keys=['business_connection_id','chat_id','message_id','text'];fields(q,keys,keys,'invalid business parameters');
  const c=cid(b,q.business_connection_id),uid=number(q.chat_id),m=find(b,c,number(q.message_id));
  if(m.chat.id!==uid||!textOK(q.text))bad('invalid business edit');
  if(!active(b,c,uid)||m.sender_business_bot)fail(403,'Forbidden: business edit not permitted');
  if(m.text===q.text)bad('message is not modified');
  queue(p,'edited_business_message');m.text=q.text;updateEntities(m,q.text,true);m.edit_date=now(b);
  emit(p,'edited_business_message',m);return m;
 }
 function del(p,b,q,fixture){
  const keys=['business_connection_id','message_ids',...(fixture?['chat_id']:[])];fields(q,keys,keys,'invalid business parameters');
  const c=cid(b,q.business_connection_id);let ids=q.message_ids;
  if(typeof ids==='string'){try{ids=JSON.parse(ids)}catch{bad('invalid business delete parameters')}}
  if(!Array.isArray(ids)||!ids.length||ids.length>100||ids.some(v=>!idOK(v))||new Set(ids).size!==ids.length)bad('invalid business delete parameters');
  const list=ids.map(id=>find(b,c,id)),chat=list[0].chat;
  for(const m of list){
   const sent=!!m.sender_business_bot,rights=c.rights;
   if(m.chat.id!==chat.id||fixture&&number(q.chat_id)!==m.chat.id)bad('messages must be from same chat');
   if(!active(b,c,m.chat.id)||fixture&&sent||!fixture&&!(rights.can_delete_all_messages||rights.can_delete_sent_messages&&sent))fail(403,'Forbidden: business delete not permitted');
   if(!fixture&&now(b)-m.date>=172800)bad('business message cannot be deleted');
  }
  if(fixture)queue(p,'deleted_business_messages');
  b.messages=b.messages.filter(m=>!ids.includes(m.message_id));b.reads=b.reads.filter(id=>!ids.includes(id));
  if(fixture)emit(p,'deleted_business_messages',{business_connection_id:c.id,chat,message_ids:ids});
  return true;
 }
 function businessBot(p,method,q){
  const b=business(p);
  if(method==='getBusinessConnection'){fields(q,['business_connection_id'],['business_connection_id'],'invalid business parameters');return cid(b,q.business_connection_id)}
  if(method==='deleteBusinessMessages')return del(p,b,q,false);
  if(method==='readBusinessMessage'){
   const keys=['business_connection_id','chat_id','message_id'];fields(q,keys,keys,'invalid business parameters');
   const c=cid(b,q.business_connection_id),uid=number(q.chat_id),m=find(b,c,number(q.message_id));
   if(m.chat.id!==uid)bad('business message not found');
   if(!c.rights.can_read_messages||!active(b,c,uid,true)||m.sender_business_bot)fail(403,'Forbidden: business read not permitted');
   if(!b.reads.includes(m.message_id))b.reads.push(m.message_id);return true;
  }
  const keys=['business_connection_id','chat_id','text',...(method==='editMessageText'?['message_id']:[])];
  fields(q,[...keys,'parse_mode','entities',...(method==='sendMessage'?['reply_parameters']:[])],keys,'invalid business parameters');
  const c=cid(b,q.business_connection_id),uid=number(q.chat_id),a=p.accounts[uid],result=formatted(q);
  if(!a||uid===c.user_chat_id)bad('invalid business message');
  if(method==='editMessageText'){
   const m=find(b,c,number(q.message_id));
   if(m.chat.id!==uid)bad('business message not found');
   if(!c.rights.can_reply||!active(b,c,uid,true)||!m.sender_business_bot)fail(403,'Forbidden: business edit not permitted');
   if(m.text===result.text&&JSON.stringify(m.entities??[])===JSON.stringify(result.entities))bad('message is not modified');
   applyFormatted(m,result);m.edit_date=now(b);return m;
  }
  if(!c.rights.can_reply||!active(b,c,uid,true))fail(403,'Forbidden: business reply not permitted');
  if(b.messages.length>=10000)fail(429,'Sandbox business message capacity reached');
  let rp=q.reply_parameters;
  if(typeof rp==='string'){try{rp=JSON.parse(rp)}catch{bad('invalid business reply parameters')}}
  if(rp!==undefined)fields(rp,['message_id','allow_sending_without_reply'],['message_id'],'invalid business reply parameters');
  const replyId=rp===undefined?0:number(rp.message_id),allowMissing=rp?.allow_sending_without_reply===true;
  if(rp!==undefined&&(!Number.isSafeInteger(replyId)||replyId<1||rp.allow_sending_without_reply!==undefined&&typeof rp.allow_sending_without_reply!=='boolean'))bad('invalid business reply parameters');
  const reply=replyId?b.messages.find(m=>m.business_connection_id===c.id&&m.chat.id===uid&&m.message_id===replyId):undefined;
  if(replyId&&!reply&&!allowMissing)bad('business message to reply not found');
  const m={message_id:++b.nextMessage,from:clone(p.accounts[c.user_chat_id].user),chat:userChat(a.user),date:now(b),text:result.text,business_connection_id:c.id,sender_business_bot:bot(p)};
  if(reply){m.reply_to_message=clone(reply);delete m.reply_to_message.reply_to_message}
  applyFormatted(m,result);b.messages.push(m);return m;
 }
 function socialBot(p,method,q){
  if(['getBusinessConnection','readBusinessMessage','deleteBusinessMessages'].includes(method)||['sendMessage','editMessageText'].includes(method)&&Object.hasOwn(q,'business_connection_id'))return businessBot(p,method,q);
  if(method==='deleteMessages'){
   if(Object.keys(q).length!==2)bad('invalid deletion parameters');
   const chatId=number(q.chat_id);
   if(!Number.isSafeInteger(chatId))bad('invalid deletion parameters');
   if(chatId>0){
    let ids=q.message_ids;if(typeof ids==='string'){try{ids=JSON.parse(ids)}catch{bad('invalid message IDs')}}
    if(!Array.isArray(ids)||!ids.length||ids.length>100||ids.some(id=>!idOK(number(id)))||new Set(ids.map(number)).size!==ids.length)bad('invalid message IDs');
    const a=p.accounts[chatId];if(!a||!a.started)bad('chat not found');
    const messages=ids.map(id=>p.messages.find(m=>m.chat.id===chatId&&m.message_id===number(id)));
    if(messages.some(m=>!m))bad('message to delete not found');
    if(messages.some(m=>Date.now()/1000-m.date>=172800))bad('message cannot be deleted');
    const selected=new Set(ids.map(number));p.messages=p.messages.filter(m=>m.chat.id!==chatId||!selected.has(m.message_id));return true;
   }
   if(chatId===0)bad('invalid group message IDs');
  }
  return groupBot(p,method,q);
 }
 function socialControl(p,route,q,method){
  if(route.startsWith('business/'))return businessControl(p,route,q,method);
  return groupControl(p,route,q,method);
 }
 const groupMethods=new Set(['getChat','getChatMember','getChatMemberCount','getChatAdministrators',
  'banChatMember','unbanChatMember','restrictChatMember','promoteChatMember','setChatPermissions',
  'setChatTitle','setChatDescription','leaveChat']);
 const groupRights=['can_change_info','can_post_messages','can_edit_messages','can_delete_messages','can_restrict_members','can_promote_members','can_pin_messages'];
 const permissionNames=['can_send_audios','can_send_documents','can_send_photos','can_send_videos','can_send_video_notes',
  'can_send_voice_notes','can_send_polls','can_send_other_messages','can_add_web_page_previews','can_react_to_messages',
  'can_edit_tag','can_change_info','can_invite_users','can_pin_messages','can_manage_topics'];
 const adminNames=['can_delete_messages','can_manage_video_chats','can_restrict_members','can_promote_members',
  'can_change_info','can_invite_users','can_post_stories','can_edit_stories','can_delete_stories',
  'can_send_welcome_messages','can_pin_messages','can_manage_topics'];
 const permissions=value=>({can_send_messages:value,...Object.fromEntries(permissionNames.map(k=>[k,false]))});
 const present=m=>['creator','administrator','member','restricted'].includes(m?.status);
 const groups=p=>p.groups??={};
 const wireRights=rights=>Object.fromEntries(Object.entries(rights??{}).filter(([,v])=>v===true));
 const linked=gid=>Object.values(getStates()).filter(p=>groups(p)[gid]);
 function user(p,id){
  const u=getStates()[id]?.bot??p.accounts[id]?.user;
  if(!u)bad('user not found');return u;
 }
 function canSend(g,m){
  if(g.chat.type==='channel')return m?.status==='creator'||m?.status==='administrator'&&!!m.rights?.can_post_messages;
  return present(m)&&m.can_send_messages&&(!g.messages_disabled||['creator','administrator'].includes(m.status));
 }
 function wire(p,g,id){
  const m=g.members[id]??{status:'left'},out={status:m.status,user:clone(user(p,id))};
  if(['creator','administrator'].includes(m.status))out.is_anonymous=false;
  if(m.status==='administrator'){
   Object.assign(out,Object.fromEntries(adminNames.map(k=>[k,false])),{can_be_edited:m.promoted_by===p.bot.id,can_manage_chat:true});
   for(const k of groupRights)if(g.chat.type==='channel'||!['can_post_messages','can_edit_messages'].includes(k))out[k]=!!m.rights?.[k];
  }
  if(m.status==='kicked')out.until_date=0;
  if(m.status==='restricted')Object.assign(out,{is_member:true,until_date:0},permissions(!!m.can_send_messages));
  return out;
 }
 function emitMember(p,g,id,old,next,actor){
  if(old.status===next.status&&JSON.stringify(old.rights??{})===JSON.stringify(next.rights??{}))return;
  const kind=id===p.bot.id?'my_chat_member':'chat_member';
  if(p.allowed[kind]===false||kind==='chat_member'&&(!p.allowed.chat_member||g.members[p.bot.id]?.status!=='administrator'))return;
  const prev={...g,members:{...g.members,[id]:old}};
  if(p.updates.length>=10000)fail(429,'Sandbox update capacity reached');
  enqueue(p,kind,{chat:clone(g.chat),from:clone(actor),date:time(),old_chat_member:wire(p,prev,id),new_chat_member:wire(p,g,id)});
 }
 function changeMember(p,gid,id,next,actor){
  const g=groups(p)[gid];if(!g)fail(404,'Sandbox group not found');
  if(id===g.owner_id)bad('group owner is immutable');
  if(g.chat.type!=='channel'&&(next.rights?.can_post_messages||next.rights?.can_edit_messages))bad('channel rights require channel');
  const peers=linked(gid),target=getStates()[id];
  if(target){if(!groups(target)[gid])fail(409,'Sandbox bot must attach to group first')}
  else{
   user(p,id);
   if(peers.length>1&&(id===100001||peers.some(e=>!e.accounts[id]?.shared_identity)))fail(409,'Sandbox shared group requires linked user identity');
  }
  next={...next,rights:wireRights(next.rights)};
  const old=g.members[id]??{status:'left',rights:{}};
  if(JSON.stringify(old)===JSON.stringify(next))return clone(g);
  for(const e of peers){const target=groups(e)[gid];target.members[id]=clone(next);emitMember(e,target,id,old,next,actor)}
  return clone(groups(p)[gid]);
 }
 function groupMessage(p,gid,id,txt,replyId=0,incoming=false,allowMissing=false,result){
  const g=groups(p)[gid];if(!g)fail(incoming?404:400,incoming?'Sandbox group not found':'Bad Request: chat not found');
  const sender=incoming?user(p,id):bot(p);
  if(!canSend(g,g.members[id]))fail(403,'Forbidden: group member cannot send');
  if(g.chat.type==='channel'&&replyId)bad('channel replies not implemented');
  let reply=replyId?p.messages.find(m=>m.chat.id===gid&&m.message_id===replyId):undefined;
  if(replyId&&!reply&&!allowMissing)bad('message to reply not found');
  if(reply){reply=clone(reply);delete reply.reply_to_message}
  const peers=linked(gid);
  if(peers.some(e=>e.messages.length>=10000||e.updates.length>=10000))fail(429,'Sandbox capacity reached');
  p.nextMessage=Math.max(...peers.map(e=>e.nextMessage));
  const m=message(p,sender,g.chat,txt);
  if(result)applyFormatted(m,result);
  if(reply)m.reply_to_message=reply;
  const channel=g.chat.type==='channel';
  if(channel){delete m.from;if(!result)updateEntities(m,txt);m.sender_chat=clone(g.chat)}
  for(const e of peers){
   if(e!==p){e.nextMessage=m.message_id;e.messages.push(clone(m))}
   const member=groups(e)[gid].members[e.bot.id];
   let visible=!e.groupPrivacy||member?.status==='administrator';
   if(!visible&&reply)visible=reply.from?.id===e.bot.id;
   if(!visible){const cmd=/^\/[A-Za-z0-9_]{1,32}(@[A-Za-z0-9_]{1,32})?(?:\s|$)/.exec(txt);visible=!!cmd&&(!cmd[1]||cmd[1].toLowerCase()==='@'+e.bot.username.toLowerCase())}
   if(incoming&&present(member)&&(channel||visible))enqueue(e,channel?'channel_post':'message',m);
  }
  return clone(m);
 }
 function groupEdit(p,gid,mid,id,txt,incoming,result){
  const g=groups(p)[gid],m=p.messages.find(m=>m.chat.id===gid&&m.message_id===mid);
  if(!g||!m)bad('message not found');
  const member=g.members[id],channel=g.chat.type==='channel';
  const allowed=channel?(incoming&&member?.status==='creator'||member?.status==='administrator'&&member.rights?.can_edit_messages):
   m.from?.id===id&&!!m.from?.is_bot!==incoming&&canSend(g,member);
  if(!allowed)fail(403,'Forbidden: group edit not permitted');
  if(m.text===txt&&(!result||JSON.stringify(m.entities??[])===JSON.stringify(result.entities)))bad('unsupported or unchanged text');
  const updated={...clone(m),text:txt,edit_date:time()};
  if(result)applyFormatted(updated,result);else updateEntities(updated,txt,incoming&&!channel);
  for(const e of linked(gid)){
   const i=e.messages.findIndex(m=>m.chat.id===gid&&m.message_id===mid);
   if(i<0)fail(503,'Sandbox group history inconsistent');
   e.messages[i]=clone(updated);
   const member=groups(e)[gid].members[e.bot.id];
   if(incoming&&present(member)&&(channel||groupVisible(e,groups(e)[gid],txt,updated.reply_to_message)))
    enqueue(e,channel?'edited_channel_post':'edited_message',updated);
  }
  return updated;
 }
 function groupVisible(p,g,txt,reply){
  if(!p.groupPrivacy||g.members[p.bot.id]?.status==='administrator')return true;
  if(reply?.from?.is_bot&&reply.from.id===p.bot.id)return true;
  const cmd=/^\/[A-Za-z0-9_]{1,32}(@[A-Za-z0-9_]{1,32})?(?:\s|$)/.exec(txt);
  return !!cmd&&(!cmd[1]||cmd[1].toLowerCase()==='@'+p.bot.username.toLowerCase());
 }
 function groupControl(p,route,q,method){
  if(route!=='groups'&&!route.startsWith('groups/'))return undefined;
  if(route==='groups/privacy'){
   if(method==='GET')return {enabled:!!p.groupPrivacy};
   if(method!=='POST')fail(405,'Method not allowed');
   fields(q,['enabled'],['enabled']);p.groupPrivacy=bool(q.enabled);return {enabled:p.groupPrivacy};
  }
  if(route==='groups'){
   if(method==='GET')return Object.values(groups(p)).sort((a,b)=>a.chat.id-b.chat.id);
   if(method!=='POST')fail(405,'Method not allowed');
   fields(q,['title','type','owner_id'],['title','type','owner_id']);
   if(typeof q.title!=='string'||!q.title.trim()||Array.from(q.title).length>128||!['group','supergroup','channel'].includes(q.type))bad('invalid group');
   const owner=number(q.owner_id);if(!p.accounts[owner])bad('owner not found');
   const seq=(p.nextGroup??0)+1;if(seq>100||Object.keys(groups(p)).length>=100)fail(429,'Sandbox group capacity reached');
   const id=-p.bot.id*1000-seq-(q.type==='group'?0:1000000000000);
   const g={chat:{id,type:q.type,title:q.title},owner_id:owner,members:{[owner]:{status:'creator',can_send_messages:true,rights:{}},[p.bot.id]:{status:'member',can_send_messages:true,rights:{}}}};
   p.nextGroup=seq;groups(p)[id]=g;return clone(g);
  }
  const match=/^groups\/(-[0-9]+)(?:\/(members|messages|edit|attach))?$/.exec(route);
  if(!match)fail(404,'Unknown group control method');
  const gid=Number(match[1]),g=groups(p)[gid],action=match[2];
  if(!g)fail(404,'Sandbox group not found');
  if(!action&&method==='GET')return clone(g);
  if(method!=='POST'||!action)fail(405,'Method not allowed');
  if(action==='members'){
   fields(q,['user_id','status','can_send_messages','rights'],['user_id','status']);
   const id=number(q.user_id),status=q.status,can=q.can_send_messages??status!=='left',rights=q.rights??{};
   if(!['member','administrator','left'].includes(status)||typeof can!=='boolean'||status==='administrator'&&!can||status==='left'&&can)bad('invalid membership');
   fields(rights,groupRights);for(const v of Object.values(rights))bool(v);
   if(Object.keys(rights).length&&status!=='administrator')bad('rights require administrator');
   return changeMember(p,gid,id,{status,can_send_messages:can,...(Object.keys(rights).length?{rights}: {})},user(p,g.owner_id));
  }
  if(action==='attach'){
   fields(q,['bot_id'],['bot_id']);const id=number(q.bot_id),target=getStates()[id];
   if(!target||id===p.bot.id)bad('invalid target bot');
   if(groups(target)[gid])return clone(groups(target)[gid]);
   for(const uid of Object.keys(g.members)){
    if(getStates()[uid])continue;
    const a=p.accounts[uid],b=target.accounts[uid];
    if(Number(uid)===100001||!a?.shared_identity||!b?.shared_identity||JSON.stringify(a.user)!==JSON.stringify(b.user))fail(409,'Sandbox group requires explicitly shared users attached to target bot');
   }
   const history=p.messages.filter(m=>m.chat.id===gid);
   if(Object.keys(groups(target)).length>=100||target.messages.length+history.length>10000)fail(429,'Sandbox group or history capacity reached');
   for(const e of linked(gid))groups(e)[gid].members[id]={status:'member',can_send_messages:true,rights:{}};
   groups(target)[gid]=clone(g);target.messages.push(...clone(history));target.nextMessage=Math.max(target.nextMessage,...history.map(m=>m.message_id));
   return clone(g);
  }
  if(action==='messages'){
   fields(q,['user_id','text','reply_to_message_id'],['user_id','text']);if(!textOK(q.text))bad('invalid group message');
   return groupMessage(p,gid,number(q.user_id),q.text,number(q.reply_to_message_id),true);
  }
  fields(q,['user_id','message_id','text'],['user_id','message_id','text']);if(!textOK(q.text))bad('invalid group edit');
  return groupEdit(p,gid,number(q.message_id),number(q.user_id),q.text,true);
 }
 function groupBot(p,method,q){
  const gid=number(q.chat_id);
  if(method==='getChat'&&gid>0){
   fields(q,['chat_id'],['chat_id']);const a=p.accounts[gid];
   if(!a?.started||a.blocked)bad('chat not found');return userChat(a.user);
  }
  if(!groupMethods.has(method)&&!(gid<0&&['sendMessage','editMessageText','deleteMessage','deleteMessages'].includes(method)))return undefined;
  const g=groups(p)[gid];if(!g)bad('chat not found');
  const id=p.bot.id,actor=g.members[id]??{},kind=g.chat.type;
  if(method==='sendMessage'){
   fields(q,['chat_id','text','reply_parameters','reply_to_message_id','allow_sending_without_reply','parse_mode','entities'],['chat_id','text']);
   const result=formatted(q);
   let rp=q.reply_parameters??{};if(typeof rp==='string'){try{rp=JSON.parse(rp)}catch{bad('invalid reply parameters')}}
   fields(rp,['message_id','allow_sending_without_reply']);
   if(q.reply_parameters!==undefined&&(q.reply_to_message_id!==undefined||q.allow_sending_without_reply!==undefined))bad('invalid reply parameters');
   const mid=number(rp.message_id??q.reply_to_message_id);
   if(!Number.isSafeInteger(mid)||mid<0)bad('invalid reply parameters');
   const allow=rp.allow_sending_without_reply??q.allow_sending_without_reply??false;
   if(typeof allow!=='boolean')bad('invalid reply parameters');
   return groupMessage(p,gid,id,result.text,mid,false,allow,result);
  }
  if(method==='editMessageText'){
   fields(q,['chat_id','message_id','text','parse_mode','entities'],['chat_id','message_id','text']);const result=formatted(q);
   return groupEdit(p,gid,number(q.message_id),id,result.text,false,result);
  }
  if(['deleteMessage','deleteMessages'].includes(method)){
   const k=method==='deleteMessage'?'message_id':'message_ids';fields(q,['chat_id',k],['chat_id',k]);
   let ids=k==='message_id'?[number(q[k])]:q[k];if(typeof ids==='string'){try{ids=JSON.parse(ids)}catch{bad('invalid group message IDs')}}
   if(!Array.isArray(ids)||!ids.length||ids.length>100||ids.some(v=>!idOK(v))||new Set(ids).size!==ids.length)bad('invalid group message IDs');
   if(!present(actor))fail(403,'Forbidden: bot is not a group member');
   const admin=actor.status==='administrator'&&actor.rights?.can_delete_messages;
   if(kind==='channel'&&!admin)fail(403,'Forbidden: channel deletion requires administrator right');
   const peers=linked(gid);
   for(const mid of ids)for(const e of peers){
    const m=e.messages.find(m=>m.chat.id===gid&&m.message_id===mid);if(!m)bad('message not found');
    if(!admin&&!(m.from?.is_bot&&m.from.id===id))fail(403,'Forbidden: cannot delete this group message');
    if(time()-m.date>=172800)bad('message cannot be deleted');
   }
   for(const e of peers)e.messages=e.messages.filter(m=>m.chat.id!==gid||!ids.includes(m.message_id));
   return true;
  }
  if(method==='leaveChat'&&actor?.status==='left'){fields(q,['chat_id'],['chat_id']);return true}
  if(!present(actor))fail(403,'Forbidden: bot is not a group member');
  if(method==='getChat'){
   fields(q,['chat_id'],['chat_id']);return {...clone(g.chat),...(g.description?{description:g.description}:{}),...(kind==='channel'?{}:{permissions:permissions(!g.messages_disabled)})};
  }
  if(method==='getChatMemberCount'){fields(q,['chat_id'],['chat_id']);return Object.values(g.members).filter(present).length}
  if(method==='getChatMember'){fields(q,['chat_id','user_id'],['chat_id','user_id']);const uid=number(q.user_id);if(!idOK(uid)||getStates()[uid]&&!g.members[uid])bad('user not found');return wire(p,g,uid)}
  if(method==='getChatAdministrators'){
   fields(q,['chat_id'],['chat_id']);return Object.entries(g.members).filter(([uid,m])=>!getStates()[uid]&&['creator','administrator'].includes(m.status)).sort(([a],[b])=>Number(a)-Number(b)).map(([uid])=>wire(p,g,Number(uid)));
  }
  if(['setChatTitle','setChatDescription','leaveChat'].includes(method)){
   const field=method==='setChatTitle'?'title':method==='setChatDescription'?'description':null;
   fields(q,['chat_id',...(field?[field]:[])],['chat_id']);
   if(method==='leaveChat'){changeMember(p,gid,id,{status:'left',can_send_messages:false},bot(p));return true}
   const value=q[field]??'';
   if(typeof value!=='string'||Array.from(value).length>(field==='title'?128:255)||field==='title'&&!value.trim())bad('invalid chat title or description');
   if(actor.status!=='administrator'||!actor.rights?.can_change_info)fail(403,'Forbidden: insufficient chat administration rights');
   for(const e of linked(gid)){const target=groups(e)[gid];if(field==='title')target.chat.title=value;else target.description=value}
   return true;
  }
  const allowed={banChatMember:['until_date'],unbanChatMember:['only_if_banned'],
   restrictChatMember:['permissions','until_date','use_independent_chat_permissions'],
   setChatPermissions:['permissions','use_independent_chat_permissions'],promoteChatMember:groupRights}[method]??[];
  fields(q,['chat_id',...(method==='setChatPermissions'?[]:['user_id']),...allowed]);
  if(number(q.until_date)!==0)bad('only permanent moderation is supported');
  if(actor.status!=='administrator'||!actor.rights?.[method==='promoteChatMember'?'can_promote_members':'can_restrict_members'])fail(403,'Forbidden: insufficient group administration rights');
  if(kind==='channel'&&['setChatPermissions','restrictChatMember'].includes(method)||method==='restrictChatMember'&&kind!=='supergroup'||method==='promoteChatMember'&&!['supergroup','channel'].includes(kind))bad('unsupported group moderation method');
  let permitted;
  if(['restrictChatMember','setChatPermissions'].includes(method)){
   let perm=q.permissions;if(typeof perm==='string'){try{perm=JSON.parse(perm)}catch{bad('invalid permissions')}}
   fields(perm,['can_send_messages'],['can_send_messages']);permitted=bool(perm.can_send_messages);
  }
  if(method==='setChatPermissions'){for(const e of linked(gid))groups(e)[gid].messages_disabled=!permitted;return true}
  const uid=number(q.user_id),old=g.members[uid];
  if(uid===g.owner_id||getStates()[uid])fail(403,'Forbidden: protected moderation target');
  if(!old)bad('group member not found');
  if(old.status==='administrator'&&(method!=='promoteChatMember'||old.promoted_by!==id))fail(403,'Forbidden: protected administrator');
  let next;
  if(method==='banChatMember')next={status:'kicked',can_send_messages:false};
  else if(method==='unbanChatMember'){if(old.status!=='kicked'&&q.only_if_banned)return true;next={status:'left',can_send_messages:false}}
  else if(method==='restrictChatMember'){if(!present(old))bad('user is not a member');next={status:permitted?'member':'restricted',can_send_messages:permitted}}
  else if(method==='promoteChatMember'){
   if(!present(old))bad('user is not a member');
   const rights=Object.fromEntries(groupRights.map(k=>[k,q[k]===undefined?false:bool(q[k])]));
   if(kind!=='channel'&&(rights.can_post_messages||rights.can_edit_messages))bad('channel rights require channel');
   if(groupRights.some(k=>rights[k]&&!actor.rights?.[k]))fail(403,'Forbidden: cannot grant unowned rights');
   next=Object.values(rights).some(Boolean)?{status:'administrator',can_send_messages:true,rights,promoted_by:id}:{status:'member',can_send_messages:true};
  }else fail(404,'Not Found: method not implemented');
  changeMember(p,gid,uid,next,bot(p));return true;
 }
 return {bot:socialBot,control:socialControl,groupMessage,linked,reconcileSharedOwners,shareBusinessOwner(source,target,id){if(source.business?.owners?.[id])business(target).owners[id]=true}};
}
module.exports={create};
