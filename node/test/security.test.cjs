'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs/promises');
const os=require('node:os');
const path=require('node:path');
const http=require('node:http');
const {Sandbox}=require('../../sdk/node/index.cjs');

test('reject ambiguous JSON and cross origin before mutation',async()=>{
 const s=await Sandbox.start();
 try{
  const url=s.apiRoot+'/bot'+s.token+'/sendMessage';
  for(const body of ['{"chat_id":100001,"text":"x","Text":"y"}','{"chat_id":100001,"text":"x","text":"y"}','{"chat_id":100001,"text":"\u0000"}']){
   const r=await fetch(url,{method:'POST',headers:{'content-type':'application/json'},body});
   assert.equal(r.status,400);
  }
  const r=await fetch(s.apiRoot+'/sandbox/v1/messages',{headers:{authorization:'Bearer '+s.config.control_key,origin:'http://example.test'}});
  assert.equal(r.status,403);
  assert.deepEqual(await s.messages(),[]);
 }finally{await s.stop()}
});

test('stale writers cannot overwrite persisted state',async()=>{
 const dir=await fs.mkdtemp(path.join(os.tmpdir(),'tg-node-state-'));
 const databasePath=path.join(dir,'state.sqlite');
 let a,b;
 try{
  a=await Sandbox.start({databasePath});b=await Sandbox.start({databasePath});
  await a.sendMessage('first');
  await assert.rejects(b.sendMessage('stale'),/HTTP 503/);
  assert.deepEqual(await b.messages(),[]);
  await a.stop();a=null;await b.stop();b=null;
  a=await Sandbox.start({databasePath});
  assert.deepEqual((await a.messages()).map(m=>m.text),['first']);
 }finally{if(a)await a.stop();if(b)await b.stop();await fs.rm(dir,{recursive:true,force:true})}
});

test('opening a Go database rejects it before changing its journal mode or schema',async()=>{
 const {DatabaseSync}=require('node:sqlite');
 const dir=await fs.mkdtemp(path.join(os.tmpdir(),'tg-go-state-')),filename=path.join(dir,'go.sqlite');
 try{
  const db=new DatabaseSync(filename);
  db.exec("PRAGMA journal_mode=WAL; CREATE TABLE sandbox_state (id INTEGER PRIMARY KEY CHECK(id=1),schema_version INTEGER NOT NULL,revision INTEGER NOT NULL,payload BLOB NOT NULL)");
  db.prepare('INSERT INTO sandbox_state VALUES(1,2,7,?)').run(Buffer.from('{}'));db.close();
  await fs.chmod(filename,0o600);
  const before=await fs.readFile(filename);
  await assert.rejects(Sandbox.start({databasePath:filename}));
  assert.deepEqual(await fs.readFile(filename),before);
  const check=new DatabaseSync(filename,{readOnly:true});
  try{
   assert.equal(check.prepare('PRAGMA journal_mode').get().journal_mode,'wal');
   assert.equal(check.prepare('SELECT schema_version,revision FROM sandbox_state').get().schema_version,2);
  }finally{check.close()}
 }finally{await fs.rm(dir,{recursive:true,force:true})}
});

test('faults apply to polling and traces redact unrecognized method names',async()=>{
 const s=await Sandbox.start();
 try{
  await s.setFault({method:'getUpdates',kind:'rate_limit',count:1,retry_after:2});
  await assert.rejects(s.botApi('getUpdates'),/HTTP 429/);
  assert.deepEqual(await s.botApi('getUpdates'),[]);
  await assert.rejects(s.botApi('getSecretFixtureValue'));
  const r=await fetch(s.apiRoot+'/sandbox/v1/api-traces',{headers:{authorization:'Bearer '+s.config.control_key}});
  const traces=(await r.json()).result;
  assert.equal(traces[0].method,'unknown');
  assert.equal(traces.find(t=>t.http_status===429)?.fault,'rate_limit');
  assert.equal(JSON.stringify(traces).includes('SecretFixtureValue'),false);
 }finally{await s.stop()}
});

test('form encoded checkout answers accept Bot API boolean values',async()=>{
 const s=await Sandbox.start();
 try{
  await s.setStarsBalance(100001,100);
  const invoice=await s.botApi('sendInvoice',{chat_id:100001,title:'Item',description:'Item',payload:'item',currency:'XTR',prices:[{label:'Item',amount:10}]});
  const checkout=await s.checkoutInvoice(100001,invoice.message_id);
  const r=await fetch(s.apiRoot+'/bot'+s.token+'/answerPreCheckoutQuery',{method:'POST',body:new URLSearchParams({pre_checkout_query_id:checkout.id,ok:'true'})});
  assert.equal(r.status,200);
 }finally{await s.stop()}
});

test('a final polling acknowledgement follows cancellation of a long poll',async()=>{
 const s=await Sandbox.start();
 try{
  const controller=new AbortController(),url=s.apiRoot+'/bot'+s.token+'/getUpdates';
  const pending=fetch(url,{method:'POST',body:JSON.stringify({timeout:10}),headers:{'content-type':'application/json',connection:'close'},signal:controller.signal}).catch(()=>null);
  await new Promise(r=>setTimeout(r,25));controller.abort();
  const response=await fetch(url,{method:'POST',headers:{'content-type':'application/json',connection:'close'},body:'{"offset":1,"timeout":0}'});
  assert.equal(response.status,200);await pending;
 }finally{await s.stop()}
});

