'use strict';
// Validate PNG framing and scanlines before accepting an image fixture.
const {inflateSync}=require('node:zlib');
const crcTable=Uint32Array.from({length:256},(_,n)=>{
 let c=n;for(let k=0;k<8;k++)c=(c>>>1)^((c&1)?0xedb88320:0);return c>>>0;
});
function crc32(data){let c=0xffffffff;for(const v of data)c=(c>>>8)^crcTable[(c^v)&255];return (c^0xffffffff)>>>0}
function paeth(a,b,c){const p=a+b-c,pa=Math.abs(p-a),pb=Math.abs(p-b),pc=Math.abs(p-c);return pa<=pb&&pa<=pc?a:pb<=pc?b:c}
function png(data){
 if(data.length<45||!data.subarray(0,8).equals(Buffer.from('89504e470d0a1a0a','hex')))throw Error();
 let pos=8,width,height,depth,color,interlace,palette=0,seenData=false,endedData=false,ended=false;
 const parts=[];
 while(pos+12<=data.length){
  const size=data.readUInt32BE(pos),type=data.toString('ascii',pos+4,pos+8);
  if(size>data.length-pos-12||!/^[A-Za-z]{4}$/.test(type))throw Error();
  const body=data.subarray(pos+8,pos+8+size);
  if(crc32(data.subarray(pos+4,pos+8+size))!==data.readUInt32BE(pos+8+size))throw Error();
  if(pos===8&&type!=='IHDR')throw Error();
  if(type==='IHDR'){
   if(pos!==8||size!==13)throw Error();
   width=body.readUInt32BE(0);height=body.readUInt32BE(4);depth=body[8];color=body[9];interlace=body[12];
   const depths={0:[1,2,4,8,16],2:[8,16],3:[1,2,4,8],4:[8,16],6:[8,16]};
   if(!depths[color]?.includes(depth)||body[10]||body[11]||interlace>1||!width||!height||width>4096||height>4096||width*height>4000000)throw Error();
  }else if(type==='PLTE'){
   if(seenData||palette||!size||size%3||size>768||color===0||color===4)throw Error();
   palette=size/3;if(color===3&&palette>2**depth)throw Error();
  }else if(type==='IDAT'){
   if(endedData||color===3&&!palette)throw Error();seenData=true;parts.push(body);
  }else if(type==='IEND'){
   if(size||!seenData||pos+12!==data.length)throw Error();ended=true;break;
  }else{
   if(seenData)endedData=true;
   if(type[0]===type[0].toUpperCase())throw Error();
  }
  pos+=size+12;
 }
 if(!ended)throw Error();
 const channels={0:1,2:3,3:1,4:2,6:4}[color],bits=channels*depth;
 const passes=interlace?[[0,0,8,8],[4,0,8,8],[0,4,4,8],[2,0,4,4],[0,2,2,4],[1,0,2,2],[0,1,1,2]]:[[0,0,1,1]];
 const dimensions=passes.map(([x,y,dx,dy])=>[Math.max(0,Math.ceil((width-x)/dx)),Math.max(0,Math.ceil((height-y)/dy))]).filter(([w,h])=>w&&h);
 const expected=dimensions.reduce((n,[w,h])=>n+h*(1+Math.ceil(w*bits/8)),0);
 const compressed=Buffer.concat(parts),result=inflateSync(compressed,{maxOutputLength:expected,info:true}),raw=result.buffer;
 if(raw.length!==expected||result.engine.bytesWritten!==compressed.length)throw Error();
 let offset=0;
 for(const [w,h] of dimensions){
  const rowBytes=Math.ceil(w*bits/8),bpp=Math.max(1,Math.ceil(bits/8));let prev=Buffer.alloc(rowBytes);
  for(let y=0;y<h;y++){
   const filter=raw[offset++];if(filter>4)throw Error();
   const row=raw.subarray(offset,offset+rowBytes);offset+=rowBytes;
   // Only indexed pixels need reconstruction to validate palette references.
   if(color===3){
    for(let i=0;i<rowBytes;i++){
     const a=i>=bpp?row[i-bpp]:0,b=prev[i],c=i>=bpp?prev[i-bpp]:0;
     const p=filter===1?a:filter===2?b:filter===3?Math.floor((a+b)/2):filter===4?paeth(a,b,c):0;
     row[i]=(row[i]+p)&255;
    }
    for(let x=0;x<w;x++)if(((row[Math.floor(x*depth/8)]>>(8-depth-(x*depth%8)))&((1<<depth)-1))>=palette)throw Error();
    prev=row;
   }
  }
 }
 return {width,height};
}
function jpeg(data){
 const invalid=()=>{throw Error()};
 if(data.length<4||data[0]!==255||data[1]!==216)invalid();
 let pos=2,frame=null,interval=0,scans=0,ended=false;
 const tables=[{},{}],quant=new Set();
 function huff(bytes){
  let i=0;
  while(i<bytes.length){
   if(i+17>bytes.length)invalid();
   const selector=bytes[i++],kind=selector>>4,id=selector&15;
   if(kind>1||id>3)invalid();
   const counts=bytes.subarray(i,i+16);i+=16;
   const table=Array.from({length:17},()=>new Map());let code=0;
   for(let len=1;len<=16;len++){
    if(code+counts[len-1]>(1<<len))invalid();
    for(let n=0;n<counts[len-1];n++){
     if(i>=bytes.length)invalid();table[len].set(code++,bytes[i++]);
    }
    code<<=1;
   }
   tables[kind][id]=table;
  }
 }
 function decodeScan(header,segments){
  if(!frame||header.length<6)invalid();
  const count=header[0];if(count<1||count>frame.components.size||header.length!==1+2*count+3)invalid();
  const selected=[],ids=new Set();
  for(let i=0;i<count;i++){
   const id=header[1+i*2],sel=header[2+i*2],c=frame.components.get(id);
   if(!c||ids.has(id)||sel>>4>3||(sel&15)>3||!quant.has(c.quant))invalid();
   ids.add(id);selected.push({c,dc:tables[0][sel>>4],ac:tables[1][sel&15]});
  }
  const ss=header.at(-3),se=header.at(-2),ah=header.at(-1)>>4,al=header.at(-1)&15;
  if(frame.progressive){
   if(ss>se||se>63||ss===0&&se!==0||ss>0&&count!==1||ah>13||al>13||ah&&ah!==al+1)invalid();
  }else if(ss!==0||se!==63||ah||al)invalid();
  for(const {c,dc,ac} of selected){
   if((ss===0&&!ah&&!dc)||(se>0&&!ac))invalid();
   for(let k=ss;k<=se;k++){
    if(ah?c.level[k]!==ah:c.level[k]!==-1)invalid();
    c.level[k]=al;
   }
  }
  const cols=count===1?Math.ceil(frame.width*selected[0].c.h/(8*frame.maxH)):Math.ceil(frame.width/(8*frame.maxH));
  const rows=count===1?Math.ceil(frame.height*selected[0].c.v/(8*frame.maxV)):Math.ceil(frame.height/(8*frame.maxV));
  const total=cols*rows,step=interval||total;
  if(segments.length!==Math.ceil(total/step))invalid();
  let mcu=0;
  for(let segment=0;segment<segments.length;segment++){
   const {bytes,restart}=segments[segment];
   if(segment<segments.length-1?restart!==segment%8:restart!==null)invalid();
   let bit=0,eob=0;
   function bits(n){if(n<0||n>16||bit+n>bytes.length*8)invalid();let v=0;while(n--){v=(v<<1)|((bytes[bit>>3]>>(7-(bit&7)))&1);bit++}return v}
   function symbol(table){
    if(!table)invalid();let code=0;
    for(let len=1;len<=16;len++){code=(code<<1)|bits(1);if(table[len].has(code))return table[len].get(code)}
    invalid();
   }
   const end=Math.min(total,mcu+step);
   for(;mcu<end;mcu++){
    const x=mcu%cols,y=Math.floor(mcu/cols);
    for(const {c,dc,ac} of selected){
     const nx=count===1?1:c.h,ny=count===1?1:c.v;
     for(let by=0;by<ny;by++)for(let bx=0;bx<nx;bx++){
      const block=count===1?y*c.stride+x:(y*c.v+by)*c.stride+x*c.h+bx;
      const base=block*64;
      if(ss===0){
       if(ah)bits(1);else{const n=symbol(dc);if(n>11)invalid();bits(n)}
       if(frame.progressive)continue;
      }
      let k=Math.max(1,ss);
      if(!ah){
       if(eob){eob--;continue}
       while(k<=se){
        const rs=symbol(ac),r=rs>>4,n=rs&15;
        if(!n){
         if(r===15){k+=16;if(k>se+1)invalid();continue}
         if(!frame.progressive&&r!==0)invalid();
         eob=(1<<r)+bits(r)-1;break;
        }
        if(n>10||k+r>se)invalid();k+=r;bits(n);
        if(frame.progressive)c.nonzero[base+k]=1;
        k++;
       }
      }else{
       if(!eob){
        while(k<=se){
         const rs=symbol(ac);let r=rs>>4,n=rs&15;
         if(n>1)invalid();
         if(!n&&r!==15){eob=(1<<r)+bits(r);break}
         if(n)bits(1);
         else r=16;
         for(;k<=se;k++){
          if(c.nonzero[base+k])bits(1);
          else if(r){r--;if(!n&&!r){k++;break}}
          else break;
         }
         if(n){if(k>se)invalid();c.nonzero[base+k++]=1}
         else if(r)invalid();
        }
       }
       if(eob){
        for(;k<=se;k++)if(c.nonzero[base+k])bits(1);
        eob--;
       }
      }
     }
    }
   }
   if(eob||bytes.length*8-bit>7)invalid();
  }
 }
 while(pos<data.length){
  if(data[pos++]!==255)invalid();
  while(pos<data.length&&data[pos]===255)pos++;
  if(pos>=data.length)invalid();const marker=data[pos++];
  if(marker===217){if(pos!==data.length||!frame||!scans)invalid();ended=true;break}
  if(marker===0||marker===216||marker>=208&&marker<=215||pos+2>data.length)invalid();
  const size=data.readUInt16BE(pos);if(size<2||pos+size>data.length)invalid();
  const body=data.subarray(pos+2,pos+size);pos+=size;
  if(marker===196){huff(body);continue}
  if(marker===219){
   let i=0;while(i<body.length){const v=body[i++],precision=v>>4,id=v&15;if(precision>1||id>3||i+64*(precision+1)>body.length)invalid();quant.add(id);i+=64*(precision+1)}continue;
  }
  if(marker===221){if(body.length!==2)invalid();interval=body.readUInt16BE(0);continue}
  if(marker===192||marker===193||marker===194){
   if(frame||body.length<9||body[0]!==8)invalid();
   const height=body.readUInt16BE(1),width=body.readUInt16BE(3),n=body[5];
   if(![1,3,4].includes(n)||body.length!==6+3*n||!width||!height||width>4096||height>4096||width*height>4000000)invalid();
   const components=new Map();let maxH=0,maxV=0;
   for(let i=0;i<n;i++){
    const id=body[6+i*3],h=body[7+i*3]>>4,v=body[7+i*3]&15,q=body[8+i*3];
    if(components.has(id)||h<1||h>4||v<1||v>4||q>3)invalid();
    components.set(id,{h,v,quant:q,level:new Int8Array(64).fill(-1)});maxH=Math.max(maxH,h);maxV=Math.max(maxV,v);
   }
   frame={width,height,maxH,maxV,components,progressive:marker===194};
   for(const c of components.values()){
    c.stride=Math.ceil(width/(8*maxH))*c.h;
    const blocks=c.stride*Math.ceil(height/(8*maxV))*c.v;
    if(frame.progressive)c.nonzero=new Uint8Array(blocks*64);
   }
   continue;
  }
  if(marker===218){
   const segments=[],bytes=Buffer.allocUnsafe(data.length);let length=0,startOffset=0,found=false;
   while(pos<data.length){
    const b=data[pos++];if(b!==255){bytes[length++]=b;continue}
    const start=pos-1;while(pos<data.length&&data[pos]===255)pos++;
    if(pos>=data.length)invalid();const next=data[pos++];
    if(next===0){bytes[length++]=255;continue}
    if(next>=208&&next<=215){segments.push({bytes:bytes.subarray(startOffset,length),restart:next-208});startOffset=length;continue}
    segments.push({bytes:bytes.subarray(startOffset,length),restart:null});pos=start;found=true;break;
   }
   if(!found)invalid();decodeScan(body,segments);scans++;continue;
  }
  if(marker>=224&&marker<=239||marker===254)continue;
  invalid();
 }
 if(!ended||!frame)invalid();
 for(const c of frame.components.values())if(c.level[0]===-1)invalid();
 return {width:frame.width,height:frame.height};
}
module.exports={png,jpeg};
