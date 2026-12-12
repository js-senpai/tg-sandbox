import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {once} from 'node:events';
const suite=process.argv[2];
const cases=suite==='node'?['telegraf','grammy']:suite==='python'?['aiogram','ptb']:[];
assert.ok(cases.length,'Specify node or python');
for(const kind of cases){
 const child=spawn('./sandbox',['-port','0'],{stdio:['ignore','pipe','pipe']});
 let output='',stderr='';
 child.stdout.setEncoding('utf8');child.stderr.setEncoding('utf8');
 child.stdout.on('data',s=>{output+=s});child.stderr.on('data',s=>{stderr+=s});
 const exited=once(child,'exit');
 let fixture;
 try{
  const deadline=Date.now()+8000;
  while(!/Local control key: [a-f0-9]+\n/.test(output)){
   if(child.exitCode!==null||Date.now()>deadline)throw Error('Runtime startup failed: '+stderr);
   await new Promise(r=>setTimeout(r,50));
  }
  const root=output.match(/Bot API root: (http:\/\/127\.0\.0\.1:\d+)/)[1];
  const token=output.match(/Synthetic bot token: (\S+)/)[1];
  const key=output.match(/Local control key: (\S+)/)[1];
  async function api(path,body,auth){
   const r=await fetch(root+path,{method:body?'POST':'GET',headers:{'Content-Type':'application/json',...(auth?{Authorization:'Bearer '+key}:{})},...(body?{body:JSON.stringify(body)}:{})});
   assert.equal(r.status,200);const j=await r.json();assert.equal(j.ok,true);return j.result;
  }
  await api('/sandbox/v1/messages',{text:'/start'},true);
  const cmd=suite==='node'?process.execPath:'python';
  const args=suite==='node'?['compatibility/node/fixture.mjs',kind]:['compatibility/python/fixture.py',kind];
  fixture=spawn(cmd,args,{env:{...process.env,TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token},stdio:['ignore','pipe','pipe']});
  let log='';fixture.stdout.on('data',s=>{log+=s});fixture.stderr.on('data',s=>{log+=s});
  const timer=setTimeout(()=>fixture.kill('SIGKILL'),30000);
  let code;try{[code]=await once(fixture,'exit')}finally{clearTimeout(timer)}
  console.log(log.replaceAll(token,'[synthetic-token]').replaceAll(key,'[control-key]'));
  assert.equal(code,0,kind+' fixture failed');
  const messages=await api('/sandbox/v1/messages',null,true);
  assert.deepEqual(messages.map(m=>m.text),['/start','reply from '+kind]);
  assert.deepEqual(await api('/bot'+token+'/getUpdates',{}),[]);
  console.log(kind+': update, real handler, reply and acknowledgement verified');
 }finally{
  if(fixture?.exitCode===null&&fixture?.signalCode===null)fixture.kill('SIGKILL');
  child.kill('SIGTERM');
  const timer=setTimeout(()=>child.kill('SIGKILL'),6000);timer.unref();
  await exited;clearTimeout(timer);
 }
}

