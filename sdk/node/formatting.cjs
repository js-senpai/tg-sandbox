'use strict';
const styles={b:'bold',strong:'bold',i:'italic',em:'italic',u:'underline',ins:'underline',s:'strikethrough',strike:'strikethrough',del:'strikethrough','tg-spoiler':'spoiler',span:'spoiler',a:'text_link',code:'code',pre:'pre',blockquote:'blockquote','tg-emoji':'custom_emoji'};
const types=new Set([...Object.values(styles),'expandable_blockquote','mention','hashtag','cashtag','bot_command','url','email','phone_number','text_mention']);
const structured={text_link:'url',text_mention:'user',custom_emoji:'custom_emoji_id',pre:'language'};
const stylesNest=new Set(['bold','italic','underline','strikethrough','spoiler']);
function canNest(a,b){
 if(['code','pre'].includes(a)||['code','pre'].includes(b))return false;
 if(['blockquote','expandable_blockquote'].includes(a)&&['blockquote','expandable_blockquote'].includes(b))return false;
 return stylesNest.has(a)||stylesNest.has(b);
}
function formatError(){throw Error('invalid text entities')}
function decode(text){
 return text.replace(/&(?:amp|lt|gt|quot|#\d+|#x[\da-f]+);|&/gi,value=>{
  const known={'&amp;':'&','&lt;':'<','&gt;':'>','&quot;':'"'};
  if(known[value])return known[value];
  if(value==='&')formatError();
  const code=value[2].toLowerCase()==='x'?parseInt(value.slice(3,-1),16):Number(value.slice(2,-1));
  if(!Number.isInteger(code)||code<=0||code>0x10ffff||code>=0xd800&&code<=0xdfff)formatError();
  return String.fromCodePoint(code);
 });
}
function html(input){
 let text='',index=0;
 const stack=[],entities=[];
 for(const token of input.matchAll(/<[^<>]*>|[^<]+|</g)){
  if(token.index!==index)formatError();index+=token[0].length;
  const value=token[0];
  if(!value.startsWith('<')){text+=decode(value);continue}
  const close=/^<\/([a-z-]+)>$/i.exec(value);
  if(close){
   const active=stack.pop();
   if(!active||active.tag!==close[1].toLowerCase())formatError();
   if(active.type&&text.length>active.offset){delete active.tag;active.length=text.length-active.offset;entities.push(active)}
   continue;
  }
  if(!value.endsWith('>'))formatError();
  let end=1;while(end<value.length-1&&/[a-z-]/i.test(value[end]))end++;
  if(end===1)formatError();
  const tag=value.slice(1,end).toLowerCase(),attrs=value.slice(end,-1).trim();
  if(!Object.hasOwn(styles,tag))formatError();
  const entity={tag,type:styles[tag],offset:text.length};
  const attr=(key)=>new RegExp('^'+key+'\\s*=\\s*("([^"]*)"|\'([^\']*)\')$','i').exec(attrs);
  if(tag==='a'){
   const link=attr('href');if(!link)formatError();entity.url=decode(link[2]??link[3]);
  }else if(tag==='tg-emoji'){
   const emoji=attr('emoji-id');if(!emoji)formatError();entity.custom_emoji_id=emoji[2]??emoji[3];
  }else if(tag==='span'){
   const cls=attr('class');if(!cls||(cls[2]??cls[3])!=='tg-spoiler')formatError();
  }else if(tag==='blockquote'&&attrs==='expandable')entity.type='expandable_blockquote';
  else if(tag==='code'&&stack.at(-1)?.type==='pre'){
   if(attrs){const cls=attr('class');const lang=cls&&(cls[2]??cls[3]);if(!lang?.startsWith('language-'))formatError();stack.at(-1).language=lang.slice(9)}
   entity.type=null;
  }else if(attrs)formatError();
  if(stack.length>=64)formatError();
  stack.push(entity);
 }
 if(stack.length||index!==input.length)formatError();
 return {text,entities:sort(entities)};
}
function sort(entities){return entities.sort((a,b)=>a.offset-b.offset||b.length-a.length)}
const markers={'*':'bold','_':'italic','__':'underline','~':'strikethrough','||':'spoiler'};
function markdown(input,legacy=false){
 if(!legacy&&/^>/m.test(input))return quotedMarkdown(input);
 let text='',i=0;
 const stack=[],entities=[];
 const end=(item)=>{if(text.length>item.offset)entities.push({type:item.type,offset:item.offset,length:text.length-item.offset,...(item.url?{url:item.url}:{})})};
 while(i<input.length){
  const c=input[i];
  if(c==='\\'&&i+1<input.length&&input.charCodeAt(i+1)<=126){text+=input[i+1];i+=2;continue}
  if(input.startsWith('```',i)){
   const close=input.indexOf('```',i+3);if(close<0)formatError();
   let body=input.slice(i+3,close),language;
   const first=/^([^\n]*)\n/.exec(body);
   if(first){language=first[1];body=body.slice(first[0].length)}
   const value=body.replace(/\\([`\\])/g,'$1');
   if(value)entities.push({type:'pre',offset:text.length,length:value.length,...(language?{language}:{})});
   text+=value;i=close+3;continue;
  }
  if(c==='`'){
   let j=i+1,value='';
   for(;j<input.length&&input[j]!=='`';j++){if(input[j]==='\\'&&['`','\\'].includes(input[j+1]))j++;value+=input[j]}
   if(j===input.length)formatError();
   if(value)entities.push({type:'code',offset:text.length,length:value.length});
   text+=value;i=j+1;continue;
  }
  if(c==='['){stack.push({marker:'[',type:'text_link',offset:text.length});i++;continue}
  if(c===']'&&stack.at(-1)?.marker==='['&&input[i+1]==='('){
   let j=i+2,url='';
   for(;j<input.length&&input[j]!==')';j++){if(input[j]==='\\'&&[')','\\'].includes(input[j+1]))j++;url+=input[j]}
   if(j===input.length||!url)formatError();
   const active=stack.pop();active.url=url;end(active);i=j+1;continue;
  }
  const marker=(!legacy&&['__','||'].find(m=>input.startsWith(m,i)))||((legacy?['*','_']:['*','_','~']).includes(c)?c:null);
  if(marker){
   if(stack.at(-1)?.marker===marker)end(stack.pop());
   else{if(stack.length>=64)formatError();stack.push({marker,type:markers[marker],offset:text.length})}
   i+=marker.length;continue;
  }
  if(!legacy&&'_*[]()~`>#+-=|{}.!'.includes(c))formatError();
  text+=c;i++;
 }
 if(stack.length)formatError();
 return {text,entities:sort(entities)};
}
function quotedMarkdown(input){
 let text='',entities=[],lines=input.split('\n');
 for(let i=0;i<lines.length;){
  if(i){text+='\n'}
  const quote=lines[i].startsWith('>');
  let body=quote?lines[i].slice(1):lines[i];
  i++;
  if(quote)while(i<lines.length&&lines[i].startsWith('>')){body+='\n'+lines[i].slice(1);i++}
  const expandable=quote&&body.endsWith('||');
  if(expandable)body=body.slice(0,-2);
  const start=text.length,result=markdown(body);
  text+=result.text;
  entities.push(...result.entities.map(e=>({...e,offset:e.offset+start})));
  if(quote&&result.text.length)entities.push({type:expandable?'expandable_blockquote':'blockquote',offset:start,length:result.text.length});
 }
 return {text,entities:sort(entities)};
}
function explicit(text,entities){
 if(typeof entities==='string'){try{entities=JSON.parse(entities)}catch{formatError()}}
 if(!Array.isArray(entities)||entities.length>100)formatError();
 const boundary=index=>index===0||index===text.length||!(text.charCodeAt(index)>=0xdc00&&text.charCodeAt(index)<=0xdfff&&text.charCodeAt(index-1)>=0xd800&&text.charCodeAt(index-1)<=0xdbff);
 for(const entity of entities){
  if(!entity||!types.has(entity.type)||!Number.isSafeInteger(entity.offset)||!Number.isSafeInteger(entity.length)||entity.offset<0||entity.length<=0||entity.offset+entity.length>text.length||!boundary(entity.offset)||!boundary(entity.offset+entity.length))formatError();
  const extra=structured[entity.type];
  if(Object.keys(entity).some(key=>!['type','offset','length',extra].includes(key)))formatError();
  if(extra==='user'){
   if(!entity.user||!Number.isSafeInteger(entity.user.id)||entity.user.id<=0)formatError();
  }else if(extra&&extra!=='language'){
   if(typeof entity[extra]!=='string'||!entity[extra])formatError();
  }else if(extra==='language'&&entity.language!==undefined&&typeof entity.language!=='string')formatError();
 }
 const result=sort(entities.map(e=>({...e})));
 for(let i=0;i<result.length;i++){
  const end=result[i].offset+result[i].length;
  for(const next of result.slice(i+1)){
   if(next.offset>=end)break;
   if(next.offset+next.length>end||!canNest(result[i].type,next.type))formatError();
  }
 }
 return result;
}
function format(text,mode,entities){
 if(typeof text!=='string'||mode!==undefined&&entities!==undefined)formatError();
 if(entities!==undefined)return {text,entities:explicit(text,entities)};
 if(mode===undefined)return {text};
 if(typeof mode!=='string')formatError();
 switch(mode.toLowerCase()){
  case 'html':{const result=html(text);result.entities=explicit(result.text,result.entities);return result}
  case 'markdownv2':{const result=markdown(text);result.entities=explicit(result.text,result.entities);return result}
  case 'markdown':{const result=markdown(text,true);result.entities=explicit(result.text,result.entities);return result}
  default:formatError();
 }
}
module.exports={format};
