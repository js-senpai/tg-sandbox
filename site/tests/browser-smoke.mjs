import {spawn} from 'node:child_process';
import {createServer} from 'node:http';
import {mkdtemp,readFile,writeFile,mkdir,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join,resolve,extname,sep} from 'node:path';
import assert from 'node:assert/strict';

const delay=ms=>new Promise(r=>setTimeout(r,ms));
const root=resolve('site/dist'),profile=await mkdtemp(join(tmpdir(),'tg-chrome-'));
const mime={'.html':'text/html','.css':'text/css','.mjs':'text/javascript','.svg':'image/svg+xml','.txt':'text/plain'};
const server=createServer(async(req,res)=>{
 try{
  const path=decodeURIComponent(new URL(req.url,'http://127.0.0.1').pathname);
  const file=resolve(root,'.'+(path.endsWith('/')?path+'index.html':path));
  if(!file.startsWith(root+sep))throw Error('Outside root');
  const data=await readFile(file);
  res.writeHead(200,{'Content-Type':mime[extname(file)]||'application/octet-stream'});res.end(data);
 }catch{res.writeHead(404);res.end('Not found');}
});
let chrome,ws;
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));
 const origin='http://127.0.0.1:'+server.address().port;
 chrome=spawn(process.env.CHROME_BIN||'google-chrome',['--headless=new','--no-sandbox','--disable-dev-shm-usage','--use-angle=swiftshader','--enable-unsafe-swiftshader','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{stdio:'ignore'});
 let error;chrome.on('error',e=>error=e);
 let port;for(let i=0;i<250&&!port;i++){if(error)throw error;try{port=Number((await readFile(join(profile,'DevToolsActivePort'),'utf8')).split('\n')[0]);}catch{await delay(100);}}
 assert.ok(port,'Chrome DevTools port');
 const targets=await(await fetch('http://127.0.0.1:'+port+'/json/list')).json();
 ws=new WebSocket(targets.find(t=>t.type==='page').webSocketDebuggerUrl);
 await new Promise((r,j)=>{ws.addEventListener('open',r,{once:true});ws.addEventListener('error',j,{once:true});});
 let seq=0;const pending=new Map();const errors=[];
 ws.addEventListener('message',e=>{const m=JSON.parse(e.data);if(m.id&&pending.has(m.id)){const {r,j}=pending.get(m.id);pending.delete(m.id);m.error?j(Error(m.error.message)):r(m.result);}if(m.method==='Runtime.exceptionThrown')errors.push(m.params.exceptionDetails.text);});
 const send=(method,params={})=>new Promise((r,j)=>{const id=++seq;pending.set(id,{r,j});ws.send(JSON.stringify({id,method,params}));setTimeout(()=>{if(pending.delete(id))j(Error('CDP timeout: '+method));},8000).unref();});
 const evaluate=async expression=>{const r=await send('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});if(r.exceptionDetails)throw Error(r.exceptionDetails.text);return r.result.value;};
 await send('Page.enable');await send('Runtime.enable');
 const open=async path=>{await send('Page.navigate',{url:origin+path});for(let i=0;i<80;i++){await delay(100);if(await evaluate('document.readyState==="complete" && location.pathname==='+JSON.stringify(path)))return;}throw Error('Navigation timeout '+path);};
 await mkdir('site/browser-artifacts',{recursive:true});
 const screenshot=async name=>{const r=await send('Page.captureScreenshot',{format:'png',captureBeyondViewport:false});await writeFile('site/browser-artifacts/'+name+'.png',Buffer.from(r.data,'base64'));};
 const size=async(width,height,mobile=false)=>send('Emulation.setDeviceMetricsOverride',{width,height,deviceScaleFactor:1,mobile});
 const noOverflow=async()=>assert.equal(await evaluate('document.documentElement.scrollWidth<=innerWidth'),true,'Horizontal overflow');
 await size(1440,900);await open('/');await delay(1200);await noOverflow();assert.ok(['webgl','canvas2d'].includes(await evaluate('document.querySelector("[data-particle-stage]").dataset.particleRenderer')),'Particle renderer initialized');assert.equal(await evaluate('getComputedStyle(document.querySelector("[data-particle-fallback]")).display'), 'none', 'SVG fallback must be hidden when particles render');console.log('Particle renderer: '+await evaluate('document.querySelector("[data-particle-stage]").dataset.particleRenderer'));await screenshot('01-desktop-hero');
 const chapters=['arrange','act','assert'];
 for(let i=0;i<chapters.length;i++){
   const state=await evaluate('(()=>{const el=document.querySelector("[data-story]");const r=el.getBoundingClientRect();const p='+[.12,.5,.9][i]+';scrollTo(0,scrollY+r.top-innerHeight*.42+p*(r.height-innerHeight*.4));return true})()');
   assert.equal(state,true);await delay(760);
   assert.equal(await evaluate('document.querySelector(".story-instrument").dataset.storyStage'),chapters[i]);assert.ok(Math.abs(Number(await evaluate('document.querySelector("[data-particle-stage]").dataset.morph'))-[.12,.5,.9][i])<.035,'continuous morph position');await screenshot('02-story-'+chapters[i]);
 }
 const tourStates=['connect','event','reply','verify','event'];
 for(const state of tourStates){
  await evaluate('(()=>{const el=[...document.querySelectorAll("[data-tour-step]")].find(x=>x.dataset.tourStep==='+JSON.stringify(state)+');scrollTo(0,scrollY+el.getBoundingClientRect().top-innerHeight*.46+40);return true})()');
  await delay(400);
  assert.equal(await evaluate('document.querySelector("[data-tour-scene]").dataset.tourState'),state);
  if(state==='verify')assert.equal(await evaluate('document.querySelector(".tour-assertion").hasAttribute("data-tour-visible")'),true);
  if(state==='connect')assert.equal(await evaluate('document.querySelector(".tour-reply").hasAttribute("data-tour-visible")'),false);
  await screenshot('07-tour-'+state);
 }
 assert.equal(await evaluate('document.querySelector("#exp-lab")===null'),true);
 await evaluate('document.querySelector("#sdk-node").click()');assert.equal(await evaluate('getComputedStyle(document.querySelector("#sdk-js-panel")).display'),'grid');
 await evaluate('document.querySelectorAll(".bench-index a")[2].click()');
 assert.equal(await evaluate('document.querySelector("#studio-business").open'),true);
 await evaluate('document.querySelector("#studio-tour").scrollIntoView()');await delay(250);await screenshot('05-studio');await evaluate('document.querySelector("#architecture").scrollIntoView()');await delay(250);await screenshot('06-architecture');await size(390,844,true);await open('/');await delay(1100);await noOverflow();await screenshot('04-mobile-hero');
 await evaluate('document.querySelector("#product-walkthrough").scrollIntoView()');await delay(400);await screenshot('08-tour-mobile');await size(320,720,true);await delay(150);await noOverflow();
 await send('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'reduce'}]});await open('/');
 assert.equal(await evaluate('getComputedStyle(document.querySelector(".story-instrument")).position'),'relative');assert.equal(await evaluate('document.querySelector("[data-particle-stage]").dataset.particleRenderer'),'static');assert.equal(await evaluate('document.querySelector("[data-tour-scene]").dataset.tourState'),'verify');
 assert.equal(await evaluate('document.querySelector(".tour-assertion").hasAttribute("data-tour-visible")'),true);
 for(const route of ['/docs/','/docs/installation/node/','/docs/installation/python/','/docs/integration/node/','/docs/integration/python/','/docs/first-test/','/docs/features/','/docs/studio/','/docs/business/','/docs/automation/','/docs/api/','/docs/security/','/docs/troubleshooting/','/compatibility/','/roadmap/']){await open(route);await noOverflow();}
 await size(1440,900);await open('/docs/');await noOverflow();assert.equal(await evaluate('getComputedStyle(document.querySelector(".docs-desktop-nav")).display'),'block');assert.equal(await evaluate('getComputedStyle(document.querySelector(".docs-right")).display')==='none',false);await screenshot('09-docs-overview');
 await open('/docs/integration/node/');await evaluate('document.querySelectorAll(".docs-language a")[1].click()');for(let i=0;i<40;i++){await delay(100);if(await evaluate('location.pathname==="/docs/integration/python/" && document.readyState==="complete"'))break;}
 assert.equal(await evaluate('location.pathname'),'/docs/integration/python/');await noOverflow();await screenshot('10-docs-python');
 await size(390,844,true);await open('/docs/');await noOverflow();await evaluate('document.querySelector(".docs-mobile-nav summary").click()');assert.equal(await evaluate('document.querySelector(".docs-mobile-nav").open'),true);await screenshot('11-docs-mobile');
 assert.deepEqual(errors,[],'Uncaught browser exceptions');
 console.log('Browser QA passed: desktop, mobile 390/320, three particle stages, four reversible product stages, no duplicate lab, SDK/Studio controls, reduced motion and docs.');
}finally{
 ws?.close();chrome?.kill();await delay(250);server.close();await rm(profile,{recursive:true,force:true}).catch(()=>{});
}
