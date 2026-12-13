'use strict';
const $=id=>document.getElementById(id);
let key='',busy=false,chatSending=false,toolsBusy=false,isConnected=false,lastSnapshot='';
let steps=[];
let botID='',workspaceBot='',workspaceUser='',botProfiles=[],accounts=[];
let historyGeneration=0;
const activity=[];
function record(text){activity.unshift(new Date().toLocaleTimeString()+'  '+text);$('activity').textContent=activity.slice(0,12).join('\n');}
function status(text){$('status').textContent=text;}
function connected(value){isConnected=value;$('connection').textContent=value?'Local runtime connected':'Disconnected';$('message').disabled=!value||toolsBusy||chatSending||!workspaceUser;$('send').disabled=!value||toolsBusy||chatSending||!workspaceUser;$('workspace-controls').disabled=!value||toolsBusy||chatSending;$('automation-controls').disabled=!value||toolsBusy||chatSending;$('scenario-run').disabled=!value||toolsBusy||chatSending;$('connect').querySelector?.('button')?.toggleAttribute('disabled',toolsBusy);}
const controlRoutes=new Set(['messages','bots','users','scenarios/run','scenarios/validate','snapshots','faults']);
const safeID=value=>/^[1-9][0-9]*$/.test(String(value))&&Number.isSafeInteger(Number(value));
async function api(method,body,path='messages',scope='',raw=false,chat=''){
 const accountRoute=/^users\/([1-9][0-9]*)\/(settings|attach)$/.exec(path);
 if((!controlRoutes.has(path)&&!(accountRoute&&safeID(accountRoute[1])))||scope&&(!safeID(scope)||!(['messages','users','scenarios/run','scenarios/validate','faults'].includes(path)||accountRoute))||chat&&(method!=='GET'||path!=='messages'||!safeID(chat)))throw Error('Invalid local control route');
 const url='/sandbox/v1/'+(scope?'bots/'+scope+'/':'')+path+(chat?'?chat_id='+chat:'');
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
  meta.textContent=sender+' · '+new Date(msg.date*1000).toLocaleTimeString();el.append(meta);$('messages').append(el);
 }
 lastSnapshot=snapshot;if(nearBottom)$('messages').scrollTop=$('messages').scrollHeight;
}
async function refresh(){
 if(!key||busy||toolsBusy||chatSending)return;busy=true;
 const gen=historyGeneration;
 try{const m=await api('GET',undefined,'messages',workspaceBot,false,workspaceUser);if(gen===historyGeneration&&!toolsBusy){render(m);connected(true);status('Connected · '+m.length+' messages');}}
 catch(e){if(gen===historyGeneration&&!toolsBusy&&!chatSending){status(e.message);connected(false);key='';record('Connection lost');}}
 finally{busy=false;}
}
$('connect').addEventListener('submit',async e=>{
 e.preventDefault();if(busy||toolsBusy||chatSending)return;
 key=$('key').value;$('key').value='';busy=true;connected(false);
 try{
  await loadBots();await loadAccounts();await loadWorkspaceHistory();await loadSnapshots();await loadFaults();
  connected(true);status('Connected');setText('account-status','Workspace ready');$('automation-status').textContent='Ready · local control API';record('Control API connected');
 }catch(err){key='';connected(false);status(err.message);$('automation-status').textContent='Connection failed.'}
 finally{busy=false}
});
$('composer').addEventListener('submit',async e=>{e.preventDefault();if(chatSending||toolsBusy||!isConnected||!key)return;const text=$('message').value;if(!text.trim())return;historyGeneration++;chatSending=true;connected(true);$('send').disabled=true;
 try{await api('POST',{text,user_id:Number(workspaceUser)},'messages',workspaceBot);$('message').value='';record('POST /messages · accepted');}catch(err){status(err.message);record('POST /messages · failed');}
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
 toolsBusy=true;connected(true);setText(output,'Working…');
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
$('bots-refresh').addEventListener('click',()=>withTools('automation-status',async()=>{await loadBots();await loadAccounts();await loadWorkspaceHistory();await loadFaults();setText('automation-status','Bot list refreshed')}));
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
  if(action==='restore'){lastSnapshot='';historyGeneration++;await loadAccounts();await loadWorkspaceHistory();await loadFaults();setText('scenario-result','Environment restored. Reset external client offsets before replay.')}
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
 setText('chat-title',bot?.first_name??'Sandbox Bot');
 setText('chat-scope',account?'Private chat · '+account.user.first_name+' · '+workspaceUser:'No chat selected');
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
 historyGeneration++;lastSnapshot='';$('messages').replaceChildren();
 if(workspaceUser)render(await api('GET',undefined,'messages',workspaceBot,false,workspaceUser));
}
$('workspace-bot').addEventListener('change',()=>{
 const next=$('workspace-bot').value;
 if(!isConnected||toolsBusy||chatSending)return;
 void withTools('account-status',async()=>{
  workspaceBot=next;workspaceUser='';historyGeneration++;$('messages').replaceChildren();
  fillBotSelect('attach-source-bot','',workspaceBot);
  await loadAccounts();await loadWorkspaceHistory();setText('account-status','Chat bot selected');
 });
});
$('workspace-user').addEventListener('change',()=>{
 const next=$('workspace-user').value;
 if(!isConnected||toolsBusy||chatSending)return;
 void withTools('account-status',async()=>{
  workspaceUser=next;showAccount();await loadWorkspaceHistory();setText('account-status','Private chat selected');
 });
});
$('accounts-refresh').addEventListener('click',()=>withTools('account-status',async()=>{await loadBots();await loadAccounts();await loadWorkspaceHistory();await loadFaults();setText('account-status','Accounts refreshed')}));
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
  await loadBots();await loadAccounts();setText('account-status','Bot created');
 });
});
setInterval(refresh,800);
