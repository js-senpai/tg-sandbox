import {createTargets,morphAt} from './particle-model.mjs';
const vertex=`attribute vec3 a_from;
attribute vec3 a_to;
uniform float u_mix;
uniform float u_aspect;
uniform float u_yaw;
uniform float u_pitch;
uniform float u_size;
varying float v_depth;
varying float v_light;
void main(){
 vec3 p=mix(a_from,a_to,u_mix);
 float c=cos(u_yaw),s=sin(u_yaw);
 p=vec3(c*p.x+s*p.z,p.y,-s*p.x+c*p.z);
 c=cos(u_pitch);s=sin(u_pitch);p=vec3(p.x,c*p.y-s*p.z,s*p.y+c*p.z);
 float perspective=2.15/(4.5-p.z);
 vec2 fit=vec2(min(1.0,1.0/u_aspect),min(1.0,u_aspect));
 gl_Position=vec4(p.xy*perspective*fit,0.0,1.0);
 v_depth=clamp((p.z+1.7)/3.4,0.0,1.0);
 v_light=fract(sin(dot(a_from,vec3(13.7,67.4,39.3)))*43758.5453);
 gl_PointSize=u_size*(.65+v_depth*.75+v_light*.4);
}`;
const fragment=`precision mediump float;
varying float v_depth;
varying float v_light;
void main(){
 float d=length(gl_PointCoord-vec2(.5));
 float alpha=(1.0-smoothstep(.18,.5,d))*(.42+.55*v_depth);
 vec3 color=mix(vec3(.14,.32,.72),vec3(.78,.91,1.0),pow(v_depth,.8));
 color=mix(color,vec3(.42,.86,1.0),step(.94,v_light)*.8);
 gl_FragColor=vec4(color*alpha,alpha);
}`;
function shader(gl,type,source){const s=gl.createShader(type);gl.shaderSource(s,source);gl.compileShader(s);if(!gl.getShaderParameter(s,gl.COMPILE_STATUS))throw Error(gl.getShaderInfoLog(s));return s;}
function gpu(canvas,targets){
 const gl=canvas.getContext('webgl',{alpha:true,antialias:false,premultipliedAlpha:true,preserveDrawingBuffer:false});
 if(!gl)return null;
 const program=gl.createProgram();gl.attachShader(program,shader(gl,gl.VERTEX_SHADER,vertex));gl.attachShader(program,shader(gl,gl.FRAGMENT_SHADER,fragment));gl.linkProgram(program);if(!gl.getProgramParameter(program,gl.LINK_STATUS))throw Error(gl.getProgramInfoLog(program));gl.useProgram(program);
 const buffers=targets.map(data=>{const b=gl.createBuffer();gl.bindBuffer(gl.ARRAY_BUFFER,b);gl.bufferData(gl.ARRAY_BUFFER,data,gl.STATIC_DRAW);return b;});
 const loc=n=>gl.getUniformLocation(program,n);const attr=['a_from','a_to'].map(n=>gl.getAttribLocation(program,n));
 const uniforms=['u_mix','u_aspect','u_yaw','u_pitch','u_size'].map(loc);
 gl.enable(gl.BLEND);gl.blendFunc(gl.ONE,gl.ONE);gl.clearColor(0,0,0,0);
 let oldFrom=-1,oldTo=-1;
 return (m,yaw,pitch,dpr)=>{if(gl.isContextLost())return;gl.viewport(0,0,canvas.width,canvas.height);gl.clear(gl.COLOR_BUFFER_BIT);
 if(oldFrom!==m.from||oldTo!==m.to){[m.from,m.to].forEach((k,i)=>{gl.bindBuffer(gl.ARRAY_BUFFER,buffers[k]);gl.enableVertexAttribArray(attr[i]);gl.vertexAttribPointer(attr[i],3,gl.FLOAT,false,0,0);});oldFrom=m.from;oldTo=m.to;}
 [m.mix,canvas.width/canvas.height,yaw,pitch,2.55*dpr].forEach((v,i)=>gl.uniform1f(uniforms[i],v));gl.drawArrays(gl.POINTS,0,targets[0].length/3);
 };
}
function software(canvas,targets){
 const ctx=canvas.getContext('2d');if(!ctx)return null;
 return (m,yaw,pitch,dpr)=>{const a=targets[m.from],b=targets[m.to],w=canvas.width,h=canvas.height,fit=Math.min(w,h)*.5;ctx.clearRect(0,0,w,h);ctx.globalCompositeOperation='lighter';const cy=Math.cos(yaw),sy=Math.sin(yaw),cx=Math.cos(pitch),sx=Math.sin(pitch);
 for(let i=0;i<a.length;i+=6){let x=a[i]+(b[i]-a[i])*m.mix,y=a[i+1]+(b[i+1]-a[i+1])*m.mix,z=a[i+2]+(b[i+2]-a[i+2])*m.mix;
 const xx=x*cy+z*sy;z=-x*sy+z*cy;const yy=y*cx-z*sx;z=y*sx+z*cx;const perspective=2.15/(4.5-z),depth=Math.max(0,Math.min(1,(z+1.7)/3.4));ctx.fillStyle=depth>.6?'rgba(167,210,255,.65)':'rgba(57,110,218,.40)';const size=(.85+depth)*dpr;ctx.fillRect(w*.5+xx*perspective*fit,h*.5-yy*perspective*fit,size,size);}
 };
}
export function createParticleScene(stage,{reduced=matchMedia('(prefers-reduced-motion: reduce)')}={}){
 let canvas=stage.querySelector('[data-particle-canvas]');const fallback=stage.querySelector('[data-particle-fallback]');
 if(!canvas||!fallback)return null;
 let draw=null,targets=null,progress=0,x=0,y=0,frame=0,visible=true,mode='static';
 const showStatic=()=>{stage.dataset.particleRenderer='static';canvas.hidden=true;fallback.removeAttribute('hidden');};
 function init(){if(reduced.matches){showStatic();return;}if(draw){canvas.hidden=false;fallback.setAttribute('hidden','');stage.dataset.particleRenderer=mode;return;}targets=createTargets(matchMedia('(max-width:660px)').matches?4800:11000);
 try{draw=gpu(canvas,targets);if(draw)mode='webgl';}catch{const next=canvas.cloneNode();canvas.replaceWith(next);canvas=next;}
 if(!draw){try{draw=software(canvas,targets);if(draw)mode='canvas2d';}catch{}}
 if(draw){canvas.hidden=false;fallback.setAttribute('hidden','');stage.dataset.particleRenderer=mode;}else showStatic();
 }
 function paint(){frame=0;if(!draw||!visible||reduced.matches)return;const r=canvas.getBoundingClientRect(),dpr=Math.min(devicePixelRatio||1,1.6);const w=Math.max(1,Math.round(r.width*dpr)),h=Math.max(1,Math.round(r.height*dpr));if(canvas.width!==w||canvas.height!==h){canvas.width=w;canvas.height=h;}draw(morphAt(progress),.12+progress*.92+x*.18,-.10+progress*.16+y*.16,dpr);stage.dataset.morph=progress.toFixed(3);}
 function schedule(){if(!frame)frame=requestAnimationFrame(paint);}
 init();schedule();
 const resize=new ResizeObserver(schedule);resize.observe(stage);
 const io=new IntersectionObserver(([entry])=>{visible=entry.isIntersecting;if(visible)schedule();});io.observe(stage);
 stage.addEventListener('pointermove',event=>{if(reduced.matches||event.pointerType==='touch')return;const r=stage.getBoundingClientRect();x=(event.clientX-r.left)/r.width-.5;y=(event.clientY-r.top)/r.height-.5;schedule();},{passive:true});
 stage.addEventListener('pointerleave',()=>{x=0;y=0;schedule();});
 stage.addEventListener('webglcontextlost',event=>{event.preventDefault();draw=null;showStatic();},true);
 reduced.addEventListener('change',()=>{init();schedule();});
 return {setProgress(value){progress=Math.max(0,Math.min(1,value));schedule();}};
}
