'use strict';
const {TextDecoder}=require('node:util');
const utf8=new TextDecoder('utf-8',{fatal:true});
function invalid(){throw Error('Invalid multipart body')}
function parameters(value){
 const first=value.indexOf(';'),type=(first<0?value:value.slice(0,first)).trim().toLowerCase(),params=new Map();
 let i=first<0?value.length:first;
 while(i<value.length){
  if(value[i++]!==';')invalid();
  while(value[i]===' '||value[i]==='\t')i++;
  const start=i;while(i<value.length&&/[A-Za-z0-9_*-]/.test(value[i]))i++;
  const name=value.slice(start,i).toLowerCase();
  while(value[i]===' '||value[i]==='\t')i++;
  if(!name||params.has(name)||value[i++]!=='=')invalid();
  while(value[i]===' '||value[i]==='\t')i++;
  let result='';
  if(value[i]==='"'){
   i++;let closed=false;
   while(i<value.length){const c=value[i++];if(c==='"'){closed=true;break}if(c==='\\'){if(i>=value.length)invalid();result+=value[i++]}else result+=c}
   if(!closed)invalid();
  }else{
   const start=i;while(i<value.length&&value[i]!==';'&&value[i]!==' '&&value[i]!=='\t')i++;
   result=value.slice(start,i);if(!result)invalid();
  }
  while(value[i]===' '||value[i]==='\t')i++;
  if(i<value.length&&value[i]!==';')invalid();
  params.set(name,result);
 }
 return {type,params};
}
function parseMultipart(data,contentType){
 const {type,params}=parameters(contentType),boundary=params.get('boundary');
 if(type!=='multipart/form-data'||!boundary||boundary.length>70||!/^[A-Za-z0-9'()+_,.\/:=? -]+$/.test(boundary)||boundary.endsWith(' '))invalid();
 const delimiter=Buffer.from('--'+boundary),next=Buffer.from('\r\n--'+boundary),fields={},files={};
 if(!data.subarray(0,delimiter.length).equals(delimiter))invalid();
 let pos=delimiter.length,count=0,fileCount=0;
 while(pos<data.length){
  if(data.subarray(pos,pos+2).toString('ascii')==='--'){
   pos+=2;if(pos===data.length||pos+2===data.length&&data.subarray(pos).toString('ascii')==='\r\n')return {...fields,_files:files};
   invalid();
  }
  if(data.subarray(pos,pos+2).toString('ascii')!=='\r\n'||++count>16)invalid();
  pos+=2;const headerEnd=data.indexOf('\r\n\r\n',pos);
  if(headerEnd<0||headerEnd-pos>8192)invalid();
  const headers=new Map();
  for(const line of utf8.decode(data.subarray(pos,headerEnd)).split('\r\n')){
   const colon=line.indexOf(':');if(colon<1)invalid();
   const name=line.slice(0,colon).toLowerCase();
   if(!/^[a-z0-9-]+$/.test(name)||headers.has(name))invalid();
   headers.set(name,line.slice(colon+1).trim());
  }
  const disposition=headers.get('content-disposition');if(!disposition)invalid();
  const d=parameters(disposition),name=d.params.get('name');
  if(d.type!=='form-data'||!name||!/^[A-Za-z0-9_-]{1,128}$/.test(name)||['_files','__proto__','constructor','prototype'].includes(name)||Object.hasOwn(fields,name)||Object.hasOwn(files,name))invalid();
  pos=headerEnd+4;let end=data.indexOf(next,pos);
  while(end>=0){
   const suffix=data.subarray(end+next.length,end+next.length+2).toString('ascii');
   if(suffix==='--'||suffix==='\r\n')break;
   end=data.indexOf(next,end+1);
  }
  if(end<0)invalid();
  const body=data.subarray(pos,end);
  let filename=d.params.get('filename');
  if(d.params.has('filename*')){
   const encoded=d.params.get('filename*');if(!/^utf-8''/i.test(encoded))invalid();
   filename=decodeURIComponent(encoded.slice(7));
  }
  if(filename!==undefined){
   if(body.length>1048576)throw Object.assign(Error('Media exceeds size limit'),{code:'MEDIA_TOO_LARGE'});
   if(!filename||!body.length||++fileCount>10)invalid();
   files[name]={name:filename,data:body.toString('base64')};
  }else{
   if(body.length>65536)invalid();fields[name]=utf8.decode(body);
  }
  pos=end+next.length;
 }
 invalid();
}
module.exports={parseMultipart};
