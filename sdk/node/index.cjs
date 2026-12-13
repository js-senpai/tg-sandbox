'use strict';
const {spawn}=require('node:child_process');
const {resolve}=require('node:path');
const http=require('node:http');
const {randomBytes}=require('node:crypto');

function validate(config){
 if(!config||config.protocol_version!==1||typeof config.api_root!=='string'||!/^http:\/\/127\.0\.0\.1:[1-9][0-9]{0,4}$/.test(config.api_root)||Number(config.api_root.split(':').at(-1))>65535||typeof config.bot_token!=='string'||!/^1234[0-9]{2}:[a-f0-9]{48}$/.test(config.bot_token)||Number(config.bot_token.split(':')[0])<123456||Number(config.bot_token.split(':')[0])>123487||typeof config.control_key!=='string'||!config.control_key||config.control_key.length>256||/[^!-~]/.test(config.control_key)||/\s/.test(config.api_root)||/\s/.test(config.bot_token))throw Error('Invalid local sandbox configuration');
 return Object.freeze({protocol_version:1,api_root:config.api_root,bot_token:config.bot_token,control_key:config.control_key});
}
function request(root,path,body,key,{contentType,raw=false}={}){
 return new Promise((resolve,reject)=>{
  const data=body===undefined?null:contentType?body:Buffer.from(JSON.stringify(body));
  const req=http.request(root+path,{method:data?'POST':'GET',agent:false,headers:{...(key?{Authorization:'Bearer '+key}:{}),...(data?{'Content-Type':contentType||'application/json','Content-Length':data.length}:{})}},res=>{
   let size=0;const chunks=[];
   res.on('data',chunk=>{size+=chunk.length;if(size>(raw?1048576:64*1024*1024)){res.destroy();reject(Error('Sandbox response too large'));return}chunks.push(chunk)});
   res.on('error',()=>reject(Error('Sandbox response failed')));
   res.on('end',()=>{
    try{if(raw){if(res.statusCode!==200)throw Error('Sandbox request failed (HTTP '+res.statusCode+')');if(res.headers['content-type']!=='application/octet-stream'||!res.complete)throw Error('Invalid sandbox file response');resolve(Buffer.concat(chunks));return}const json=JSON.parse(Buffer.concat(chunks).toString('utf8'));if(res.statusCode!==200||json.ok!==true){const e=Error('Sandbox request failed (HTTP '+res.statusCode+')');e.status=res.statusCode;const retry=json?.parameters?.retry_after;if(res.statusCode===429&&Number.isSafeInteger(retry)&&retry>=1&&retry<=60)e.retryAfter=retry;throw e;}resolve(json.result)}
    catch(e){reject(e instanceof SyntaxError?Error('Invalid sandbox response'):e)}
   });
  });
  const timer=setTimeout(()=>req.destroy(Error('Sandbox request timed out')),65000);
  req.on('close',()=>clearTimeout(timer));req.on('error',()=>reject(Error('Local sandbox connection failed')));
  req.end(data||undefined);
 });
}
function bundledBinary(){
 const suffix=process.platform==='win32'?'.exe':'';
 const name='@tg-sandbox/runtime-'+process.platform+'-'+process.arch;
 try{return require.resolve(name+'/bin/sandbox'+suffix)}catch{throw Error('No bundled runtime for this platform; provide an explicit executable path')}
}
function terminate(child){
 return new Promise(resolve=>{
  if(!child||child.exitCode!==null||child.signalCode!==null){resolve();return}
  let timer;const finish=()=>{clearTimeout(timer);resolve()};child.once('close',finish);
  timer=setTimeout(()=>{try{child.kill('SIGKILL')}catch{}},5000);
  try{child.kill('SIGTERM')}catch{finish()}
 });
}
function startup(child,timeout){
 return new Promise((resolve,reject)=>{
  let output='',settled=false;
  const finish=(err,value)=>{if(settled)return;settled=true;clearTimeout(timer);child.stdout.off('data',onData);child.off('close',onClose);if(err)reject(err);else resolve(value)};
  const onClose=()=>finish(Error('Sandbox exited before startup'));
  const onData=chunk=>{output+=chunk;if(output.length>8192){finish(Error('Invalid sandbox startup record'));return}const i=output.indexOf('\n');if(i>=0){try{finish(null,validate(JSON.parse(output.slice(0,i))))}catch{finish(Error('Invalid sandbox startup record'))}}};
  const timer=setTimeout(()=>finish(Error('Sandbox startup timed out')),timeout);
  child.stdout.setEncoding('utf8');child.stdout.on('data',onData);child.once('close',onClose);child.on('error',()=>finish(Error('Unable to start sandbox executable')));
 });
}
function multipartFiles(files,fields){
 const boundary='sandbox-'+randomBytes(24).toString('hex');
 const chunks=[];
 for(const [key,value] of Object.entries(fields)){
  if(value===undefined)continue;
  chunks.push(Buffer.from('--'+boundary+'\r\nContent-Disposition: form-data; name="'+key+'"\r\n\r\n'+String(value)+'\r\n'));
 }
 for(const {kind,bytes,filename} of files){
  if(!(bytes instanceof Uint8Array)||bytes.length<1||bytes.length>1048576)throw Error('Invalid media bytes');
  if(typeof filename!=='string'||!filename||filename==='.'||filename==='..'||Buffer.byteLength(filename)>255||/[\x00-\x1f\x7f"\\/:]/.test(filename))throw Error('Invalid media filename');
  chunks.push(Buffer.from('--'+boundary+'\r\nContent-Disposition: form-data; name="'+kind+'"; filename="'+filename+'"\r\nContent-Type: application/octet-stream\r\n\r\n'),Buffer.from(bytes),Buffer.from('\r\n'));
 }
 chunks.push(Buffer.from('--'+boundary+'--\r\n'));
 return {data:Buffer.concat(chunks),contentType:'multipart/form-data; boundary='+boundary};
}
function multipart(kind,bytes,filename,fields){return multipartFiles([{kind,bytes,filename}],fields)}
function albumParts(items,incoming){
 if(!Array.isArray(items)||items.length<2||items.length>10)throw Error('Invalid media group size');
 const files=[],media=[];
 let groupKind;
 for(const item of items){
  if(!item||typeof item!=='object'||!['photo','document'].includes(item.type)||groupKind&&item.type!==groupKind)throw Error('Invalid media group type');
  groupKind=item.type;
  for(const key of Object.keys(item))if(!['type','bytes','filename','fileId','caption'].includes(key))throw Error('Invalid media group field');
  let ref;
  if(item.fileId!==undefined){
   if(incoming||item.bytes!==undefined||item.filename!==undefined)throw Error('Invalid media group source');
   ref=localFileId(item.fileId);
  }else{
   const kind='file'+files.length;
   files.push({kind,bytes:item.bytes,filename:item.filename});
   ref='attach://'+kind;
  }
  media.push({type:item.type,media:ref,caption:mediaCaption(item.caption)});
 }
 return {files,media};
}
function mediaCaption(caption){if(caption!==undefined&&(typeof caption!=='string'||Array.from(caption).length>1024))throw Error('Invalid media caption');return caption}
function localFileId(id){if(typeof id!=='string'||!/^sandbox-(doc|photo)-[a-f0-9]{64}$/.test(id))throw Error('Invalid local file ID');return id}
function filePath(info,id){const folder=id.startsWith('sandbox-photo-')?'photos/':'documents/';if(!info||info.file_id!==id||info.file_path!==folder+id||!Number.isSafeInteger(info.file_size)||info.file_size<1||info.file_size>1048576)throw Error('Invalid sandbox file metadata');return info.file_path}
function groupId(value){if(!Number.isSafeInteger(value)||value>=0)throw Error('Invalid group ID');return value}
function positiveId(value){if(!Number.isSafeInteger(value)||value<1)throw Error('Invalid positive ID');return value}
function enabledFlag(value){if(typeof value!=='boolean')throw Error('Invalid enabled flag');return value}
function connectionId(value){if(typeof value!=='string'||!value||value.length>256)throw Error('Invalid business connection ID');return value}
class Sandbox {
 #child;#closed=false;#config;
 constructor(config,child){this.#config=validate(config);this.#child=child}
 get config(){return this.#config}
 get token(){return this.#config.bot_token}
 get botId(){return Number(this.token.split(':')[0])}
 #control(path){return '/sandbox/v1'+(this.botId===123456?'':'/bots/'+this.botId)+path}
 get apiRoot(){return this.#config.api_root}
 get studioUrl(){return this.apiRoot+'/studio/'}
 get adapters(){this.#ensure();return {telegraf:()=>({telegram:{apiRoot:this.apiRoot}}),grammy:()=>({client:{apiRoot:this.apiRoot}})}}
 static async start({binary,timeout=10000,databasePath}={}){
  if(binary===undefined)binary=bundledBinary();
  if(typeof binary!=='string'||!binary||!Number.isFinite(timeout)||timeout<=0)throw Error('An executable path and positive startup timeout are required');
  if(databasePath!==undefined&&(typeof databasePath!=='string'||!databasePath))throw Error('Invalid database path');
  const args=['-port','0','-json',...(databasePath===undefined?[]:['-db',resolve(databasePath)])];
  const child=spawn(resolve(binary),args,{stdio:['ignore','pipe','ignore'],windowsHide:true,shell:false});
  try{const config=await startup(child,timeout);child.stdout.resume();const sandbox=new Sandbox(config,child);await sandbox.#verify();return sandbox}
  catch(e){await terminate(child);throw e}
 }
 static async attach(config){const s=new Sandbox(config);await s.#verify();return s}
 #ensure(){if(this.#closed)throw Error('Sandbox client is closed')}
 async #verify(){const h=await request(this.apiRoot,'/health');if(h?.status!=='ready'||h.protocol_version!==1)throw Error('Sandbox protocol mismatch');const bot=await this.botApi('getMe');if(bot?.is_bot!==true)throw Error('Invalid sandbox bot');await this.messages()}
 async botApi(method,params={}){this.#ensure();if(typeof method!=='string'||! /^[A-Za-z][A-Za-z0-9]*$/.test(method))throw Error('Invalid Bot API method');return request(this.apiRoot,'/bot'+this.token+'/'+method,params)}
 async listFaults(){this.#ensure();return request(this.apiRoot,this.#control('/faults'),undefined,this.config.control_key)}
 async setFault(rule){this.#ensure();if(!rule||typeof rule!=='object'||Array.isArray(rule))throw Error('Invalid fault rule');return request(this.apiRoot,this.#control('/faults'),rule,this.config.control_key)}
 async clearFaults(){this.#ensure();return request(this.apiRoot,this.#control('/faults'),{clear:true},this.config.control_key)}
 async #snapshot(action,name){this.#ensure();return request(this.apiRoot,this.#control('/snapshots'),action===undefined?undefined:{action,name},this.config.control_key)}
 async listSnapshots(){return this.#snapshot()}
 async createSnapshot(name){return this.#snapshot('create',name)}
 async restoreSnapshot(name){return this.#snapshot('restore',name)}
 async deleteSnapshot(name){return this.#snapshot('delete',name)}
 async validateScenario(plan){this.#ensure();if(!plan||typeof plan!=='object'||Array.isArray(plan))throw Error('Invalid scenario plan');return request(this.apiRoot,this.#control('/scenarios/validate'),plan,this.config.control_key)}
 async importScenario(document){this.#ensure();if(typeof document!=='string'||Buffer.byteLength(document,'utf8')>65536)throw Error('Invalid scenario document');return request(this.apiRoot,this.#control('/scenarios/validate'),Buffer.from(document,'utf8'),this.config.control_key,{contentType:'application/json'})}
 async exportScenario(plan){return JSON.stringify(await this.validateScenario(plan),null,2)+'\n'}
 async runScenario(plan){this.#ensure();if(!plan||typeof plan!=='object'||Array.isArray(plan))throw Error('Invalid scenario plan');return request(this.apiRoot,this.#control('/scenarios/run'),plan,this.config.control_key)}
 async sendMessage(text,userId){this.#ensure();return request(this.apiRoot,this.#control('/messages'),{text,...(userId===undefined?{}:{user_id:userId})},this.config.control_key)}
 async createUser(profile){this.#ensure();return request(this.apiRoot,this.#control('/users'),profile,this.config.control_key)}
 async attachUser(userId,sourceBotId){this.#ensure();if(!Number.isSafeInteger(userId)||userId<1||!Number.isSafeInteger(sourceBotId)||sourceBotId<1)throw Error('Invalid user or source bot ID');return request(this.apiRoot,this.#control('/users/'+userId+'/attach'),{source_bot_id:sourceBotId},this.config.control_key)}
 async users(){this.#ensure();return request(this.apiRoot,this.#control('/users'),undefined,this.config.control_key)}
 async updateUserSettings(userId,settings){this.#ensure();if(!Number.isSafeInteger(userId)||userId<1)throw Error('Invalid user ID');return request(this.apiRoot,this.#control('/users/'+userId+'/settings'),settings,this.config.control_key)}
 async clickButton(messageId,row,column){this.#ensure();return request(this.apiRoot,this.#control('/callbacks'),{message_id:messageId,row,column},this.config.control_key)}
 async callbacks(){this.#ensure();return request(this.apiRoot,this.#control('/callbacks'),undefined,this.config.control_key)}
 async replyKeyboard(chatId){this.#ensure();if(!Number.isSafeInteger(chatId)||chatId<1)throw Error('Invalid chat ID');return request(this.apiRoot,this.#control('/keyboards?chat_id='+chatId),undefined,this.config.control_key)}
 async pressReplyButton(chatId,row,column){this.#ensure();return request(this.apiRoot,this.#control('/keyboards'),{chat_id:chatId,row,column},this.config.control_key)}
 async messages(chatId){this.#ensure();if(chatId!==undefined&&(!Number.isSafeInteger(chatId)||chatId===0))throw Error('Invalid chat ID');return request(this.apiRoot,this.#control('/messages')+(chatId===undefined?'':'?chat_id='+chatId),undefined,this.config.control_key)}
 async #group(path='',body){this.#ensure();return request(this.apiRoot,this.#control('/groups'+path),body,this.config.control_key)}
 async createGroup(title,type,ownerId){if(typeof title!=='string'||!title.trim()||!['group','supergroup','channel'].includes(type))throw Error('Invalid group profile');return this.#group('',{title,type,owner_id:positiveId(ownerId)})}
 async groups(){return this.#group()}
 async group(chatId){return this.#group('/'+groupId(chatId))}
 async attachGroup(chatId,botId){return this.#group('/'+groupId(chatId)+'/attach',{bot_id:positiveId(botId)})}
 async setGroupMember(chatId,userId,status,{canSendMessages,rights}={}){if(!['member','administrator','left'].includes(status))throw Error('Invalid group member status');return this.#group('/'+groupId(chatId)+'/members',{user_id:positiveId(userId),status,...(canSendMessages===undefined?{}:{can_send_messages:enabledFlag(canSendMessages)}),...(rights===undefined?{}:{rights})})}
 async groupPrivacy(){return this.#group('/privacy')}
 async setGroupPrivacy(enabled){return this.#group('/privacy',{enabled:enabledFlag(enabled)})}
 async injectGroupMessage(chatId,userId,text,{replyToMessageId}={}){return this.#group('/'+groupId(chatId)+'/messages',{user_id:positiveId(userId),text,...(replyToMessageId===undefined?{}:{reply_to_message_id:positiveId(replyToMessageId)})})}
 async editGroupMessage(chatId,userId,messageId,text){return this.#group('/'+groupId(chatId)+'/edit',{user_id:positiveId(userId),message_id:positiveId(messageId),text})}
 async #business(path,body){this.#ensure();return request(this.apiRoot,this.#control('/business/'+path),body,this.config.control_key)}
 async setBusinessEligibility(enabled){return this.#business('eligibility',{enabled:enabledFlag(enabled)})}
 async businessEligibility(){return this.#business('eligibility')}
 async setBusinessAccount(userId,enabled){return this.#business('accounts',{user_id:positiveId(userId),enabled:enabledFlag(enabled)})}
 async businessAccounts(){return this.#business('accounts')}
 async setBusinessConnection(userId,enabled,rights){return this.#business('connections',{user_id:positiveId(userId),is_enabled:enabledFlag(enabled),...(rights===undefined?{}:{rights})})}
 async businessConnections(){return this.#business('connections')}
 async selectBusinessChat(id,chatId,enabled=true){return this.#business('chats',{business_connection_id:connectionId(id),chat_id:positiveId(chatId),enabled:enabledFlag(enabled)})}
 async businessChats(){return this.#business('chats')}
 async injectBusinessMessage(id,chatId,text){return this.#business('messages',{business_connection_id:connectionId(id),chat_id:positiveId(chatId),text})}
 async businessMessages(id){return this.#business('messages?business_connection_id='+encodeURIComponent(connectionId(id)))}
 async editBusinessCustomerMessage(id,chatId,messageId,text){return this.#business('edit',{business_connection_id:connectionId(id),chat_id:positiveId(chatId),message_id:positiveId(messageId),text})}
 async deleteBusinessCustomerMessages(id,chatId,messageIds){return this.#business('delete',{business_connection_id:connectionId(id),chat_id:positiveId(chatId),message_ids:messageIds})}
 async businessReads(id){return this.#business('reads?business_connection_id='+encodeURIComponent(connectionId(id)))}
 async businessClock(){return this.#business('clock')}
 async advanceBusinessClock(seconds){return this.#business('clock',{advance_seconds:positiveId(seconds)})}
 async allowWebhook(url){this.#ensure();if(typeof url!=='string')throw Error('Invalid webhook URL');return request(this.apiRoot,this.#control('/webhook/allow'),{url},this.config.control_key)}
 async webhookAuthorization(){this.#ensure();return request(this.apiRoot,this.#control('/webhook/allow'),undefined,this.config.control_key)}
 async setWebhook(url,options={}){if(typeof url!=='string'||!url||!options||typeof options!=='object'||Array.isArray(options))throw Error('Invalid webhook configuration');return this.botApi('setWebhook',{...options,url})}
 async webhookInfo(){return this.botApi('getWebhookInfo')}
 async deleteWebhook(dropPendingUpdates=false){return this.botApi('deleteWebhook',{drop_pending_updates:enabledFlag(dropPendingUpdates)})}
 async #media(kind,bytes,filename,fields,incoming){this.#ensure();const {data,contentType}=multipart(kind,bytes,filename,fields);const path=incoming?this.#control('/'+(kind==='photo'?'photos':'documents')):'/bot'+this.token+'/'+(kind==='photo'?'sendPhoto':'sendDocument');return request(this.apiRoot,path,data,incoming?this.config.control_key:undefined,{contentType})}
 async injectDocument(bytes,filename,{userId,caption}={}){return this.#media('document',bytes,filename,{user_id:userId===undefined?undefined:positiveId(userId),caption:mediaCaption(caption)},true)}
 async injectPhoto(bytes,filename,{userId,caption}={}){return this.#media('photo',bytes,filename,{user_id:userId===undefined?undefined:positiveId(userId),caption:mediaCaption(caption)},true)}
 async sendDocument(chatId,bytes,filename,{caption}={}){return this.#media('document',bytes,filename,{chat_id:positiveId(chatId),caption:mediaCaption(caption)},false)}
 async sendPhoto(chatId,bytes,filename,{caption}={}){return this.#media('photo',bytes,filename,{chat_id:positiveId(chatId),caption:mediaCaption(caption)},false)}
 async getFile(id){return this.botApi('getFile',{file_id:localFileId(id)})}
 async downloadFile(id){this.#ensure();const info=await this.getFile(id);const path=filePath(info,id);const bytes=await request(this.apiRoot,'/file/bot'+this.token+'/'+path,undefined,undefined,{raw:true});if(bytes.length!==info.file_size)throw Error('Incomplete sandbox file');return bytes}
 async #album(items,fields,incoming){this.#ensure();const {files,media}=albumParts(items,incoming);if(!files.length)return this.botApi('sendMediaGroup',{...fields,media});const {data,contentType}=multipartFiles(files,{...fields,media:JSON.stringify(media)});const path=incoming?this.#control('/media-groups'):'/bot'+this.token+'/sendMediaGroup';return request(this.apiRoot,path,data,incoming?this.config.control_key:undefined,{contentType})}
 async injectMediaGroup(items,{userId}={}){return this.#album(items,{user_id:userId===undefined?undefined:positiveId(userId)},true)}
 async sendMediaGroup(chatId,items){return this.#album(items,{chat_id:positiveId(chatId)},false)}
 async #miniApp(path,body){this.#ensure();return request(this.apiRoot,this.#control('/mini-app/'+path),body,this.config.control_key)}
 async miniAppInitData(userId,{authDate,startParam}={}){return this.#miniApp('init-data',{user_id:positiveId(userId),auth_date:authDate,start_param:startParam})}
 async allowMiniApp(url){if(typeof url!=='string')throw Error('Invalid Mini App URL');return this.#miniApp('allow',{url})}
 async submitMiniAppData(userId,url,data,buttonText){return this.#miniApp('data',{user_id:positiveId(userId),url,data,button_text:buttonText})}
 async miniAppStorage(userId,url,operation){if(!operation||typeof operation!=='object'||Array.isArray(operation))throw Error('Invalid CloudStorage operation');return this.#miniApp('storage',{...operation,user_id:positiveId(userId),url})}
 async miniAppAuthorization(){return this.#miniApp('allow')}
 async miniAppLaunch(userId,url,{authDate,startParam,platform,colorScheme,viewportHeight,viewportWidth}={}){if(typeof url!=='string')throw Error('Invalid Mini App URL');return this.#miniApp('launch',{user_id:positiveId(userId),url,auth_date:authDate,start_param:startParam,platform,color_scheme:colorScheme,viewport_height:viewportHeight,viewport_width:viewportWidth})}
 async #payments(path,body){this.#ensure();return request(this.apiRoot,this.#control('/payments/'+path),body,this.config.control_key)}
 async starsBalance(userId){return this.#payments('balance?user_id='+positiveId(userId))}
 async setStarsBalance(userId,balance){if(!Number.isSafeInteger(balance)||balance<0||balance>1000000000)throw Error('Invalid Stars balance');return this.#payments('balance',{user_id:positiveId(userId),balance})}
 async sendStarsInvoice(userId,{title,description,payload,label,amount,startParameter}={}){return this.botApi('sendInvoice',{chat_id:positiveId(userId),title,description,payload,currency:'XTR',provider_token:'',prices:[{label,amount}],start_parameter:startParameter})}
 async createStarsInvoiceLink({title,description,payload,label,amount,subscriptionPeriod}={}){if(subscriptionPeriod!==undefined&&subscriptionPeriod!==2592000)throw Error('Invalid subscription period');return this.botApi('createInvoiceLink',{title,description,payload,currency:'XTR',provider_token:'',prices:[{label,amount}],subscription_period:subscriptionPeriod})}
 async checkoutInvoiceLink(userId,link,appUrl){return this.#payments('link-checkout',{user_id:positiveId(userId),link,app_url:appUrl})}
 async invoiceLinkStatus(userId,messageId,queryId,appUrl){return this.#payments('link-status',{user_id:positiveId(userId),message_id:positiveId(messageId),query_id:queryId,app_url:appUrl})}
 async checkoutInvoice(userId,messageId){return this.#payments('checkout',{user_id:positiveId(userId),message_id:positiveId(messageId)})}
 async answerPreCheckout(id,ok,errorMessage){if(typeof id!=='string'||!id)throw Error('Invalid checkout ID');return this.botApi('answerPreCheckoutQuery',{pre_checkout_query_id:id,ok:enabledFlag(ok),error_message:errorMessage})}
 async myStarBalance(){return this.botApi('getMyStarBalance')}
 async refundStarPayment(userId,chargeId){if(typeof chargeId!=='string'||!chargeId)throw Error('Invalid payment charge ID');return this.botApi('refundStarPayment',{user_id:positiveId(userId),telegram_payment_charge_id:chargeId})}
 async editUserStarSubscription(userId,chargeId,isCanceled){if(typeof chargeId!=='string'||!chargeId)throw Error('Invalid payment charge ID');return this.botApi('editUserStarSubscription',{user_id:positiveId(userId),telegram_payment_charge_id:chargeId,is_canceled:enabledFlag(isCanceled)})}
 async starSubscription(userId,chargeId){if(typeof chargeId!=='string'||!chargeId)throw Error('Invalid payment charge ID');return this.#payments('subscription',{user_id:positiveId(userId),telegram_payment_charge_id:chargeId})}
 async setStarSubscriptionAutoRenew(userId,chargeId,autoRenew){if(typeof chargeId!=='string'||!chargeId)throw Error('Invalid payment charge ID');return this.#payments('subscription',{user_id:positiveId(userId),telegram_payment_charge_id:chargeId,auto_renew:enabledFlag(autoRenew)})}
 async starTransactions({offset,limit}={}){return this.botApi('getStarTransactions',{offset,limit})}
 async paymentClock(){return this.#payments('clock')}
 async advancePaymentClock(seconds){return this.#payments('clock',{advance_seconds:positiveId(seconds)})}
 async listBots(){this.#ensure();return request(this.apiRoot,'/sandbox/v1/bots',undefined,this.config.control_key)}
 async createBot(profile){this.#ensure();const result=await request(this.apiRoot,'/sandbox/v1/bots',profile,this.config.control_key);return Sandbox.attach({...this.config,bot_token:result.bot_token})}
 async forBot(botId){this.#ensure();if(!Number.isSafeInteger(botId)||botId<123456||botId>123487)throw Error('Invalid bot ID');const result=await request(this.apiRoot,'/sandbox/v1/bots/'+botId,undefined,this.config.control_key);return Sandbox.attach({...this.config,bot_token:result.bot_token})}
 async stop(){if(this.#closed)return;this.#closed=true;await terminate(this.#child)}
}
module.exports={Sandbox};


