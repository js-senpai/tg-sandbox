'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const {Sandbox}=require('../../sdk/node/index.cjs');

test('deleteMessages rejects invalid parameters as a supported method',async()=>{
 const sandbox=await Sandbox.start();
 try{
  const response=await fetch(sandbox.apiRoot+'/bot'+sandbox.token+'/deleteMessages',{
   method:'POST',headers:{'content-type':'application/json'},body:'{}'
  });
  assert.equal(response.status,400);
  assert.equal((await response.json()).description,'Bad Request: invalid deletion parameters');
 }finally{await sandbox.stop()}
});

test('Bot API method names are case insensitive for reads, mutations and polling',async()=>{
 const sandbox=await Sandbox.start();
 try{
  assert.deepEqual(await sandbox.botApi('GETME'),await sandbox.botApi('getMe'));
  await sandbox.sendMessage('/start');
  const sent=await sandbox.botApi('SENDMESSAGE',{chat_id:100001,text:'reply'});
  assert.equal(sent.text,'reply');
  assert.equal((await sandbox.botApi('gEtUpDaTeS',{timeout:0}))[0].message.text,'/start');
  await assert.rejects(sandbox.botApi('NOSUCHMETHOD'),/HTTP 404/);
 }finally{await sandbox.stop()}
});

test('formatted text, captions and Business edits use Telegram entity coordinates',async()=>{
 const s=await Sandbox.start();
 try{
  const html=await s.botApi('sendMessage',{chat_id:100001,text:'😀 <b>bold</b> <a href="https://example.com">link</a>',parse_mode:'HTML'});
  assert.equal(html.text,'😀 bold link');
  assert.deepEqual(html.entities,[{type:'bold',offset:3,length:4},{type:'text_link',offset:8,length:4,url:'https://example.com'}]);
  const md=await s.botApi('editMessageText',{chat_id:100001,message_id:html.message_id,text:'*bold* _italic_',parse_mode:'MarkdownV2'});
  assert.equal(md.text,'bold italic');
  assert.deepEqual(md.entities,[{type:'bold',offset:0,length:4},{type:'italic',offset:5,length:6}]);
  const document=await s.sendDocument(100001,Buffer.from('file'),'f.txt');
  const caption=await s.botApi('editMessageCaption',{chat_id:100001,message_id:document.message_id,caption:'<u>caption</u>',parse_mode:'HTML'});
  assert.equal(caption.caption,'caption');
  assert.deepEqual(caption.caption_entities,[{type:'underline',offset:0,length:7}]);
  const owner=(await s.createUser({first_name:'Owner'})).user.id;
  await s.setBusinessAccount(owner,true);
  await s.setBusinessEligibility(true);
  const c=await s.setBusinessConnection(owner,true,{can_reply:true});
  await s.selectBusinessChat(c.id,100001,true);
  await s.injectBusinessMessage(c.id,100001,'question');
  const reply=await s.botApi('sendMessage',{business_connection_id:c.id,chat_id:100001,text:'reply'});
  const edited=await s.botApi('editMessageText',{business_connection_id:c.id,chat_id:100001,message_id:reply.message_id,text:'<b>updated</b>',parse_mode:'HTML'});
  assert.equal(edited.text,'updated');
  assert.deepEqual(edited.entities,[{type:'bold',offset:0,length:7}]);
  await assert.rejects(s.botApi('sendMessage',{chat_id:100001,text:'😀x',entities:[{type:'bold',offset:1,length:1}]}),/HTTP 400/);
 }finally{await s.stop()}
});

test('typed media upload, same-type reuse and local download',async()=>{
 const s=await Sandbox.start();
 try{
  const types=[
   ['Video','video',Buffer.from('00000018667479706d703432','hex'),{duration:'4',width:'320',height:'240'}],
   ['Audio','audio',Buffer.from('ID3sample'),{duration:'4',title:'Fixture'}],
   ['Voice','voice',Buffer.from('OggSsample'),{duration:'4'}],
   ['Animation','animation',Buffer.from('GIF89asample'),{duration:'4',width:'320',height:'240'}],
   ['VideoNote','video_note',Buffer.from('00000018667479706d703432','hex'),{duration:'4',length:'240'}],
   ['Sticker','sticker',Buffer.from('RIFF0000WEBPsample'),{}]
  ];
  for(const [method,kind,bytes,params] of types){
   const form=new FormData();form.append('chat_id','100001');form.append(kind,new Blob([bytes]),kind+'.fixture');
   for(const [key,value] of Object.entries(params))form.append(key,value);
   const response=await fetch(s.apiRoot+'/bot'+s.token+'/send'+method,{method:'POST',body:form});
   assert.equal(response.status,200);
   const result=(await response.json()).result[kind];
   assert.equal(result.file_size,bytes.length);
   const repeated=await s.botApi('send'+method,{chat_id:100001,[kind]:result.file_id});
   assert.deepEqual(repeated[kind],result);
   const info=await s.botApi('getFile',{file_id:result.file_id});
   const download=await fetch(s.apiRoot+'/file/bot'+s.token+'/'+info.file_path);
   assert.deepEqual(Buffer.from(await download.arrayBuffer()),bytes);
   await assert.rejects(s.botApi('sendDocument',{chat_id:100001,document:result.file_id}),/HTTP 400/);
   await assert.rejects(s.botApi('send'+method,{chat_id:100001,[kind]:'https://example.com/source'}),/HTTP 400/);
  }
 }finally{await s.stop()}
});

test('video and photo mix in an album; audio remains homogeneous',async()=>{
 const s=await Sandbox.start();
 try{
  const form=new FormData();form.append('chat_id','100001');
  const png=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC','base64');
  form.append('photo',new Blob([png]),'one.png');
  form.append('video',new Blob([Buffer.from('00000018667479706d703432','hex')]),'two.mp4');
  form.append('media',JSON.stringify([{type:'photo',media:'attach://photo'},{type:'video',media:'attach://video',duration:3,width:320,height:240}]));
  const response=await fetch(s.apiRoot+'/bot'+s.token+'/sendMediaGroup',{method:'POST',body:form});
  assert.equal(response.status,200,await response.clone().text());
  const [photo,video]=(await response.json()).result;
  assert.equal(photo.media_group_id,video.media_group_id);
  assert.equal(video.video.duration,3);
  await assert.rejects(s.botApi('sendMediaGroup',{chat_id:100001,media:[{type:'photo',media:photo.photo[0].file_id},{type:'audio',media:video.video.file_id}]}),/HTTP 400/);
 }finally{await s.stop()}
});
