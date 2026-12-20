'use strict';
const emojiReactions=new Set('👍 👎 ❤ ❤️ 🔥 🥰 👏 😁 🤔 🤯 😱 🤬 😢 🎉 🤩 🤮 💩 🙏 👌 🕊 🕊️ 🤡 🥱 🥴 😍 🐳 ❤‍🔥 ❤️‍🔥 🌚 🌭 💯 🤣 ⚡ 🍌 🏆 💔 🤨 😐 🍓 🍾 💋 🖕 😈 😴 😭 🤓 👻 👨‍💻 👀 🎃 🙈 😇 😨 🤝 ✍ ✍️ 🤗 🫡 🎅 🎄 ☃ ☃️ 💅 🤪 🗿 🆒 💘 🙉 🦄 😘 💊 🙊 😎 👾 🤷‍♂ 🤷‍♂️ 🤷 🤷‍♀ 🤷‍♀️ 😡'.split(' '));
function create(ctx){
 const {clone,bad,fail,number,only,account,message,bot,userChat,enqueue,groupSend,groupHistory}=ctx;
 function list(value){
  if(typeof value==='string'){try{value=JSON.parse(value)}catch{bad('invalid list parameter')}}
  if(!Array.isArray(value))bad('invalid list parameter');return value;
 }
 function bool(q,key,fallback){
  const value=q[key]??fallback;
  if(value===true||value==='true'||value==='1')return true;
  if(value===false||value==='false'||value==='0')return false;
  bad('invalid boolean parameter');
 }
 function destination(p,id){
  if(id<0){const m=groupSend(p,id,'');for(const copy of copies(p,m))delete copy.text;return m}
  const a=account(p,id);if(a.blocked||!a.started)fail(403,'Forbidden: virtual chat inaccessible');
  return message(p,bot(p),userChat(a.user));
 }
 function copies(p,m){
  return m.chat.id<0?groupHistory(m.chat.id).flatMap(e=>e.messages.filter(x=>x.chat.id===m.chat.id&&x.message_id===m.message_id)):[m];
 }
 function find(p,chat,id){const m=p.messages.find(m=>m.chat.id===chat&&m.message_id===id);if(!m)bad('message not found');return m}
 function polls(p){return p.pollVotes??={}}
 function inline(p){return p.inlineQueries??={}}
 function reactions(p){return p.messageReactions??={}}
 const text=(value,min,max)=>typeof value==='string'&&Array.from(value).length>=min&&Array.from(value).length<=max;
 function membership(p,chat,uid){
  const a=account(p,uid);
  if(chat>0){if(chat!==uid||a.blocked||!a.started)fail(403,'Forbidden: virtual chat inaccessible')}
  else{if(!['member','administrator','creator','restricted'].includes(p.groups[chat]?.members[uid]?.status))fail(403,'Forbidden: not a chat member')}
  return a;
 }
 function reactionList(value){
  const items=list(value);
  if(items.length>1)bad('invalid reaction');
  for(const v of items){
   if(!v||typeof v!=='object'||!only(v,v.type==='emoji'?['type','emoji']:['type','custom_emoji_id'])||
      !(v.type==='emoji'&&emojiReactions.has(v.emoji)||v.type==='custom_emoji'&&text(v.custom_emoji_id,1,128)))bad('invalid reaction');
  }
  return items;
 }
 function setReaction(p,m,uid,value,incoming){
  const key=m.chat.id+':'+m.message_id+':'+uid;
  const peers=m.chat.id<0?groupHistory(m.chat.id):[p];
  const old=reactions(p)[key]??[];
  if(JSON.stringify(old)===JSON.stringify(value))return true;
  for(const peer of peers){
   const store=reactions(peer);
   if(value.length)store[key]=clone(value);else delete store[key];
   if(incoming&&peer.allowed.message_reaction===true&&
      m.chat.id<0&&peer.groups[m.chat.id]?.members[peer.bot.id]?.status==='administrator'){
    enqueue(peer,'message_reaction',{chat:clone(m.chat),message_id:m.message_id,user:clone(account(p,uid).user),date:Math.floor(Date.now()/1000),old_reaction:old,new_reaction:value});
   }
  }
  return true;
 }
 function botMethod(p,method,q){
  if(method==='sendPoll'){
   if(!only(q,['chat_id','question','options','is_anonymous','type','allows_multiple_answers','correct_option_id','explanation','is_closed']))bad('unsupported poll parameter');
   const opts=list(q.options),type=q.type??'regular',multiple=bool(q,'allows_multiple_answers',false);
   if(!text(q.question,1,300)||opts.length<2||opts.length>12||!['regular','quiz'].includes(type)||type==='quiz'&&multiple)bad('invalid poll');
   const options=opts.map(o=>{const value=typeof o==='string'?o:o?.text;if(!text(value,1,100)||typeof o==='object'&&!only(o,['text']))bad('invalid poll option');return {text:value,voter_count:0}});
   const correct=number(q.correct_option_id,-1);
   if(type==='quiz'&&(correct<0||correct>=options.length)||type==='regular'&&q.correct_option_id!==undefined||q.explanation!==undefined&&!text(q.explanation,0,200))bad('invalid poll answer');
   const chatId=number(q.chat_id);if(!Number.isSafeInteger(chatId)||chatId===0)bad('invalid poll chat');
   const m=destination(p,chatId),id='sandbox-poll-'+p.bot.id+'-'+m.message_id;
   if(Object.keys(polls(p)).length>=10000)fail(429,'Sandbox poll capacity reached');
   const poll={id,question:q.question,options,total_voter_count:0,is_closed:bool(q,'is_closed',false),is_anonymous:bool(q,'is_anonymous',true),type,allows_multiple_answers:multiple,...(type==='quiz'?{correct_option_id:correct}:{}),...(q.explanation===undefined?{}:{explanation:q.explanation})};
   polls(p)[id]={chat_id:m.chat.id,message_id:m.message_id,votes:{}};
   for(const copy of copies(p,m))copy.poll=clone(poll);
   return copies(p,m)[0];
  }
  if(method==='stopPoll'){
   if(!only(q,['chat_id','message_id']))bad('unsupported stop poll parameter');
   const m=find(p,number(q.chat_id),number(q.message_id));
   if(!m.poll||!polls(p)[m.poll.id]||m.poll.is_closed)bad('poll cannot be stopped');
   const poll={...clone(m.poll),is_closed:true};
   for(const copy of copies(p,m))copy.poll=clone(poll);
   enqueue(p,'poll',poll);return poll;
  }
  if(method==='setMessageReaction'){
   if(!only(q,['chat_id','message_id','reaction','is_big']))bad('invalid reaction parameters');
   bool(q,'is_big',false);const m=find(p,number(q.chat_id),number(q.message_id));
   if(m.chat.id<0&&!['member','administrator','creator','restricted'].includes(p.groups[m.chat.id]?.members[p.bot.id]?.status))fail(403,'Forbidden: not a chat member');
   return setReaction(p,m,p.bot.id,reactionList(q.reaction??[]),false);
  }
  if(!only(q,['inline_query_id','results','cache_time','is_personal','next_offset']))bad('unsupported inline answer parameter');
  const query=typeof q.inline_query_id==='string'&&Object.hasOwn(inline(p),q.inline_query_id)?inline(p)[q.inline_query_id]:null;
  const results=list(q.results);
  if(!query||query.answered||results.length>50)bad('inline query not found or already answered');
  const ids=new Set();
  for(const r of results){
   if(!r||r.type!=='article'||!text(r.id,1,64)||ids.has(r.id)||!text(r.title,1,256)||!text(r.input_message_content?.message_text,1,4096))bad('invalid inline result');
   ids.add(r.id);
  }
  if(q.cache_time!==undefined&&!(number(q.cache_time)>=0)||q.next_offset!==undefined&&!text(q.next_offset,0,64))bad('invalid inline answer parameter');
  bool(q,'is_personal',false);
  query.answered=true;query.results=clone(results);return true;
 }
 function control(p,route,q,method){
  if(route==='polls/votes'){
   if(method==='GET')return clone(polls(p));
   if(!only(q,['user_id','poll_id','option_ids']))bad('invalid poll vote parameter');
   const state=typeof q.poll_id==='string'&&Object.hasOwn(polls(p),q.poll_id)?polls(p)[q.poll_id]:null;if(!state)bad('poll not found');
   const m=find(p,state.chat_id,state.message_id),poll=clone(m.poll),uid=number(q.user_id),a=membership(p,m.chat.id,uid);
   const ids=list(q.option_ids);
   if(poll.is_closed||!poll.allows_multiple_answers&&ids.length>1||ids.some(id=>!Number.isInteger(id)||id<0||id>=poll.options.length)||new Set(ids).size!==ids.length)bad('invalid poll vote');
   if(poll.type==='quiz'&&state.votes[uid])bad('quiz answer cannot be changed');
   if(ids.length)state.votes[uid]=ids;else delete state.votes[uid];
   poll.total_voter_count=Object.keys(state.votes).length;
   for(let i=0;i<poll.options.length;i++)poll.options[i].voter_count=Object.values(state.votes).filter(v=>v.includes(i)).length;
   for(const copy of copies(p,m))copy.poll=clone(poll);
   const answer={poll_id:poll.id,user:clone(a.user),option_ids:ids};
   if(!poll.is_anonymous)enqueue(p,'poll_answer',answer);
   enqueue(p,'poll',poll);return poll;
  }
  if(route==='reactions'){
   if(method==='GET')return clone(reactions(p));
   if(!only(q,['chat_id','message_id','user_id','reaction']))bad('invalid reaction parameters');
   const m=find(p,number(q.chat_id),number(q.message_id)),uid=number(q.user_id);
   membership(p,m.chat.id,uid);
   return setReaction(p,m,uid,reactionList(q.reaction),true);
  }
  if(method==='GET')return clone(Object.values(inline(p)));
  if(!only(q,['user_id','query','offset','chat_type'])||!text(q.query,0,256)||!text(q.offset??'',0,64))bad('invalid inline query');
  if(q.chat_type!==undefined&&!['sender','private','group','supergroup','channel'].includes(q.chat_type))bad('invalid inline chat type');
  const a=account(p,number(q.user_id));if(a.blocked)fail(403,'Forbidden: virtual user has blocked bot');
  if(Object.keys(inline(p)).length>=10000)fail(429,'Sandbox inline query capacity reached');
  const id='sandbox-inline-'+p.bot.id+'-'+(p.nextInline=(p.nextInline??0)+1);
  const query={id,from:clone(a.user),query:q.query,offset:q.offset??'',...(q.chat_type?{chat_type:q.chat_type}:{})};
  inline(p)[id]={query,answered:false};enqueue(p,'inline_query',query);return query;
 }
 return {bot:botMethod,control};
}
module.exports={create};
