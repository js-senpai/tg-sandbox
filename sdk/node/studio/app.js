'use strict';
const $=id=>document.getElementById(id);
let key='',busy=false,chatSending=false,toolsBusy=false,isConnected=false,lastSnapshot='';
let steps=[];
let botID='',workspaceBot='',workspaceUser='',botProfiles=[],accounts=[];
let historyGeneration=0,workspaceGroup='',groups=[],replySignature='';
const activeChat=()=>workspaceGroup||workspaceUser;
const activity=[];
function record(text){activity.unshift(new Date().toLocaleTimeString()+'  '+text);$('activity').textContent=activity.slice(0,12).join('\n');}
function status(text){$('status').textContent=text;}
function connected(value){isConnected=value;if(typeof document.body!=='undefined')document.body.dataset.connected=String(value);$('connection').textContent=value?'Local runtime connected':'Disconnected';$('message').disabled=!value||toolsBusy||chatSending||!workspaceUser;$('send').disabled=!value||toolsBusy||chatSending||!workspaceUser;$('workspace-controls').disabled=!value||toolsBusy||chatSending;$('trace-controls').disabled=!value||toolsBusy||chatSending;$('profile-controls').disabled=!value||toolsBusy||chatSending;$('business-controls').disabled=!value||toolsBusy||chatSending;$('mini-controls').disabled=!value||toolsBusy||chatSending;$('stars-controls').disabled=!value||toolsBusy||chatSending;if(!value)resetSessionViews();$('automation-controls').disabled=!value||toolsBusy||chatSending;$('scenario-run').disabled=!value||toolsBusy||chatSending;updateConnectionButtons();}
function updateConnectionButtons(){
 $('connect').querySelector?.('button')?.toggleAttribute('disabled',busy||toolsBusy||chatSending||isConnected);
 $('disconnect').disabled=!isConnected||toolsBusy||chatSending;
}
function resetSessionViews(){
 historyGeneration++;lastSnapshot='';replySignature='';
 botID='';workspaceBot='';workspaceUser='';workspaceGroup='';botProfiles=[];accounts=[];groups=[];traceBot='';traceEntries=[];
 for(const id of ['workspace-bot','workspace-user','workspace-group','automation-bot','trace-bot','profile-bot','business-bot','mini-bot','stars-bot','attach-source-bot','group-target-bot','messages','reply-keyboard','trace-rows'])$(id).replaceChildren();
 $('reply-keyboard').hidden=true;$('group-management').hidden=true;
 $('message').value='';$('account-summary').textContent='No account selected.';$('chat-title').textContent='Sandbox Bot';$('chat-scope').textContent='No chat selected';
 for(const [id,message] of [['account-status','Connect Studio first.'],['automation-status','Connect Studio first.'],['group-status',''],['interaction-status',''],['snapshot-list','No snapshots loaded.'],['snapshot-status',''],['fault-list','No rules loaded.'],['fault-status',''],['trace-summary','No requests loaded.'],['scenario-result','Connect Studio to validate or run retained draft steps.']])setText(id,message);
 invalidateProfile();invalidateBusiness();invalidateMini();invalidateStars();
}
const businessRoutes=['business/eligibility','business/accounts','business/connections','business/chats','business/messages','business/reads','business/edit','business/delete','business/clock'];
const miniRoutes=['mini-app/allow','mini-app/launch','mini-app/storage','mini-app/data'];
const starsRoutes=['payments/balance','payments/checkout','payments/link-checkout','payments/link-status','payments/subscription','payments/clock'];
const controlRoutes=new Set(['messages','bots','users','groups','groups/privacy','callbacks','keyboards','scenarios/run','scenarios/validate','snapshots','faults','api-traces','bot-profile',...businessRoutes,...miniRoutes,...starsRoutes]);
const safeID=value=>/^[1-9][0-9]*$/.test(String(value))&&Number.isSafeInteger(Number(value))&&String(Number(value))===String(value);
const safeGroupID=value=>/^-[1-9][0-9]*$/.test(String(value))&&Number.isSafeInteger(Number(value))&&String(Number(value))===String(value);
async function api(method,body,path='messages',scope='',raw=false,chat='',connection=''){
 const accountRoute=/^users\/([1-9][0-9]*)\/(settings|attach)$/.exec(path);
 const groupRoute=/^groups\/(-[1-9][0-9]*)(?:\/(members|messages|attach))?$/.exec(path);
 const dynamic=(accountRoute&&safeID(accountRoute[1]))||(groupRoute&&safeGroupID(groupRoute[1]));
 if((!controlRoutes.has(path)&&!dynamic)||scope&&(!safeID(scope)||!(dynamic||['messages','users','groups','groups/privacy','callbacks','keyboards','scenarios/run','scenarios/validate','faults','api-traces','bot-profile',...businessRoutes,...miniRoutes,...starsRoutes].includes(path)))||chat&&(method!=='GET'||!((path==='messages'&&(safeID(chat)||safeGroupID(chat)))||(['keyboards','payments/balance'].includes(path)&&safeID(chat)))))throw Error('Invalid local control route');
 if(connection&&(!scope||method!=='GET'||chat||!['business/messages','business/reads'].includes(path)||!/^sandbox-business-[1-9][0-9]*-[1-9][0-9]*$/.test(connection)||!connection.startsWith('sandbox-business-'+scope+'-')))throw Error('Invalid local business route');
 if(method==='GET'&&['business/messages','business/reads'].includes(path)&&!connection)throw Error('Business connection required');
 const url='/sandbox/v1/'+(scope?'bots/'+scope+'/':'')+path+(chat?(path==='payments/balance'?'?user_id=':'?chat_id=')+chat:connection?'?business_connection_id='+encodeURIComponent(connection):'');
 const res=await fetch(url,{method,headers:{Authorization:'Bearer '+key,'Content-Type':'application/json'},credentials:'same-origin',redirect:'error',...(body!==undefined?{body:raw?body:JSON.stringify(body)}:{})});
 if(!res.ok)throw Error('Request failed (HTTP '+res.status+')');
 const data=await res.json();if(!data.ok)throw Error('Invalid runtime response');return data.result;
}
function render(messages){
 const snapshot=JSON.stringify(messages);
 if(snapshot===lastSnapshot)return;
 const nearBottom=$('messages').scrollHeight-$('messages').scrollTop-$('messages').clientHeight<80;
 $('messages').replaceChildren();
 for(const msg of messages){
  const el=document.createElement('div');
  el.className='message'+(msg.from?.is_bot?'':' user');
  const content=msg.text??msg.caption??(msg.document?'[Document: '+msg.document.file_name+']':msg.photo?.length?'[Photo]':'[Message]');
  el.textContent=content;
  const meta=document.createElement('small');
  const sender=msg.from?.first_name??msg.sender_chat?.title??msg.chat?.title??'Unknown sender';
  meta.textContent=sender+' · '+new Date(msg.date*1000).toLocaleTimeString();el.append(meta);
  if(msg.chat?.type==='private'&&msg.from?.is_bot&&Array.isArray(msg.reply_markup?.inline_keyboard)&&String(msg.chat.id)===workspaceUser&&!workspaceGroup){
   appendKeyboard(el,msg.reply_markup.inline_keyboard,(cell)=>cell.text,(row,column)=>interact('callbacks',{message_id:msg.message_id,row,column}));
  }
  $('messages').append(el);
 }
 lastSnapshot=snapshot;if(nearBottom)$('messages').scrollTop=$('messages').scrollHeight;
}
async function refresh(){
 if(!key||busy||toolsBusy||chatSending)return;busy=true;
 const gen=historyGeneration;
 const scope=workspaceBot,chat=activeChat(),user=workspaceUser,group=workspaceGroup;
 try{const m=await api('GET',undefined,'messages',scope,false,chat);if(gen!==historyGeneration||toolsBusy||chatSending)return;const keyboard=group?null:await api('GET',undefined,'keyboards',scope,false,user);if(gen===historyGeneration&&!toolsBusy&&!chatSending){render(m);renderReply(keyboard);connected(true);status('Connected · '+m.length+' messages');}}
 catch(e){if(gen===historyGeneration&&!toolsBusy&&!chatSending){status(e.message);connected(false);key='';record('Connection lost');}}
 finally{busy=false;updateConnectionButtons();}
}
$('connect').addEventListener('submit',async e=>{
 e.preventDefault();if(busy||toolsBusy||chatSending||isConnected)return;
 key=$('key').value;$('key').value='';busy=true;connected(false);
 try{
  await loadBots();await loadAccounts();await loadGroups();await loadWorkspaceHistory();await loadSnapshots();await loadFaults();await loadTraces();
  connected(true);status('Connected');setText('account-status','Workspace ready');$('automation-status').textContent='Ready · local control API';record('Control API connected');
 }catch(err){key='';connected(false);status(err.message);$('automation-status').textContent='Connection failed.'}
 finally{busy=false;updateConnectionButtons()}
});
$('disconnect').addEventListener('click',()=>{
 if(!isConnected||toolsBusy||chatSending)return;
 key='';connected(false);status('Disconnected');record('Control API disconnected');
});
$('composer').addEventListener('submit',async e=>{e.preventDefault();if(chatSending||toolsBusy||!isConnected||!key)return;const text=$('message').value;if(!text.trim())return;historyGeneration++;chatSending=true;connected(true);$('send').disabled=true;
 try{await api('POST',{text,user_id:Number(workspaceUser)},workspaceGroup?'groups/'+workspaceGroup+'/messages':'messages',workspaceBot);$('message').value='';record('Message accepted');}catch(err){status(err.message);record('POST /messages · failed');}
 finally{chatSending=false;connected(!!key);}
 await refresh();
});
// Automation uses fixed same-origin endpoints and text-only rendering.
function setText(id,value){$(id).textContent=value}
function currentPlan(){return {version:1,steps:steps.map(s=>({...s}))}}
function updateStepFields(){
 const op=$('step-op').value;
 $('step-user-field').hidden=op==='click_inline';
 $('step-text-field').hidden=op!=='send_message'&&op!=='expect_message';
 $('step-time-field').hidden=op!=='expect_message';
 $('step-coords').hidden=op!=='click_inline'&&op!=='press_reply';
}
function renderSteps(){
 const list=$('scenario-steps');list.replaceChildren();
 steps.forEach((step,i)=>{
  const li=document.createElement('li');
  const text=document.createElement('span');text.textContent=JSON.stringify(step);li.append(text);
  const row=document.createElement('div');row.className='actions';
  for(const [label,offset] of [['Up',-1],['Down',1],['Remove',0]]){
   const button=document.createElement('button');button.type='button';button.className='secondary';button.textContent=label;
   button.setAttribute('aria-label',label+' step '+(i+1));
   button.disabled=offset!==0&&(i+offset<0||i+offset>=steps.length);
   button.addEventListener('click',()=>{
    if(toolsBusy||!isConnected)return;
    if(offset===0)steps.splice(i,1);else [steps[i],steps[i+offset]]=[steps[i+offset],steps[i]];
    renderSteps();setText('scenario-result','Steps changed. Validate or run.');
   });row.append(button);
  }
  li.append(row);list.append(li);
 });
}
function numberField(id,min,max){
 const value=$(id).value;
 const n=Number(value);
 if(value.trim()===''||!Number.isSafeInteger(n)||n<min||n>max)throw Error('Invalid '+id.replace(/-/g,' '));
 return n;
}
$('step-op').addEventListener('change',updateStepFields);
$('step-form').addEventListener('submit',e=>{
 e.preventDefault();if(!isConnected||toolsBusy)return;
 try{
  if(steps.length>=32)throw Error('Maximum 32 steps');
  const op=$('step-op').value,step={op};
  if(op!=='click_inline')step.user_id=numberField('step-user',1,Number.MAX_SAFE_INTEGER);
  if(op==='send_message'||op==='expect_message'){
   step.text=$('step-text').value;if(!step.text.trim())throw Error('Message text is required');
   if(op==='expect_message')step.timeout_ms=numberField('step-time',0,2000);
  }else if(op==='click_inline'||op==='press_reply'){
   step.row=numberField('step-row',0,99);step.column=numberField('step-column',0,7);
  }else throw Error('Unsupported operation');
  steps.push(step);renderSteps();$('step-text').value='';setText('scenario-result','Step added. Validate or run.');
 }catch(err){setText('scenario-result',err.message)}
});
async function withTools(output,action){
 if(!isConnected||toolsBusy||chatSending)return;
 // Background history polling is read-only. No parallel UI mutations.
 toolsBusy=true;historyGeneration++;connected(true);setText(output,'Working…');
 try{await action()}
 catch(err){setText(output,err.message);record('Automation request failed')}
 finally{toolsBusy=false;connected(!!key);await refresh()}
}
async function loadBots(){
 const bots=await api('GET',undefined,'bots');
 botProfiles=bots.filter(b=>safeID(b.id));
 const select=$('automation-bot');const old=botID;
 select.replaceChildren();
 for(const bot of bots){
  if(!Number.isSafeInteger(bot.id)||bot.id<1)continue;
  const option=document.createElement('option');option.value=String(bot.id);option.textContent=bot.first_name+' · '+bot.id;select.append(option);
 }
 botID=bots.some(b=>String(b.id)===old)?old:String(bots[0]?.id??'');
 select.value=botID;
 workspaceBot=fillBotSelect('workspace-bot',workspaceBot);
 traceBot=fillBotSelect('trace-bot',traceBot);
 const previousProfileBot=$('profile-bot').value;
 const nextProfileBot=fillBotSelect('profile-bot',previousProfileBot);
 if(nextProfileBot!==previousProfileBot)invalidateProfile();
 const previousBusinessBot=$('business-bot').value;
 const nextBusinessBot=fillBotSelect('business-bot',previousBusinessBot);
 if(nextBusinessBot!==previousBusinessBot)invalidateBusiness();
 const previousMiniBot=$('mini-bot').value;
 const nextMiniBot=fillBotSelect('mini-bot',previousMiniBot);
 if(nextMiniBot!==previousMiniBot)invalidateMini();
 const previousStarsBot=$('stars-bot').value;
 const nextStarsBot=fillBotSelect('stars-bot',previousStarsBot);
 if(nextStarsBot!==previousStarsBot)invalidateStars();
 fillBotSelect('attach-source-bot',$('attach-source-bot').value,workspaceBot);
}
async function loadSnapshots(){
 const list=await api('GET',undefined,'snapshots');
 setText('snapshot-list',list.length?list.map(s=>s.name+' · '+s.bytes+' bytes').join('\n'):'No snapshots');
}
async function loadFaults(){
 const list=await api('GET',undefined,'faults',botID);
 setText('fault-list',list.length?JSON.stringify(list,null,2):'No active rules');
}
$('automation-bot').addEventListener('change',()=>{
 if(toolsBusy||!isConnected)return;
 botID=$('automation-bot').value;
 setText('scenario-result','Target changed. Validate or run.');
 setText('fault-list','Loading rules…');
 void withTools('automation-status',async()=>{await loadFaults();setText('automation-status','Target bot '+botID)});
});
$('bots-refresh').addEventListener('click',()=>withTools('automation-status',async()=>{await loadBots();await loadAccounts();await loadGroups();await loadWorkspaceHistory();await loadFaults();setText('automation-status','Bot list refreshed')}));
$('scenario-clear').addEventListener('click',()=>{if(!isConnected||toolsBusy)return;steps=[];renderSteps();setText('scenario-result','Steps cleared.')});
$('scenario-validate').addEventListener('click',()=>withTools('scenario-result',async()=>{
 await api('POST',currentPlan(),'scenarios/validate',botID);setText('scenario-result','Valid scenario · '+steps.length+' steps');
}));
$('scenario-export').addEventListener('click',()=>withTools('scenario-result',async()=>{
 const plan=await api('POST',currentPlan(),'scenarios/validate',botID);
 $('scenario-json').value=JSON.stringify(plan,null,2);setText('scenario-result','Exported validated JSON.');
}));
$('scenario-import').addEventListener('click',()=>withTools('scenario-result',async()=>{
 const raw=$('scenario-json').value;
 if(new TextEncoder().encode(raw).length>65536)throw Error('Scenario document exceeds 64 KiB');
 try{JSON.parse(raw)}catch{throw Error('Invalid JSON document')}
 const plan=await api('POST',raw,'scenarios/validate',botID,true);
 steps=plan.steps;renderSteps();setText('scenario-result','Imported valid scenario · '+steps.length+' steps');
}));
$('scenario-run').addEventListener('click',()=>withTools('scenario-result',async()=>{
 const report=await api('POST',currentPlan(),'scenarios/run',botID);
 setText('scenario-result',(report.passed?'Passed':'Failed')+'\n'+JSON.stringify(report,null,2));record('Scenario '+(report.passed?'passed':'failed'));
}));
function snapshotAction(action){
 if(!isConnected||toolsBusy)return;
 const name=$('snapshot-name').value;
 if(!/^[A-Za-z0-9_-]{1,64}$/.test(name)){setText('snapshot-status','Invalid snapshot name');return}
 if(action==='restore'&&!confirm('Restore the whole environment? Stop all external bot clients first. This rewinds history and clears fault and URL permissions.'))return;
 if(action==='delete'&&!confirm('Delete checkpoint '+name+'?'))return;
 return withTools('snapshot-status',async()=>{
  await api('POST',{action,name},'snapshots');
  if(action==='restore'){invalidateProfile();invalidateBusiness();invalidateMini();invalidateStars();lastSnapshot='';historyGeneration++;await loadAccounts();await loadGroups();await loadWorkspaceHistory();await loadFaults();setText('scenario-result','Environment restored. Reset external client offsets before replay.')}
  await loadSnapshots();setText('snapshot-status',({create:'Created',restore:'Restored',delete:'Deleted'})[action]+' '+name);record('Snapshot '+action+' accepted');
 });
}
for(const action of ['create','restore','delete'])$('snapshot-'+action).addEventListener('click',()=>snapshotAction(action));
$('snapshot-refresh').addEventListener('click',()=>withTools('snapshot-status',async()=>{await loadSnapshots();setText('snapshot-status','Snapshots refreshed')}));
$('fault-kind').addEventListener('change',()=>{
 const kind=$('fault-kind').value;
 setText('fault-value-label',kind==='error'?'HTTP status (500 or 503)':kind==='delay'?'Delay (milliseconds, 1–2000)':'Retry after (seconds, 1–60)');
 $('fault-value').value=kind==='error'?'503':kind==='delay'?'100':'1';
});
$('fault-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('fault-status',async()=>{
  const kind=$('fault-kind').value,method=$('fault-method').value.trim(),count=numberField('fault-count',1,100);
  const rule={kind,method,count};
  if(kind==='error'){rule.status=numberField('fault-value',500,503);if(![500,503].includes(rule.status))throw Error('HTTP status must be 500 or 503')}
  else if(kind==='delay')rule.delay_ms=numberField('fault-value',1,2000);
  else if(kind==='rate_limit')rule.retry_after=numberField('fault-value',1,60);
  else throw Error('Invalid fault kind');
  await api('POST',rule,'faults',botID);await loadFaults();setText('fault-status','Rule set');
 });
});
$('fault-refresh').addEventListener('click',()=>withTools('fault-status',async()=>{await loadFaults();setText('fault-status','Rules refreshed')}));
$('fault-clear').addEventListener('click',()=>withTools('fault-status',async()=>{await api('POST',{clear:true},'faults',botID);await loadFaults();setText('fault-status','Rules cleared')}));
function fillBotSelect(id,previous,exclude=''){
 const select=$(id);select.replaceChildren();
 const choices=botProfiles.filter(b=>String(b.id)!==exclude);
 for(const bot of choices){
  const option=document.createElement('option');option.value=String(bot.id);option.textContent=bot.first_name+' · '+bot.id;select.append(option);
 }
 const value=choices.some(b=>String(b.id)===previous)?previous:String(choices[0]?.id??'');select.value=value;return value;
}
function showAccount(){
 const account=accounts.find(a=>String(a.user.id)===workspaceUser);
 const bot=botProfiles.find(b=>String(b.id)===workspaceBot);
 const group=groups.find(g=>String(g.chat.id)===workspaceGroup);
 setText('chat-title',group?.chat.title??bot?.first_name??'Sandbox Bot');
 setText('chat-scope',group?group.chat.type+' · '+group.chat.id+' · sender: '+(account?.user.first_name??'None'):account?'Private chat · '+account.user.first_name+' · '+workspaceUser:'No chat selected');
 $('user-premium').checked=!!account?.user.is_premium;
 $('user-blocked').checked=!!account?.blocked;
 setText('account-summary',account?(account.started?'Started':'Not started')+' · '+(account.shared_identity?'Shared identity':'Local identity')+' · '+(account.blocked?'Blocked':'Not blocked'):'No account selected.');
}
async function loadAccounts(preferred=workspaceUser){
 accounts=await api('GET',undefined,'users',workspaceBot);
 const select=$('workspace-user');select.replaceChildren();
 for(const a of accounts){
  if(!safeID(a.user.id))continue;
  const option=document.createElement('option');option.value=String(a.user.id);option.textContent=a.user.first_name+' · '+a.user.id;select.append(option);
 }
 workspaceUser=accounts.some(a=>String(a.user.id)===preferred)?preferred:String(accounts[0]?.user.id??'');
 select.value=workspaceUser;showAccount();
}
async function loadWorkspaceHistory(){
 historyGeneration++;lastSnapshot='';$('messages').replaceChildren();replySignature='';renderReply(null);setText('interaction-status','');
 if(activeChat()){render(await api('GET',undefined,'messages',workspaceBot,false,activeChat()));if(!workspaceGroup&&workspaceUser)renderReply(await api('GET',undefined,'keyboards',workspaceBot,false,workspaceUser));}
}
$('workspace-bot').addEventListener('change',()=>{
 const next=$('workspace-bot').value;
 if(!isConnected||toolsBusy||chatSending)return;
 void withTools('account-status',async()=>{
  workspaceBot=next;workspaceUser='';workspaceGroup='';groups=[];historyGeneration++;$('messages').replaceChildren();
  fillBotSelect('attach-source-bot','',workspaceBot);
  await loadAccounts();await loadGroups();await loadWorkspaceHistory();setText('account-status','Chat bot selected');
 });
});
$('workspace-user').addEventListener('change',()=>{
 const next=$('workspace-user').value;
 if(!isConnected||toolsBusy||chatSending)return;
 void withTools('account-status',async()=>{
  workspaceUser=next;showAccount();await loadWorkspaceHistory();setText('account-status',workspaceGroup?'Sender selected':'Private chat selected');
 });
});
$('accounts-refresh').addEventListener('click',()=>withTools('account-status',async()=>{await loadBots();await loadAccounts();await loadGroups();await loadWorkspaceHistory();await loadFaults();setText('account-status','Accounts refreshed')}));
$('user-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('account-status',async()=>{
  const first_name=$('user-name').value.trim(),username=$('user-username').value.trim(),language_code=$('user-language').value.trim();
  if(!first_name)throw Error('First name required');
  await api('POST',{first_name,...(username?{username}:{}),...(language_code?{language_code}:{})},'users',workspaceBot);
  $('user-name').value='';$('user-username').value='';$('user-language').value='';
  await loadAccounts();setText('account-status','User created');
 });
});
$('user-settings').addEventListener('submit',e=>{
 e.preventDefault();void withTools('account-status',async()=>{
  if(!safeID(workspaceUser))throw Error('Select a user');
  await api('POST',{is_premium:$('user-premium').checked,blocked:$('user-blocked').checked},'users/'+workspaceUser+'/settings',workspaceBot);
  await loadAccounts();setText('account-status','Settings saved');
 });
});
$('user-attach-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('account-status',async()=>{
  const id=numberField('attach-user-id',100002,Number.MAX_SAFE_INTEGER);
  const source=$('attach-source-bot').value;
  if(!safeID(source)||source===workspaceBot)throw Error('Select another source bot');
  await api('POST',{source_bot_id:Number(source)},'users/'+id+'/attach',workspaceBot);
  await loadAccounts();setText('account-status','User attached');
 });
});
$('bot-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('account-status',async()=>{
  const first_name=$('bot-name').value.trim(),username=$('bot-username').value.trim();
  if(!first_name||!username)throw Error('Name and username required');
  // Discard credential-bearing response; use only the safe GET bot list.
  await api('POST',{first_name,username},'bots');
  $('bot-name').value='';$('bot-username').value='';
  await loadBots();await loadAccounts();await loadGroups();setText('account-status','Bot created');
 });
});
function showGroup(){
 const g=groups.find(item=>String(item.chat.id)===workspaceGroup);
 $('group-management').hidden=!g;
 $('channel-rights').hidden=g?.chat.type!=='channel';
 setText('group-members',g?Object.entries(g.members).map(([id,m])=>{
  const profile=accounts.find(a=>String(a.user.id)===id)?.user??botProfiles.find(b=>String(b.id)===id);
  return (profile?.first_name??id)+' · '+id+' · '+m.status+(m.can_send_messages?' · send allowed':' · send denied');
 }).join('\n'):'');
 showAccount();
}
async function loadGroups(){
 groups=await api('GET',undefined,'groups',workspaceBot);
 const select=$('workspace-group');select.replaceChildren();
 const privateOption=document.createElement('option');privateOption.value='';privateOption.textContent='Private chat';select.append(privateOption);
 for(const g of groups){
  if(!safeGroupID(g.chat.id))continue;
  const option=document.createElement('option');option.value=String(g.chat.id);option.textContent=g.chat.title+' · '+g.chat.type;select.append(option);
 }
 if(!groups.some(g=>String(g.chat.id)===workspaceGroup))workspaceGroup='';
 select.value=workspaceGroup;
 fillBotSelect('group-target-bot',$('group-target-bot').value,workspaceBot);
 $('group-privacy').checked=!!(await api('GET',undefined,'groups/privacy',workspaceBot)).enabled;
 showGroup();
}
$('workspace-group').addEventListener('change',()=>{
 const next=$('workspace-group').value;
 void withTools('group-status',async()=>{
  workspaceGroup=next;showGroup();await loadWorkspaceHistory();setText('group-status','Conversation selected');
 });
});
$('group-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('group-status',async()=>{
  const title=$('group-title').value.trim(),type=$('group-type').value;
  if(!title||!safeID(workspaceUser)||!['group','supergroup','channel'].includes(type))throw Error('Select an owner and enter a valid title');
  await api('POST',{title,type,owner_id:Number(workspaceUser)},'groups',workspaceBot);
  $('group-title').value='';await loadGroups();setText('group-status','Group created');
 });
});
$('group-member-role').addEventListener('change',()=>{
 const role=$('group-member-role').value;
 $('group-rights').hidden=role!=='administrator';
 $('group-member-send').checked=role!=='left';
});
$('group-member-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('group-status',async()=>{
  if(!safeGroupID(workspaceGroup))throw Error('Select a group or channel');
  const user_id=numberField('group-member-id',1,Number.MAX_SAFE_INTEGER),status=$('group-member-role').value;
  const body={user_id,status,can_send_messages:status==='administrator'||(status==='member'&&$('group-member-send').checked)};
  if(status==='administrator'){
   body.rights={can_change_info:$('right-change').checked,can_delete_messages:$('right-delete').checked,can_restrict_members:$('right-restrict').checked,can_promote_members:$('right-promote').checked};
   if(groups.find(g=>String(g.chat.id)===workspaceGroup)?.chat.type==='channel'){
    body.rights.can_post_messages=$('right-post').checked;body.rights.can_edit_messages=$('right-edit').checked;
   }
  }
  await api('POST',body,'groups/'+workspaceGroup+'/members',workspaceBot);
  await loadGroups();setText('group-status','Membership saved');
 });
});
$('group-attach-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('group-status',async()=>{
  const bot=$('group-target-bot').value;
  if(!safeGroupID(workspaceGroup)||!safeID(bot)||bot===workspaceBot)throw Error('Select a group and another bot');
  await api('POST',{bot_id:Number(bot)},'groups/'+workspaceGroup+'/attach',workspaceBot);
  await loadGroups();setText('group-status','Group attached');
 });
});
$('group-privacy-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('group-status',async()=>{
  await api('POST',{enabled:$('group-privacy').checked},'groups/privacy',workspaceBot);
  await loadGroups();setText('group-status','Privacy saved');
 });
});
function appendKeyboard(container,rows,label,action){
 for(const [row,cells] of rows.entries()){
  const line=document.createElement('div');line.className='keyboard-row';
  for(const [column,cell] of cells.entries()){
   const button=document.createElement('button');button.type='button';button.textContent=label(cell);button.className='secondary';
   button.addEventListener('click',()=>action(row,column));line.append(button);
  }
  container.append(line);
 }
}
function renderReply(keyboard){
 const visible=!workspaceGroup&&keyboard&&!keyboard.hidden&&Array.isArray(keyboard.keyboard);
 const signature=JSON.stringify(visible?keyboard:null);
 if(replySignature===signature)return;
 replySignature=signature;
 const panel=$('reply-keyboard');panel.replaceChildren();panel.hidden=!visible;
 if(visible)appendKeyboard(panel,keyboard.keyboard,cell=>cell,(row,column)=>interact('keyboards',{chat_id:Number(workspaceUser),row,column}));
}
function interact(path,body){
 if(workspaceGroup||!safeID(workspaceUser))return;
 return withTools('interaction-status',async()=>{
  const result=await api('POST',body,path,workspaceBot);
  const text=path==='callbacks'?'Callback '+result.id+' queued':'Reply button pressed';
  await loadWorkspaceHistory();setText('interaction-status',text);record(text);
 });
}
let traceBot='',traceEntries=[];
function renderTraces(){
 const method=$('trace-method').value.trim().toLowerCase(),filter=$('trace-status-filter').value;
 const matching=traceEntries.filter(e=>{
  if(method&&!e.method.toLowerCase().includes(method))return false;
  if(!filter)return true;
  return filter.endsWith('xx')?Math.floor(e.http_status/100)===Number(filter[0]):e.http_status===Number(filter);
 });
 const rows=$('trace-rows');rows.replaceChildren();
 for(const e of matching){
  const row=document.createElement('tr');
  const values=[
   '#'+e.id+' · '+new Date(e.started_at_ms).toLocaleTimeString(),
   e.http_method+' '+e.method,
   e.http_status===0?'No response':String(e.http_status),
   e.duration_ms+' ms',
   e.format+' · '+(e.request_bytes<0?'unknown':e.request_bytes+' B')+' / '+e.response_bytes+' B',
   [e.fault,e.retry_after?'retry '+e.retry_after+' s':'',e.cancelled?'cancelled':''].filter(Boolean).join(' · ')||'—'
  ];
  for(const value of values){const cell=document.createElement('td');cell.textContent=value;row.append(cell)}
  rows.append(row);
 }
 setText('trace-summary',matching.length+' matching · '+traceEntries.length+' retained · bot '+traceBot);
}
async function loadTraces(){
 traceEntries=await api('GET',undefined,'api-traces',traceBot);renderTraces();
}
$('trace-bot').addEventListener('change',()=>{
 const next=$('trace-bot').value;
 void withTools('trace-summary',async()=>{traceBot=next;traceEntries=[];renderTraces();await loadTraces()});
});
$('trace-method').addEventListener('input',renderTraces);
$('trace-status-filter').addEventListener('change',renderTraces);
$('trace-refresh').addEventListener('click',()=>withTools('trace-summary',loadTraces));
$('trace-clear').addEventListener('click',()=>{
 if(!isConnected||toolsBusy||chatSending||!confirm('Clear request metadata for the selected bot?'))return;
 return withTools('trace-summary',async()=>{await api('POST',{clear:true},'api-traces',traceBot);await loadTraces()});
});
let loadedProfile='';
function profileSelection(){
 const bot=$('profile-bot').value,language_code=$('profile-language').value.trim(),scope=$('profile-scope').value;
 if(!safeID(bot)||!(/^([a-z]{2})?$/.test(language_code))||!['default','all_private_chats'].includes(scope))throw Error('Invalid bot, language or scope');
 return {bot,language_code,scope};
}
function invalidateProfile(){
 loadedProfile='';
 for(const id of ['profile-save','profile-command-save','profile-command-delete'])$(id).disabled=true;
 for(const id of ['profile-name','profile-description','profile-short','profile-commands'])$(id).value='';
 setText('profile-effective','Not loaded.');
 setText('profile-status','Load settings for the selected bot, language and scope.');
}
function showProfile(view,selection){
 $('profile-name').value=view.name;$('profile-description').value=view.description;$('profile-short').value=view.short_description;
 $('profile-commands').value=JSON.stringify(view.commands,null,2);
 setText('profile-effective',JSON.stringify({name:view.effective_name,description:view.effective_description,short_description:view.effective_short_description},null,2));
 loadedProfile=JSON.stringify(selection);
 for(const id of ['profile-save','profile-command-save','profile-command-delete'])$(id).disabled=false;
}
function profileAction(action,fields={}){
 return withTools('profile-status',async()=>{
  const selection=profileSelection();
  if(action!=='read'&&loadedProfile!==JSON.stringify(selection))throw Error('Load settings first');
  const {bot,language_code,scope}=selection;
  const view=await api('POST',{action,language_code,scope,...fields},'bot-profile',bot);
  showProfile(view,selection);
  if(action==='profile'){await loadBots();showAccount()}
  setText('profile-status',({read:'Settings loaded',profile:'Profile saved',commands:'Commands saved',delete_commands:'Commands deleted'})[action]);
 });
}
$('profile-bot').addEventListener('change',invalidateProfile);
$('profile-language').addEventListener('input',invalidateProfile);
$('profile-scope').addEventListener('change',invalidateProfile);
$('profile-load').addEventListener('click',()=>profileAction('read'));
$('profile-form').addEventListener('submit',e=>{
 e.preventDefault();void profileAction('profile',{name:$('profile-name').value,description:$('profile-description').value,short_description:$('profile-short').value});
});
$('profile-command-form').addEventListener('submit',e=>{
 e.preventDefault();
 let commands;try{commands=JSON.parse($('profile-commands').value)}catch{setText('profile-status','Invalid command JSON');return}
 if(!Array.isArray(commands)){setText('profile-status','Commands must be an array');return}
 void profileAction('commands',{commands});
});
$('profile-command-delete').addEventListener('click',()=>{
 if(!isConnected||toolsBusy||chatSending||!confirm('Delete this exact command list?'))return;
 void profileAction('delete_commands');
});
let businessState=null;
function invalidateBusiness(){
 businessState=null;$('business-loaded').disabled=true;
 $('business-owner').replaceChildren();$('business-peer').replaceChildren();
 setText('business-history','No messages loaded.');setText('business-connection-summary','No connection selected.');
 setText('business-window','No chat selected.');setText('business-clock','');setText('business-status','Load settings for the selected bot.');
}
function businessBot(){
 const bot=$('business-bot').value;
 if(!safeID(bot))throw Error('Select a bot');
 return bot;
}
function businessSelection(requireConnection=false,requirePeer=false){
 const bot=businessBot();
 if(!businessState||businessState.bot!==bot)throw Error('Load settings first');
 const owner=$('business-owner').value,peer=$('business-peer').value;
 if(!businessState.users.some(u=>String(u.user.id)===owner))throw Error('Select owner account');
 const connection=businessState.connections.find(c=>String(c.user_chat_id)===owner);
 if(requireConnection&&!connection)throw Error('Create a connection first');
 if(requirePeer&&(!safeID(peer)||peer===owner||!businessState.users.some(u=>String(u.user.id)===peer)))throw Error('Select a different customer account');
 return {bot,owner:Number(owner),peer:Number(peer),connection};
}
function fillBusinessUsers(id,previous,exclude=''){
 const select=$(id);select.replaceChildren();
 const choices=businessState.users.filter(a=>String(a.user.id)!==exclude);
 for(const a of choices){
  const option=document.createElement('option');option.value=String(a.user.id);option.textContent=a.user.first_name+' · '+a.user.id;select.append(option);
 }
 select.value=choices.some(a=>String(a.user.id)===previous)?previous:String(choices[0]?.user.id??'');
}
async function showBusinessSelection(){
 const {bot,owner,peer,connection}=businessSelection();
 const rights=connection?.rights??{};
 $('business-owner-enabled').checked=businessState.owners.includes(owner);
 $('business-connected').checked=!!connection?.is_enabled;
 for(const [id,k] of [['business-reply','can_reply'],['business-read','can_read_messages'],['business-delete-sent','can_delete_sent_messages'],['business-delete-all','can_delete_all_messages']])$(id).checked=!!rights[k];
 const chat=connection&&businessState.chats.find(c=>c.business_connection_id===connection.id&&c.chat_id===peer);
 $('business-chat-enabled').checked=!!chat?.enabled;
 setText('business-connection-summary',connection?connection.id+' · '+(connection.is_enabled?'Enabled':'Disabled'):'No connection selected.');
 const now=businessState.clock;
 const recent=chat?.last_incoming>0&&now>=chat.last_incoming&&now-chat.last_incoming<86400;
 const canReply=connection?.is_enabled&&rights.can_reply&&chat?.enabled&&recent;
 setText('business-window',canReply?'Reply window open · '+(86400-(now-chat.last_incoming))+' seconds remaining':'Reply not permitted (connection, rights, chat or 24-hour window).');
 setText('business-history','No messages loaded.');
 if(connection&&safeID(peer)){
  const [history,reads]=await Promise.all([api('GET',undefined,'business/messages',bot,false,'',connection.id),api('GET',undefined,'business/reads',bot,false,'',connection.id)]);
  const messages=history.filter(m=>m.chat.id===peer);
  setText('business-history',messages.length?messages.map(m=>'#'+m.message_id+' · '+(m.sender_business_bot?'Bot reply':'Customer')+(reads.includes(m.message_id)?' · read':'')+(m.edit_date?' · edited':'')+'\n'+(m.text??'[Message]')).join('\n\n'):'No messages in selected chat.');
 }
}
async function loadBusiness(){
 const bot=businessBot(),owner=$('business-owner').value,peer=$('business-peer').value;
 const [users,eligibility,owners,connections,chats,clock]=await Promise.all([
  api('GET',undefined,'users',bot),api('GET',undefined,'business/eligibility',bot),api('GET',undefined,'business/accounts',bot),api('GET',undefined,'business/connections',bot),api('GET',undefined,'business/chats',bot),api('GET',undefined,'business/clock',bot)
 ]);
 businessState={bot,users,owners,connections,chats,clock:clock.unix_time};
 $('business-eligible').checked=!!eligibility.enabled;
 fillBusinessUsers('business-owner',owner);fillBusinessUsers('business-peer',peer,$('business-owner').value);
 setText('business-clock','Business virtual time: '+new Date(clock.unix_time*1000).toISOString());
 await showBusinessSelection();$('business-loaded').disabled=false;
}
function businessMutation(path,body,success){
 return withTools('business-status',async()=>{
  const bot=businessBot();
  if(!businessState||businessState.bot!==bot)throw Error('Load settings first');
  await api('POST',body(),path,bot);
  await loadBusiness();setText('business-status',success);
 });
}
$('business-bot').addEventListener('change',invalidateBusiness);
$('business-load').addEventListener('click',()=>withTools('business-status',async()=>{
 await loadBusiness();setText('business-status','Business settings loaded');
}));
$('business-owner').addEventListener('change',()=>withTools('business-status',async()=>{
 fillBusinessUsers('business-peer',$('business-peer').value,$('business-owner').value);
 await showBusinessSelection();setText('business-status','Owner selected');
}));
$('business-peer').addEventListener('change',()=>withTools('business-status',async()=>{
 await showBusinessSelection();setText('business-status','Customer selected');
}));
$('business-eligibility-form').addEventListener('submit',e=>{e.preventDefault();void businessMutation('business/eligibility',()=>({enabled:$('business-eligible').checked}),'Eligibility saved')});
$('business-owner-form').addEventListener('submit',e=>{e.preventDefault();void businessMutation('business/accounts',()=>({user_id:businessSelection().owner,enabled:$('business-owner-enabled').checked}),'Owner saved')});
$('business-connection-form').addEventListener('submit',e=>{e.preventDefault();void businessMutation('business/connections',()=>({
 user_id:businessSelection().owner,is_enabled:$('business-connected').checked,rights:{
 can_reply:$('business-reply').checked,can_read_messages:$('business-read').checked,can_delete_sent_messages:$('business-delete-sent').checked,can_delete_all_messages:$('business-delete-all').checked}
}),'Connection saved')});
function businessChatFields(){
 const {connection,peer}=businessSelection(true,true);
 return {business_connection_id:connection.id,chat_id:peer};
}
$('business-chat-form').addEventListener('submit',e=>{e.preventDefault();void businessMutation('business/chats',()=>({...businessChatFields(),enabled:$('business-chat-enabled').checked}),'Chat saved')});
$('business-message-form').addEventListener('submit',e=>{e.preventDefault();void businessMutation('business/messages',()=>({...businessChatFields(),text:$('business-text').value}),'Message injected')});
$('business-edit-form').addEventListener('submit',e=>{e.preventDefault();void businessMutation('business/edit',()=>({...businessChatFields(),message_id:numberField('business-message-id',1,Number.MAX_SAFE_INTEGER),text:$('business-edit-text').value}),'Message edited')});
$('business-delete').addEventListener('click',()=>{
 if(!isConnected||toolsBusy||chatSending||!confirm('Delete this synthetic customer message?'))return;
 void businessMutation('business/delete',()=>({...businessChatFields(),message_ids:[numberField('business-message-id',1,Number.MAX_SAFE_INTEGER)]}),'Message deleted');
});
$('business-clock-form').addEventListener('submit',e=>{e.preventDefault();void businessMutation('business/clock',()=>({advance_seconds:numberField('business-advance',1,31622400)}),'Clock advanced')});
let miniState=null,miniManifest=null;
function clearMiniManifest(){
 miniManifest=null;$('mini-reveal').disabled=true;$('mini-init-data').value='';setText('mini-manifest','No manifest generated.');
}
function clearMiniResults(){
 clearMiniManifest();setText('mini-storage-result','No storage operation yet.');setText('mini-data-result','No data injected.');$('mini-storage-value').value='';$('mini-data').value='';
}
function invalidateMini(){
 miniState=null;$('mini-loaded').disabled=true;$('mini-user').replaceChildren();$('mini-url').value='';clearMiniResults();
 setText('mini-authorization','No destination loaded.');setText('mini-status','Load settings for the selected bot.');
}
function miniBot(){
 const bot=$('mini-bot').value;if(!safeID(bot))throw Error('Select a bot');return bot;
}
function validMiniURL(raw){
 const m=/^http:\/\/127\.0\.0\.1:([1-9][0-9]{0,4})(\/[A-Za-z0-9._/-]*)$/.exec(raw);
 return !!m&&m[0]===raw&&raw.length<=2048&&Number(m[1])<=65535&&!m[2].split('/').some(p=>p==='.'||p==='..')&&!(typeof location!=='undefined'&&'http://127.0.0.1:'+m[1]===location.origin);
}
function miniSelection(requireAllowed=true){
 const bot=miniBot(),uid=$('mini-user').value,url=$('mini-url').value;
 if(!miniState||miniState.bot!==bot)throw Error('Load settings first');
 if(!safeID(uid)||!miniState.users.some(a=>String(a.user.id)===uid))throw Error('Select a virtual user');
 if(requireAllowed&&!validMiniURL(url))throw Error('Invalid local Mini App URL');
 if(requireAllowed&&miniState.url!==url)throw Error('Authorize the exact destination first');
 return {bot,user_id:Number(uid),url};
}
function showMiniAuthorization(){
 setText('mini-authorization',miniState.url?'Authorized: '+miniState.url:'No destination authorized.');
}
async function loadMini(){
 const bot=miniBot(),previous=$('mini-user').value;
 clearMiniResults();$('mini-loaded').disabled=true;
 const [users,auth]=await Promise.all([api('GET',undefined,'users',bot),api('GET',undefined,'mini-app/allow',bot)]);
 miniState={bot,users,url:auth.url};
 const select=$('mini-user');select.replaceChildren();
 for(const a of users){
  if(!safeID(a.user.id))continue;
  const option=document.createElement('option');option.value=String(a.user.id);option.textContent=a.user.first_name+' · '+a.user.id;select.append(option);
 }
 select.value=users.some(a=>String(a.user.id)===previous)?previous:String(users[0]?.user.id??'');
 $('mini-url').value=auth.url;showMiniAuthorization();$('mini-loaded').disabled=false;
}
function miniAuthorization(revoke){
 return withTools('mini-status',async()=>{
  const {bot,url}=miniSelection(false);
  if(!revoke&&!validMiniURL(url))throw Error('Invalid local Mini App URL');
  clearMiniResults();
  const auth=await api('POST',{url:revoke?'':url},'mini-app/allow',bot);
  miniState.url=auth.url;$('mini-url').value=auth.url;showMiniAuthorization();
  setText('mini-status',revoke?'Destination revoked':'Destination authorized');
 });
}
$('mini-bot').addEventListener('change',invalidateMini);
$('mini-load').addEventListener('click',()=>withTools('mini-status',async()=>{await loadMini();setText('mini-status','Mini App settings loaded')}));
$('mini-allow').addEventListener('click',()=>miniAuthorization(false));
$('mini-revoke').addEventListener('click',()=>miniAuthorization(true));
for(const id of ['mini-user','mini-url'])$(id).addEventListener(id==='mini-user'?'change':'input',clearMiniResults);
for(const id of ['mini-platform','mini-theme','mini-width','mini-height','mini-start','mini-date'])$(id).addEventListener('input',clearMiniManifest);
$('mini-launch-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('mini-status',async()=>{
  clearMiniManifest();const {bot,user_id,url}=miniSelection();
  const start_param=$('mini-start').value,platform=$('mini-platform').value,color_scheme=$('mini-theme').value;
  if(!/^[A-Za-z0-9_-]{0,512}$/.test(start_param))throw Error('Invalid start parameter');
  const params={user_id,url,start_param,platform,color_scheme,viewport_width:numberField('mini-width',1,4096),viewport_height:numberField('mini-height',1,4096)};
  if($('mini-date').value!=='')params.auth_date=numberField('mini-date',1,253402300799);
  const manifest=await api('POST',params,'mini-app/launch',bot);
  if(manifest.url!==url||typeof manifest.init_data!=='string')throw Error('Invalid launch manifest');
  miniManifest=manifest;
  const {init_data,...summary}=manifest;setText('mini-manifest',JSON.stringify(summary,null,2));$('mini-reveal').disabled=false;
  setText('mini-status','Manifest generated');
 });
});
$('mini-reveal').addEventListener('click',()=>{
 if(!isConnected||toolsBusy||!miniManifest)return;
 $('mini-init-data').value=miniManifest.init_data;
});
$('mini-hide').addEventListener('click',()=>{$('mini-init-data').value=''});
function miniStorage(operation){
 return withTools('mini-status',async()=>{
  const {bot,user_id,url}=miniSelection(),key=$('mini-storage-key').value;
  if(operation!=='get_keys'&&!/^[A-Za-z0-9_-]{1,128}$/.test(key))throw Error('Invalid storage key');
  const payload={user_id,url,operation,...(operation==='set'?{key,value:$('mini-storage-value').value}:operation==='get_keys'?{}:{keys:[key]})};
  const result=await api('POST',payload,'mini-app/storage',bot);
  setText('mini-storage-result',JSON.stringify(result,null,2));setText('mini-status','Storage operation completed');
 });
}
for(const [id,operation] of [['set','set'],['get','get'],['list','get_keys'],['remove','remove']])$('mini-storage-'+id).addEventListener('click',()=>miniStorage(operation));
$('mini-data-form').addEventListener('submit',e=>{
 e.preventDefault();void withTools('mini-status',async()=>{
  const {bot,user_id,url}=miniSelection(),data=$('mini-data').value,button_text=$('mini-button-text').value;
  if(!data||new TextEncoder().encode(data).length>4096)throw Error('Invalid Web App data length');
  const result=await api('POST',{user_id,url,data,button_text},'mini-app/data',bot);
  setText('mini-data-result','Service message #'+result.message_id+' queued');$('mini-data').value='';setText('mini-status','Data injected');
 });
});
let starsState=null,starsAttempt=null,starsSubscription='';
function clearStarsSubscription(){
 starsSubscription='';$('stars-renew').disabled=true;$('stars-subscription-save').disabled=true;
 setText('stars-subscription-result','No subscription loaded.');
}
function clearStarsAttempt(){
 starsAttempt=null;$('stars-link-status').disabled=true;setText('stars-checkout-result','No checkout submitted.');
}
function invalidateStars(){
 starsState=null;$('stars-loaded').disabled=true;
 $('stars-user').replaceChildren();$('stars-invoice').replaceChildren();
 $('stars-charge').value='';$('stars-link').value='';clearStarsSubscription();clearStarsAttempt();
 setText('stars-history','No payment messages loaded.');setText('stars-balance-summary','No balance loaded.');setText('stars-clock','');setText('stars-clock-result','No clock advance.');setText('stars-status','Load payments for the selected bot.');
}
function validStarsIdentifier(value,bot,prefix){
 if(typeof value!=='string'||!safeID(bot)||!value.startsWith(prefix+bot+'-'))return false;
 return safeID(value.slice((prefix+bot+'-').length));
}
function starsBot(){
 const bot=$('stars-bot').value;if(!safeID(bot))throw Error('Select a bot');return bot;
}
function starsSelection(){
 const bot=starsBot(),user=$('stars-user').value;
 if(!starsState||starsState.bot!==bot||!starsState.users.some(a=>String(a.user.id)===user))throw Error('Load payments and select a user');
 return {bot,user_id:Number(user)};
}
async function loadStarsUser(){
 const {bot,user_id}=starsSelection(),uid=String(user_id),invoiceSelect=$('stars-invoice'),previous=invoiceSelect.value;
 const [balance,messages,clock]=await Promise.all([
  api('GET',undefined,'payments/balance',bot,false,uid),api('GET',undefined,'messages',bot,false,uid),api('GET',undefined,'payments/clock',bot)
 ]);
 $('stars-balance').value=String(balance.balance);
 setText('stars-balance-summary','Balance: '+balance.balance+' XTR · reserved: '+balance.reserved+' · available: '+balance.available);
 setText('stars-clock','Payment virtual time: '+new Date(clock.unix_time*1000).toISOString());
 const invoices=messages.filter(m=>m.invoice),receipts=messages.filter(m=>m.successful_payment);
 invoiceSelect.replaceChildren();
 for(const m of invoices){
  const option=document.createElement('option');option.value=String(m.message_id);option.textContent='#'+m.message_id+' · '+m.invoice.title+' · '+m.invoice.total_amount+' XTR';invoiceSelect.append(option);
 }
 invoiceSelect.value=invoices.some(m=>String(m.message_id)===previous)?previous:String(invoices[0]?.message_id??'');
 starsState.invoiceIDs=invoices.map(m=>m.message_id);
 setText('stars-history',invoices.length||receipts.length?messages.filter(m=>m.invoice||m.successful_payment).map(m=>{
  const p=m.successful_payment;return m.invoice?'Invoice #'+m.message_id+' · '+m.invoice.title+' · '+m.invoice.total_amount+' XTR':'Receipt #'+m.message_id+' · '+p.total_amount+' XTR · '+p.invoice_payload+' · '+p.telegram_payment_charge_id+(p.is_recurring?' · recurring':'');
 }).join('\n'):'No payment messages.');
}
async function loadStars(){
 const bot=starsBot(),previous=$('stars-user').value;
 const users=await api('GET',undefined,'users',bot);starsState={bot,users,invoiceIDs:[]};
 const select=$('stars-user');select.replaceChildren();
 for(const a of users){const option=document.createElement('option');option.value=String(a.user.id);option.textContent=a.user.first_name+' · '+a.user.id;select.append(option)}
 select.value=users.some(a=>String(a.user.id)===previous)?previous:String(users[0]?.user.id??'');
 if(select.value!==previous){clearStarsAttempt();clearStarsSubscription()}
 await loadStarsUser();$('stars-loaded').disabled=false;
}
$('stars-bot').addEventListener('change',invalidateStars);
$('stars-load').addEventListener('click',()=>withTools('stars-status',async()=>{await loadStars();setText('stars-status','Stars settings loaded')}));
$('stars-user').addEventListener('change',()=>withTools('stars-status',async()=>{clearStarsAttempt();clearStarsSubscription();$('stars-charge').value='';await loadStarsUser();setText('stars-status','User selected')}));
$('stars-balance-save').addEventListener('click',()=>withTools('stars-status',async()=>{
 const {bot,user_id}=starsSelection();await api('POST',{user_id,balance:numberField('stars-balance',0,1000000000)},'payments/balance',bot);
 await loadStarsUser();setText('stars-status','Balance saved');
}));
$('stars-checkout').addEventListener('click',()=>withTools('stars-status',async()=>{
 const {bot,user_id}=starsSelection(),message_id=Number($('stars-invoice').value);
 if(!starsState.invoiceIDs.includes(message_id))throw Error('Select an invoice');
 const query=await api('POST',{user_id,message_id},'payments/checkout',bot);
 await loadStarsUser();setText('stars-checkout-result','Pending bot approval: '+query.id+' · '+query.total_amount+' XTR');setText('stars-status','Checkout queued');
}));
$('stars-link').addEventListener('input',clearStarsAttempt);
$('stars-link-checkout').addEventListener('click',()=>withTools('stars-status',async()=>{
 const {bot,user_id}=starsSelection(),link=$('stars-link').value;
 if(!validStarsIdentifier(link,bot,'https://tg-sandbox.invalid/invoice/'))throw Error('Invalid synthetic invoice link for selected bot');
 clearStarsAttempt();
 const result=await api('POST',{user_id,link},'payments/link-checkout',bot);
 starsAttempt={bot,user_id,message_id:result.message_id,query_id:result.pre_checkout_query.id};
 await loadStarsUser();$('stars-link-status').disabled=false;
 setText('stars-checkout-result','Pending bot approval: '+starsAttempt.query_id);setText('stars-status','Link checkout queued');
}));
$('stars-link-status').addEventListener('click',()=>withTools('stars-status',async()=>{
 const {bot,user_id}=starsSelection();
 if(!starsAttempt||starsAttempt.bot!==bot||starsAttempt.user_id!==user_id)throw Error('No selected link attempt');
 const {message_id,query_id}=starsAttempt;
 const result=await api('POST',{user_id,message_id,query_id},'payments/link-status',bot);
 await loadStarsUser();setText('stars-checkout-result','Link attempt: '+result.status);setText('stars-status','Link status refreshed');
}));
$('stars-charge').addEventListener('input',clearStarsSubscription);
function subscriptionAction(save){
 return withTools('stars-status',async()=>{
  const {bot,user_id}=starsSelection(),charge=$('stars-charge').value;
  if(!validStarsIdentifier(charge,bot,'sandbox-charge-'))throw Error('Invalid initial subscription charge');
  const selection=JSON.stringify({bot,user_id,charge});
  if(save&&starsSubscription!==selection)throw Error('Load subscription first');
  const result=await api('POST',{user_id,telegram_payment_charge_id:charge,...(save?{auto_renew:$('stars-renew').checked}:{})},'payments/subscription',bot);
  starsSubscription=selection;$('stars-renew').checked=result.auto_renew;$('stars-renew').disabled=result.ended||result.bot_canceled;$('stars-subscription-save').disabled=result.ended||result.bot_canceled;
  setText('stars-subscription-result',JSON.stringify(result,null,2));setText('stars-status',save?'Subscription saved':'Subscription loaded');
 });
}
$('stars-subscription-load').addEventListener('click',()=>subscriptionAction(false));
$('stars-subscription-save').addEventListener('click',()=>subscriptionAction(true));
$('stars-clock-save').addEventListener('click',()=>withTools('stars-status',async()=>{
 const {bot}=starsSelection();
 const result=await api('POST',{advance_seconds:numberField('stars-advance',1,31622400)},'payments/clock',bot);
 clearStarsSubscription();await loadStarsUser();setText('stars-clock-result',JSON.stringify(result,null,2));setText('stars-status','Clock advanced');
}));
// View navigation changes presentation only; fixture state and requests stay intact.
const workspaceViews=["workspace-view","automation","api-inspector","bot-configuration","business-workspace","mini-app-workspace","stars-workspace"];
function workspaceFromHash(hash){
 const value=typeof hash==='string'?hash.slice(1):'';
 return workspaceViews.includes(value)?value:'workspace-view';
}
function showWorkspace(id,focus=false){
 const selected=workspaceViews.includes(id)?id:'workspace-view';
 for(const view of workspaceViews){
  const panel=$(view),link=$('nav-'+view);
  panel.hidden=view!==selected;
  if(view===selected)link.setAttribute('aria-current','page');
  else link.removeAttribute('aria-current');
 }
 if(focus){
  $(selected).focus({preventScroll:true});
  window.scrollTo(0,0);
 }
 if(selected==='workspace-view')$('messages').scrollTop=$('messages').scrollHeight;
}
function initializeWorkspaceNavigation(){
 if(typeof window==='undefined')return;
 const sync=()=>showWorkspace(workspaceFromHash(window.location.hash),false);
 for(const id of workspaceViews){
  $('nav-'+id).addEventListener('click',e=>{
   if(e.button!==0||e.metaKey||e.ctrlKey||e.shiftKey||e.altKey)return;
   e.preventDefault();
   if(window.location.hash!=='#'+id)window.history.pushState(null,'','#'+id);
   showWorkspace(id,true);
  });
 }
 window.addEventListener('popstate',sync);
 window.addEventListener('hashchange',sync);
 sync();
}
initializeWorkspaceNavigation();
setInterval(refresh,800);
