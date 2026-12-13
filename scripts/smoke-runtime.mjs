import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {once} from 'node:events';
const child=spawn('./sandbox',['-port','0'],{stdio:['ignore','pipe','pipe']});
let output='',stderr='';
child.stdout.setEncoding('utf8');child.stderr.setEncoding('utf8');
child.stdout.on('data',s=>{output+=s});child.stderr.on('data',s=>{stderr+=s});
const exited=once(child,'exit');
const until=Date.now()+8000;
try{
 while(!/Local control key: [a-f0-9]+\n/.test(output)){
  if(child.exitCode!==null||Date.now()>until)throw Error('Runtime failed to become ready: '+stderr);
  await new Promise(r=>setTimeout(r,50));
 }
 const root=output.match(/Bot API root: (http:\/\/127\.0\.0\.1:\d+)/)[1];
 const token=output.match(/Synthetic bot token: (\S+)/)[1];
 const key=output.match(/Local control key: (\S+)/)[1];
 async function api(path,body,keyHeader){
  const r=await fetch(root+path,{method:body?'POST':'GET',headers:{'Content-Type':'application/json',...(keyHeader?{Authorization:'Bearer '+keyHeader}:{})},...(body?{body:JSON.stringify(body)}:{})});
  assert.equal(r.status,200);const j=await r.json();assert.equal(j.ok,true);return j.result;
 }
 assert.equal((await api('/health')).status,'ready');
 const studio=await fetch(root+'/studio/');assert.equal(studio.status,200);assert.match(await studio.text(),/TG Sandbox Studio/);
 const css=await fetch(root+'/studio/style.css');assert.equal(css.status,200);assert.match(await css.text(),/color-scheme:dark/);
 const js=await fetch(root+'/studio/app.js');assert.equal(js.status,200);const source=await js.text();assert.ok(source.includes("'/sandbox/v1/'"));assert.match(source,/controlRoutes=new Set\(\['messages'/);assert.match(source,/api-traces/);
 await api('/sandbox/v1/messages',{text:'/start'},key);
 assert.equal((await api('/bot'+token+'/getUpdates',{}))[0].message.text,'/start');
 await api('/bot'+token+'/sendMessage',{chat_id:100001,text:'Hello from the smoke test'});
 const messages=await api('/sandbox/v1/messages',null,key);
 assert.deepEqual(messages.map(m=>m.text),['/start','Hello from the smoke test']);
 console.log('Process smoke: health, Studio assets, synthetic update and bot reply passed');
}finally{
 child.kill('SIGTERM');
 const timer=setTimeout(()=>child.kill('SIGKILL'),6000);timer.unref();
 await exited;clearTimeout(timer);
}

