'use strict';
const {createHmac,createHash}=require('node:crypto');
const {png,jpeg}=require('./photo.cjs');
function create(ctx){
 const {clone,fail,bad,textOK,nameOK,idOK,number,only,account,message,formatted,applyFormatted,enqueue,bot,userChat,markup,tokenFor,getStates,control:runControl,persist}=ctx;
 const activeScenarios=new Set();
 const payments=require('./payments.cjs').create(ctx);
 const social=require('./social.cjs').create(ctx);
 function urlOK(s){
  if(typeof s!=='string'||!/^http:\/\/127\.0\.0\.1:[1-9][0-9]{0,4}\/[A-Za-z0-9/_-]+$/.test(s))return false;
  try{const u=new URL(s);return +u.port>0&&+u.port<=65535&&!u.pathname.includes('//')&&!u.pathname.split('/').includes('..')}catch{return false}
 }
 function miniData(p,q){
  if(!idOK(q.user_id)||q.start_param!==undefined&&(typeof q.start_param!=='string'||!/^[A-Za-z0-9_-]{0,512}$/.test(q.start_param)))bad('invalid Mini App launch context');
  const date=q.auth_date??Math.floor(Date.now()/1000);if(!idOK(date)||date>253402300799)bad('invalid Mini App launch context');
  const u=account(p,q.user_id).user;
  const user={id:u.id,first_name:u.first_name,...(u.username?{username:u.username}:{}),...(u.language_code?{language_code:u.language_code}:{}),...(u.is_premium?{is_premium:true}:{})};
  const values={auth_date:String(date),user:JSON.stringify(user)};if(q.start_param)values.start_param=q.start_param;
  const data=Object.keys(values).sort().map(k=>k+'='+values[k]).join('\n');
  const secret=createHmac('sha256','WebAppData').update(tokenFor(p.bot.id)).digest();
  values.hash=createHmac('sha256',secret).update(data).digest('hex');
  return new URLSearchParams(Object.entries(values).sort()).toString();
 }
 function mini(p,route,q,method){
  if(route==='mini-app/allow'){
   if(method==='GET')return {url:p.miniAppAllowed};
   if(q.url!==''&&!urlOK(q.url))bad('invalid local Mini App destination');
   p.miniAppAllowed=q.url;return {url:q.url};
  }
  if(route==='mini-app/init-data')return {init_data:miniData(p,q)};
  if(route==='mini-app/launch'){
   if(!urlOK(q.url))bad('invalid Mini App launch parameters');
   const platform=q.platform??'web',scheme=q.color_scheme??'light',height=q.viewport_height??640,width=q.viewport_width??390;
   if(!['web','ios','android','tdesktop','macos'].includes(platform)||!['light','dark'].includes(scheme)||![height,width].every(n=>idOK(n)&&n<=4096))bad('invalid Mini App viewport or color scheme');
   if(!p.miniAppAllowed||q.url!==p.miniAppAllowed)fail(403,'Forbidden: Mini App destination is not authorized');
   const theme=scheme==='dark'?{bg_color:'#17212b',text_color:'#ffffff',hint_color:'#8b9bab',link_color:'#64b5ef',button_color:'#2481cc',button_text_color:'#ffffff',secondary_bg_color:'#232e3c'}:{bg_color:'#ffffff',text_color:'#17212b',hint_color:'#64748b',link_color:'#1677bd',button_color:'#2481cc',button_text_color:'#ffffff',secondary_bg_color:'#f1f5f9'};
   return {url:q.url,init_data:miniData(p,q),platform,color_scheme:scheme,theme_params:theme,viewport_height:height,viewport_width:width};
  }
  if(route==='mini-app/data'){
   if(!idOK(q.user_id)||typeof q.data!=='string'||!q.data||Buffer.byteLength(q.data)>4096||!nameOK(q.button_text))bad('invalid Web App data fixture');
   if(!p.miniAppAllowed||q.url!==p.miniAppAllowed)fail(403,'Forbidden: Mini App destination is not authorized');
   const a=account(p,q.user_id);if(a.blocked)fail(403,'Forbidden: virtual user has blocked bot');a.started=true;
   const m=message(p,a.user,userChat(a.user));m.web_app_data={data:q.data,button_text:q.button_text};enqueue(p,'message',m);return m;
  }
  if(route==='mini-app/storage'){
   const keyOK=k=>typeof k==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(k);
   const keysOK=Array.isArray(q.keys)&&q.keys.length>0&&q.keys.length<=128&&q.keys.every(keyOK)&&new Set(q.keys).size===q.keys.length;
   if(!idOK(q.user_id)||!['set','get','remove','get_keys'].includes(q.operation)||q.operation==='set'&&(!keyOK(q.key)||typeof q.value!=='string'||Array.from(q.value).length>4096||q.keys!==undefined)||['get','remove'].includes(q.operation)&&(!keysOK||q.key!==undefined||q.value!==undefined)||q.operation==='get_keys'&&[q.key,q.value,q.keys].some(x=>x!==undefined))bad('invalid CloudStorage operation');
   if(!p.miniAppAllowed||q.url!==p.miniAppAllowed)fail(403,'Forbidden: Mini App destination is not authorized');
   const a=account(p,q.user_id);if(a.blocked)fail(403,'Forbidden: virtual user has blocked bot');
   const items=p.miniAppStorage[q.user_id]??={};
   if(q.operation==='get')return Object.fromEntries(q.keys.filter(k=>Object.hasOwn(items,k)).map(k=>[k,items[k]]));
   if(q.operation==='get_keys')return Object.keys(items).sort();
   if(q.operation==='remove'){for(const k of q.keys)delete items[k];return true}
   if(!Object.hasOwn(items,q.key)&&Object.keys(items).length>=1024)fail(429,'Sandbox CloudStorage key capacity reached');
   let size=Buffer.byteLength(q.key)+Buffer.byteLength(q.value);
   for(const item of Object.values(p.miniAppStorage))for(const [k,v] of Object.entries(item))size+=Buffer.byteLength(k)+Buffer.byteLength(v);
   if(Object.hasOwn(items,q.key))size-=Buffer.byteLength(q.key)+Buffer.byteLength(items[q.key]);
   if(size>1048576)fail(429,'Sandbox CloudStorage byte capacity reached');items[q.key]=q.value;return true;
  }
  fail(404,'Unknown control method');
 }
 function scenario(p,route,q,method){
  if(method!=='POST')fail(405,'Method not allowed');
  const steps=q.steps;let matched=false,total=0;
  if(q.version!==1||!only(q,['version','steps'])||!Array.isArray(steps)||!steps.length||steps.length>32)bad('invalid scenario');
  for(const s of steps){
   if(!s||!only(s,['op','user_id','text','row','column','timeout_ms']))bad('invalid scenario');
   const uid=idOK(s.user_id),coords=Number.isInteger(s.row)&&s.row>=0&&Number.isInteger(s.column)&&s.column>=0;
   if(s.op==='send_message'||s.op==='expect_message'){
    if(!uid||!textOK(s.text)||s.row!==undefined||s.column!==undefined||s.op==='send_message'&&s.timeout_ms!==undefined)bad('invalid scenario');
    if(s.timeout_ms!==undefined){if(!Number.isInteger(s.timeout_ms)||s.timeout_ms<0||s.timeout_ms>2000)bad('invalid scenario');total+=s.timeout_ms}
    if(s.op==='expect_message')matched=true;
   }else if(s.op==='click_inline'){if(!matched||!coords||s.user_id!==undefined||s.text!==undefined||s.timeout_ms!==undefined)bad('invalid scenario')}
   else if(s.op==='press_reply'){if(!uid||!coords||s.text!==undefined||s.timeout_ms!==undefined)bad('invalid scenario')}
   else bad('invalid scenario');
  }
  if(total>10000)bad('invalid scenario');
  if(route==='scenarios/validate')return clone(q);
  return runScenario(p,steps);
 }
 async function runScenario(p,steps){
  if(activeScenarios.has(p.bot.id))fail(409,'Conflict: scenario already running');
  activeScenarios.add(p.bot.id);
  try{
  const reports=[];let cursor=p.nextMessage,last=0,passed=true;
  for(const [index,s] of steps.entries()){
   const r={index,op:s.op,passed:true};
   if(s.op==='send_message'){
    try{runControl(p,'messages',{user_id:s.user_id,text:s.text},'POST');persist();r.http_status=200}
    catch(e){r.code='action_failed';r.http_status=e.status??503}
   }else if(s.op==='expect_message'){
    const deadline=Date.now()+(s.timeout_ms??0);
    for(;;){
     const current=getStates()[p.bot.id];
     if(!current?.accounts[s.user_id]){r.code='user_not_found';break}
     const m=current.messages.find(m=>m.message_id>cursor&&m.chat.id===s.user_id&&m.from?.id===p.bot.id&&m.text===s.text);
     if(m){last=cursor=m.message_id;r.message_id=last;break}
     if(Date.now()>=deadline){r.code='message_not_found';break}
     await new Promise(resolve=>setTimeout(resolve,Math.min(10,deadline-Date.now())));
    }
   }else{
    try{
     if(s.op==='click_inline')runControl(p,'callbacks',{message_id:last,row:s.row,column:s.column},'POST');
     else runControl(p,'keyboards',{chat_id:s.user_id,row:s.row,column:s.column},'POST');
     persist();r.http_status=200;
    }catch(e){r.code='action_failed';r.http_status=e.status??503}
   }
   if(r.code){r.passed=false;passed=false}reports.push(r);if(!passed)break;
  }
  return {version:1,passed,steps:reports};
  }finally{activeScenarios.delete(p.bot.id)}
 }
 function profile(p,method,q){
  const m=method.match(/^(get|set)My(Name|Description|ShortDescription)$/);
  if(m){
   const field={Name:'name',Description:'description',ShortDescription:'short_description'}[m[2]],lang=q.language_code??'';
   if(typeof lang!=='string'||lang&&!/^[a-z]{2}$/.test(lang))bad('invalid language');
   const k=field+':'+lang;if(m[1]==='get')return {[field]:p.profile[k]??p.profile[field+':']??(field==='name'?p.bot.first_name:'')};
   const v=q[field]??'',limit={name:64,description:512,short_description:120}[field];
   if(typeof v!=='string'||Array.from(v).length>limit)bad('invalid bot profile value');
   if(v)p.profile[k]=v;else delete p.profile[k];return true;
  }
  if(['setMyCommands','getMyCommands','deleteMyCommands'].includes(method)){
   let scope=q.scope??{type:'default'};if(typeof scope==='string'){try{scope=JSON.parse(scope)}catch{bad('invalid scope')}}
   const lang=q.language_code??'';if(!['default','all_private_chats'].includes(scope?.type)||typeof lang!=='string'||lang&&!/^[a-z]{2}$/.test(lang))bad('invalid command scope');
   const k=scope.type+':'+lang;
   if(method==='getMyCommands')return clone(p.commands[k]??[]);
   if(method==='deleteMyCommands'){delete p.commands[k];return true}
   let commands=q.commands;if(typeof commands==='string'){try{commands=JSON.parse(commands)}catch{bad('invalid commands')}}
   if(!Array.isArray(commands)||commands.length>100||commands.some(c=>!c||!/^\w{1,32}$/.test(c.command)||c.command!==c.command.toLowerCase()||typeof c.description!=='string'||!c.description||Array.from(c.description).length>256)||new Set(commands.map(c=>c.command)).size!==commands.length)bad('invalid commands');
   p.commands[k]=clone(commands);return true;
  }
  return undefined;
 }
 function botCall(p,method,q){
  const socialResult=social.bot(p,method,q);if(socialResult!==undefined)return socialResult;
  const v=profile(p,method,q);if(v!==undefined)return v;
  const payment=payments.bot(p,method,q);if(payment!==undefined)return payment;
  return botExtended(p,method,q);
 }
 function control(p,route,q,method){
  const socialResult=social.control(p,route,q,method);if(socialResult!==undefined)return socialResult;
  if(route.startsWith('mini-app/'))return mini(p,route,q,method);
  if(route.startsWith('scenarios/'))return scenario(p,route,q,method);
  if(route.startsWith('payments/'))return payments.control(p,route,q,method);
  if(route==='bot-profile'){
   if(method!=='POST')fail(405,'Method not allowed');
   const lang=q.language_code??'',scope=q.scope||'default';
   if(lang&&!/^[a-z]{2}$/.test(lang)||!['default','all_private_chats'].includes(scope))bad('invalid profile request');
   if(q.action==='profile'){
    const fields={name:64,description:512,short_description:120};
    for(const [k,n] of Object.entries(fields)){if(typeof q[k]!=='string'||Array.from(q[k]).length>n)bad('invalid profile overrides')}
    for(const k of Object.keys(fields)){const key=k+':'+lang;if(q[k])p.profile[key]=q[k];else delete p.profile[key]}
   }else if(q.action==='commands'){
    profile(p,'setMyCommands',{commands:q.commands,scope:{type:scope},language_code:lang});
   }else if(q.action==='delete_commands')delete p.commands[scope+':'+lang];
   else if(q.action!=='read')bad('invalid profile action');
   const out={bot_id:p.bot.id,username:p.bot.username,language_code:lang,scope,commands:clone(p.commands[scope+':'+lang]??[])};
   for(const k of ['name','description','short_description']){
    out[k]=p.profile[k+':'+lang]??'';
    out['effective_'+k]=p.profile[k+':'+lang]??p.profile[k+':']??(k==='name'?p.bot.first_name:'');
   }
   return out;
  }
  if(route==='api-traces')return [];
  return controlExtended(p,route,q,method);
 }
 function digest(v){return createHash('sha256').update(v).digest('hex')}
 function photoSize(data){
  let width,height;
  if(data.length>=33&&data.subarray(0,8).equals(Buffer.from('89504e470d0a1a0a','hex'))){
   try{({width,height}=png(data))}catch{bad('invalid or unsupported photo')}
  }else if(data.length>=4&&data[0]===255&&data[1]===216){
   try{({width,height}=jpeg(data))}catch{bad('invalid or unsupported photo')}
  }
  if(!width||!height||width>4096||height>4096||width*height>4000000)bad('invalid or unsupported photo');
  return {width,height};
 }
 const mediaMethods={sendDocument:'document',sendPhoto:'photo',sendVideo:'video',sendAudio:'audio',sendVoice:'voice',sendAnimation:'animation',sendVideoNote:'video_note',sendSticker:'sticker'};
 const typedFields={video:['duration','width','height'],audio:['duration','performer','title'],voice:['duration'],animation:['duration','width','height'],video_note:['duration','length'],sticker:['emoji']};
 function mediaKind(data,kind){
  const ascii=(start,end)=>data.subarray(start,end).toString('ascii');
  const mp4=ascii(4,8)==='ftyp',webm=data.subarray(0,4).equals(Buffer.from('1a45dfa3','hex'));
  const mp3=ascii(0,3)==='ID3'||data[0]===0xff&&(data[1]&0xe0)===0xe0;
  const gif=['GIF87a','GIF89a'].includes(ascii(0,6)),ogg=ascii(0,4)==='OggS';
  const webp=ascii(0,4)==='RIFF'&&ascii(8,12)==='WEBP';
  const png=data.subarray(0,8).equals(Buffer.from('89504e470d0a1a0a','hex'));
  const tgs=data[0]===0x1f&&data[1]===0x8b;
  const mime=({video:mp4?'video/mp4':webm?'video/webm':null,
   audio:mp3?'audio/mpeg':mp4?'audio/mp4':null,voice:ogg?'audio/ogg':mp3?'audio/mpeg':mp4?'audio/mp4':null,
   animation:gif?'image/gif':mp4?'video/mp4':null,video_note:mp4?'video/mp4':null,
   sticker:webp?'image/webp':png?'image/png':tgs?'application/x-tgsticker':webm?'video/webm':null})[kind];
  if(!mime)bad('invalid or unsupported media type');
  return mime;
 }
 function typedMedia(kind,q,data,metadata){
  const mime=mediaKind(data,kind),out={file_id:metadata.file_id,file_unique_id:metadata.file_unique_id,file_size:metadata.file_size};
  for(const key of typedFields[kind]){
   if(['performer','title','emoji'].includes(key)){
    if(q[key]!==undefined){if(typeof q[key]!=='string'||Array.from(q[key]).length>256)bad('invalid media metadata');out[key]=q[key]}
   }else{
    const value=number(q[key]);if(!Number.isSafeInteger(value)||value<0||value>2147483647)bad('invalid media metadata');
    out[key]=value;
   }
  }
  if(['video','audio','animation'].includes(kind))out.file_name=metadata.file_name;
  if(!['video_note','sticker'].includes(kind))out.mime_type=mime;
  if(kind==='sticker')Object.assign(out,{type:'regular',width:0,height:0,is_animated:mime==='application/x-tgsticker',is_video:mime==='video/webm'});
  return out;
 }
 function media(p,kind,q,incoming){
  const allowed=[incoming?'user_id':'chat_id',kind,'_files',...(['sticker','video_note'].includes(kind)?[]:['caption','parse_mode','caption_entities']),...(typedFields[kind]??[])];
  if(q.method!==undefined){
   if(incoming||!q._files||typeof q.method!=='string'||mediaMethods[Object.keys(mediaMethods).find(method=>method.toLowerCase()===q.method.toLowerCase())]!==kind)bad('invalid multipart method');
   allowed.push('method');
  }
  if(!only(q,allowed))bad('unsupported document parameter');
  const id=number(incoming?q.user_id:q.chat_id,incoming?100001:0),a=account(p,id);
  if(a.blocked||!incoming&&!a.started)fail(403,'Forbidden: virtual chat inaccessible');
  const caption=formatted(q,'caption');
  if(['sticker','video_note'].includes(kind)&&caption.text)bad('unsupported media caption');
  const files=q._files??{},ref=q[kind];let file=Object.hasOwn(files,kind)?files[kind]:undefined,stored;
  if(Object.keys(files).length){
   if(Object.keys(files).length!==1)bad('invalid document upload');
   if(file&&ref!==undefined)bad('invalid document source');
   if(!file){
    if(typeof ref!=='string'||!/^attach:\/\/[A-Za-z0-9_-]{1,128}$/.test(ref)||!Object.hasOwn(files,ref.slice(9)))bad('invalid document source');
    file=files[ref.slice(9)];
   }
  }
  p.documents??={};
  if(file){
   const data=Buffer.from(file.data,'base64'),name=file.name;
   if(!data.length||data.length>1048576||!name||name==='.'||name==='..'||Buffer.byteLength(name)>255||/[\/\\:\x00-\x1f\x7f]/.test(name))bad('invalid document upload');
   const unique='sandbox-unique-'+digest(data);
   let id='sandbox-doc-'+digest(p.bot.id+':'+unique+':'+name);
   let mime=data.subarray(0,8).equals(Buffer.from('89504e470d0a1a0a','hex'))?'image/png':data[0]===255&&data[1]===216?'image/jpeg':data.includes(0)?'application/octet-stream':'text/plain; charset=utf-8';
   const metadata={file_id:id,file_unique_id:unique,file_name:name,mime_type:mime,file_size:data.length};
   let photo;
   if(kind==='photo'){
    const dims=photoSize(data);id='sandbox-photo-'+digest('photo:'+p.bot.id+':'+unique);metadata.file_id=id;
    photo={file_id:id,file_unique_id:unique,...dims,file_size:data.length};
   }
   if(Object.hasOwn(typedFields,kind)){
    id='sandbox-doc-'+digest(kind+':'+p.bot.id+':'+unique+':'+name);
    metadata.file_id=id;metadata.mime_type=mediaKind(data,kind);
    stored={metadata,data:file.data,kind,media:typedMedia(kind,q,data,metadata)};
   }else stored={metadata,data:file.data,...(photo?{photo}:{})};
   if(!p.documents[id]&&(Object.keys(p.documents).length>=256||Object.values(p.documents).reduce((n,d)=>n+Buffer.from(d.data,'base64').length,data.length)>8388608))fail(429,'Sandbox document capacity reached');
  }else{
   stored=typeof ref==='string'&&Object.hasOwn(p.documents,ref)?p.documents[ref]:undefined;
   if(incoming||!stored||(stored.kind??(stored.photo?'photo':'document'))!==kind)bad('unknown or mismatched media file_id');
  }
  p.documents[stored.metadata.file_id]=stored;
  if(incoming)a.started=true;
  const m=message(p,incoming?a.user:bot(p),userChat(a.user));
  if(stored.photo)m.photo=[clone(stored.photo)];else if(stored.kind){m[stored.kind]=clone(stored.media);if(stored.kind==='animation')m.document=clone(stored.metadata)}else m.document=clone(stored.metadata);
  if(caption.text)applyFormatted(m,caption,'caption');
  if(incoming)enqueue(p,'message',m);
  return m;
 }
 function mediaGroup(p,q,incoming){
  const allowed=[incoming?'user_id':'chat_id','media','_files'];
  if(q.method!==undefined){if(incoming||!q._files||typeof q.method!=='string'||q.method.toLowerCase()!=='sendmediagroup')bad('invalid multipart method');allowed.push('method')}
  if(!only(q,allowed))bad('unsupported media group parameter');
  let items=q.media;if(typeof items==='string'){try{items=JSON.parse(items)}catch{bad('invalid media group')}}
  if(!Array.isArray(items)||items.length<2||items.length>10)bad('invalid media group');
  const first=items[0]?.type,files=q._files??{},used=new Set(),result=[];
  const kinds=['photo','video'].includes(first)?['photo','video']:[first];
  if(!['photo','video','audio','document'].includes(first))bad('invalid media group');
  const group='sandbox-album-'+p.bot.id+'-'+(p.nextMessage+1),updates=p.updates.length;
  for(const item of items){
   const kind=item?.type;
   if(!item||!kinds.includes(kind)||!only(item,['type','media','caption','parse_mode','caption_entities',...(typedFields[kind]??[])])||typeof item.media!=='string')bad('invalid media group');
   const args={[incoming?'user_id':'chat_id']:incoming?q.user_id:q.chat_id,caption:item.caption,parse_mode:item.parse_mode,caption_entities:item.caption_entities};
   for(const field of typedFields[kind]??[])if(Object.hasOwn(item,field))args[field]=item[field];
   if(item.media.startsWith('attach://')){
    const name=item.media.slice(9);if(!/^[A-Za-z0-9_-]{1,128}$/.test(name)||!files[name])bad('invalid media attachment');
    used.add(name);args._files={[kind]:files[name]};
   }else{if(incoming)bad('invalid media attachment');args[kind]=item.media}
   const m=media(p,kind,args,incoming);m.media_group_id=group;result.push(m);
  }
  if(used.size!==Object.keys(files).length)bad('unused media attachment');
  if(incoming){p.updates.splice(updates);p.nextUpdate-=result.length;for(const m of result)enqueue(p,'message',m)}
  return result;
 }
 function botExtended(p,method,q){
  if(Object.hasOwn(mediaMethods,method))return media(p,mediaMethods[method],q,false);
  if(method==='sendMediaGroup')return mediaGroup(p,q,false);
  if(method==='getFile'){
   const d=Object.keys(q).length===1&&typeof q.file_id==='string'&&p.documents&&Object.hasOwn(p.documents,q.file_id)?p.documents[q.file_id]:undefined;if(!d)bad('unknown file_id');
   const {file_id,file_unique_id,file_size}=d.metadata;
   return {file_id,file_unique_id,file_size,file_path:(d.photo?'photos/':'documents/')+file_id};
  }
  if(method==='editMessageCaption'){
   const m=p.messages.find(m=>m.chat.id===number(q.chat_id)&&m.message_id===number(q.message_id));
   if(!m||!m.from.is_bot||!m.document&&!m.photo&&!m.video&&!m.audio&&!m.voice&&!m.animation)bad('caption cannot be edited');
   const caption=formatted(q,'caption');if(caption.text===(m.caption??'')&&JSON.stringify(m.caption_entities??[])===JSON.stringify(caption.entities))bad('invalid caption');
   const n=clone(m);applyFormatted(n,caption,'caption');n.edit_date=Math.floor(Date.now()/1000);p.messages[p.messages.indexOf(m)]=n;return n;
  }
  fail(404,'Not Found: method not implemented');
 }
 function controlExtended(p,route,q,method){
  if(route==='documents'||route==='photos')return media(p,route==='photos'?'photo':'document',q,true);
  if(route==='media-groups')return mediaGroup(p,q,true);
  fail(404,'Unknown control method');
 }
 return {bot:botCall,control,socialBot:social.bot,socialGroup:social.groupMessage,linkedGroups:social.linked,shareBusinessOwner:social.shareBusinessOwner,reconcileSharedOwners:social.reconcileSharedOwners,isRunning:()=>activeScenarios.size>0};
}
module.exports={create};
