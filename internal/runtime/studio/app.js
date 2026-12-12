'use strict';
const $=id=>document.getElementById(id);
let key='',busy=false,lastSnapshot='';
const activity=[];
function record(text){activity.unshift(new Date().toLocaleTimeString()+'  '+text);$('activity').textContent=activity.slice(0,12).join('\n');}
function status(text){$('status').textContent=text;}
function connected(value){$('connection').textContent=value?'Local runtime connected':'Disconnected';$('message').disabled=!value;$('send').disabled=!value;}
async function api(method,body){
 const res=await fetch('/sandbox/v1/messages',{method,headers:{Authorization:'Bearer '+key,'Content-Type':'application/json'},...(body?{body:JSON.stringify(body)}:{})});
 const data=await res.json();if(!res.ok||!data.ok)throw Error(data.description||'Request failed');return data.result;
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
 if(!key||busy)return;busy=true;
 try{const m=await api('GET');render(m);connected(true);status('Connected · '+m.length+' messages');}
 catch(e){status(e.message);connected(false);key='';record('Connection lost');}
 finally{busy=false;}
}
$('connect').addEventListener('submit',async e=>{e.preventDefault();if(busy)return;key=$('key').value;$('key').value='';await refresh();if(key)record('Control API connected');});
$('composer').addEventListener('submit',async e=>{e.preventDefault();if(busy||!key)return;const text=$('message').value;if(!text.trim())return;busy=true;$('send').disabled=true;
 try{await api('POST',{text});$('message').value='';record('POST /messages · accepted');}catch(err){status(err.message);record('POST /messages · failed');}
 finally{busy=false;$('send').disabled=!key;}
 await refresh();
});
setInterval(refresh,800);