test('media routes reject unsupported fields and accept named multipart attachments',async()=>{
 const s=await Sandbox.start();
 try{
  const url=s.apiRoot+'/bot'+s.token+'/sendDocument';
  for(const body of [{chat_id:100001,document:'constructor'},{chat_id:100001,_files:{document:{name:'a.txt',data:'YQ=='}}},{chat_id:100001,document:'x',extra:true}]){
   const r=await fetch(url,{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify(body)});
   assert.equal(r.status,400);
  }
  const form=new FormData();form.set('chat_id','100001');form.set('document','attach://named');form.set('named',new Blob(['hello']),'hello.txt');
  const r=await fetch(url,{method:'POST',body:form});
  assert.equal(r.status,200);assert.equal((await r.json()).result.document.file_name,'hello.txt');
  const body=Buffer.from('--boundary\r\ncontent-disposition:form-data;name="chat_id"\r\n\r\n100001\r\n--boundary\r\ncontent-disposition:form-data;name="document"\r\n\r\nattach://named\r\n--boundary\r\ncontent-disposition:form-data;name="named";filename=hello.txt\r\ncontent-type:application/octet-stream\r\n\r\nhello\r\n--boundary--\r\n');
  const unquoted=await fetch(url,{method:'POST',headers:{'content-type':'multipart/form-data; boundary=boundary'},body});
  assert.equal(unquoted.status,200);const doc=(await unquoted.json()).result.document;assert.equal(doc.file_name,'hello.txt');
  const encoded=await fetch(s.apiRoot+'/file/bot'+encodeURIComponent(s.token)+'/documents/'+doc.file_id);
  assert.equal(encoded.status,200);assert.equal(await encoded.text(),'hello');
  const large=new FormData();large.set('chat_id','100001');large.set('document',new Blob([Buffer.alloc(1048577)]),'large.txt');
  assert.equal((await fetch(url,{method:'POST',body:large})).status,413);
  await assert.rejects(s.botApi('getFile',{file_id:'constructor'}),/HTTP 400/);
 }finally{await s.stop()}
});

test('photo uploads reject corrupt PNG checksums and malformed scanlines',async()=>{
 const {deflateSync}=require('node:zlib');
 function chunk(type,data){
  const body=Buffer.concat([Buffer.from(type),data]);let crc=0xffffffff;
  for(const byte of body){crc^=byte;for(let k=0;k<8;k++)crc=(crc>>>1)^((crc&1)?0xedb88320:0)}
  const out=Buffer.alloc(body.length+8);out.writeUInt32BE(data.length);body.copy(out,4);out.writeUInt32BE((crc^0xffffffff)>>>0,out.length-4);return out;
 }
 function png(scan){const h=Buffer.alloc(13);h.writeUInt32BE(1);h.writeUInt32BE(1,4);h[8]=8;h[9]=6;
  return Buffer.concat([Buffer.from('89504e470d0a1a0a','hex'),chunk('IHDR',h),chunk('IDAT',deflateSync(Buffer.from(scan))),chunk('IEND',Buffer.alloc(0))]);}
 const s=await Sandbox.start();
 try{
  const send=async bytes=>{const f=new FormData();f.set('chat_id','100001');f.set('photo',new Blob([bytes]),'photo.png');return fetch(s.apiRoot+'/bot'+s.token+'/sendPhoto',{method:'POST',body:f})};
  const good=png([0,1,2,3,255]);assert.equal((await send(good)).status,200);
  const corrupt=Buffer.from(good);corrupt[29]^=1;assert.equal((await send(corrupt)).status,400);
  assert.equal((await send(png([0,1]))).status,400);
  assert.equal((await send(png([5,1,2,3,255]))).status,400);
 }finally{await s.stop()}
});

test('photo uploads validate JPEG framing and reject empty scans',async()=>{
 const s=await Sandbox.start();
 try{
  const send=async bytes=>{const f=new FormData();f.set('chat_id','100001');f.set('photo',new Blob([bytes]),'photo.jpg');return fetch(s.apiRoot+'/bot'+s.token+'/sendPhoto',{method:'POST',body:f})};
  for(const name of ['photo-baseline.jpg','photo-progressive.jpg']){
   const data=await fs.readFile(path.join(__dirname,'fixtures',name));
   assert.equal((await send(data)).status,200,name);
  }
  const data=await fs.readFile(path.join(__dirname,'fixtures','photo-baseline.jpg'));
  const sos=data.indexOf(Buffer.from([255,218])),scan=sos+2+data.readUInt16BE(sos+2);
  assert.equal((await send(Buffer.concat([data.subarray(0,scan),Buffer.from([255,217])]))).status,400);
 }finally{await s.stop()}
});

test('webhook sends only to explicitly authorized loopback receiver',async()=>{
 const received=[];
 const receiver=http.createServer((req,res)=>{
  const chunks=[];req.on('data',c=>chunks.push(c));req.on('end',()=>{received.push(JSON.parse(Buffer.concat(chunks)));res.end('ok')});
 });
 await new Promise(r=>receiver.listen(0,'127.0.0.1',r));
 const s=await Sandbox.start();
 try{
  const url='http://127.0.0.1:'+receiver.address().port+'/hook';
  await assert.rejects(s.setWebhook(url),/HTTP 403/);
  await assert.rejects(s.allowWebhook('http://example.test/hook'));
  await s.allowWebhook(url);await s.setWebhook(url);
  await s.sendMessage('webhook');
  for(let i=0;i<100&&!received.length;i++)await new Promise(r=>setTimeout(r,10));
  assert.equal(received[0]?.message.text,'webhook');
  await s.deleteWebhook();
 }finally{await s.stop();await new Promise(r=>receiver.close(r))}
});
