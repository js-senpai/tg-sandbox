import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {mkdtemp, readFile, rm, mkdir} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {chromium} from 'playwright';
import {build,publicAssets} from '../../site/build.mjs';
import {pages} from '../../site/content.mjs';

const root=await mkdtemp(join(tmpdir(),'tg-public-site-'));
let browser,server;
try{
 await build(root,{});
 const files=new Map();
 for(const p of pages)files.set(p.path,[join(root,p.path,'index.html'),'text/html; charset=utf-8']);
 for(const asset of publicAssets)files.set('/assets/'+asset,[join(root,'assets',asset),asset.endsWith('.svg')?'image/svg+xml':asset.endsWith('.mjs')?'text/javascript; charset=utf-8':'text/css; charset=utf-8']);
 const csp=(await readFile(join(root,'_headers'),'utf8')).match(/Content-Security-Policy: (.*)/)[1];
 server=createServer(async(req,res)=>{
  const file=files.get(req.url);
  if(!file){res.writeHead(404);res.end();return}
  try{res.writeHead(200,{'Content-Type':file[1],'Content-Security-Policy':csp,'X-Content-Type-Options':'nosniff'});res.end(await readFile(file[0]))}
  catch{res.end()}
 });
 await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
 const origin='http://127.0.0.1:'+server.address().port;
 browser=await chromium.launch({headless:true});
 const page=await browser.newPage({javaScriptEnabled:false});
 const external=[],failures=[];
 await page.route('**/*',route=>{
  if(new URL(route.request().url()).origin!==origin){external.push(route.request().url());return route.abort()}
  return route.continue();
 });
 page.on('response',res=>{if(res.status()>=400)failures.push(res.url())});
 const dir=process.env.TG_SANDBOX_SCREENSHOT_DIR;
 if(dir)await mkdir(dir,{recursive:true});
 for(const width of [1440,768,390,320]){
  await page.setViewportSize({width,height:900});
  for(const p of pages){
   const response=await page.goto(origin+p.path);
   assert.equal(response.status(),200);
   assert.equal(await page.locator('h1').count(),1);
   assert.equal(await page.locator('main').isVisible(),true);
   const layout=await page.evaluate(()=>({
    width:document.documentElement.scrollWidth,viewport:innerWidth,
    offenders:[...document.querySelectorAll('main *,.mast *,.foot *')].filter(el=>{
     const box=el.getBoundingClientRect();return box.right>innerWidth+1&&!el.closest('.table-wrap');
    }).slice(0,10).map(el=>({tag:el.tagName,className:typeof el.className==='string'?el.className:'svg',right:Math.round(el.getBoundingClientRect().right)}))
   }));
   assert.ok(layout.width<=layout.viewport+1,p.path+' overflow at '+width+': '+JSON.stringify(layout));
   assert.equal(await page.locator('meta[name="robots"]').getAttribute('content'),'noindex, follow');
   if(dir&&(width===1440||width===390)&&['/','/docs/','/compatibility/','/roadmap/'].includes(p.path))await page.screenshot({path:join(dir,'public-'+(p.path.replaceAll('/','')||'home')+'-'+width+'.png'),fullPage:true,animations:'disabled'});
  }
 }
 assert.deepEqual(external,[]);
 assert.deepEqual(failures,[]);
 console.log('Static public pages: '+pages.length+' routes × 4 viewport sizes, JavaScript disabled, no external requests');
 await page.close();
 const motion=await browser.newPage({viewport:{width:1440,height:900},reducedMotion:'no-preference'});
 const errors=[];
 await motion.route('**/*',route=>{
  if(new URL(route.request().url()).origin!==origin){external.push(route.request().url());return route.abort()}
  return route.continue();
 });
 motion.on('pageerror',error=>errors.push(error.message));
 motion.on('response',res=>{if(res.status()>=400)failures.push(res.url())});
 motion.on('console',msg=>{if(/Content Security Policy|violat.*directive/i.test(msg.text()))errors.push(msg.text())});
 await motion.goto(origin+'/');
 await motion.waitForFunction(()=>['webgl','canvas2d'].includes(document.querySelector('[data-particle-stage]').dataset.particleRenderer));
 for(const [progress,stage] of [[.12,'arrange'],[.5,'act'],[.9,'assert']]){
  await motion.evaluate(p=>{const r=document.querySelector('[data-story]').getBoundingClientRect();scrollTo(0,scrollY+r.top-innerHeight*.42+p*(r.height-innerHeight*.4))},progress);
  await motion.waitForFunction(([p,s])=>{const el=document.querySelector('[data-particle-stage]');return el.dataset.storyStage===s&&Math.abs(Number(el.dataset.morph)-p)<.035},[progress,stage]);
  if(dir)await motion.screenshot({path:join(dir,'relay-story-'+stage+'.png')});
 }
 for(const stage of ['connect','event','reply','verify','event']){
  await motion.evaluate(s=>{const el=[...document.querySelectorAll('[data-tour-step]')].find(x=>x.dataset.tourStep===s);scrollTo(0,scrollY+el.getBoundingClientRect().top-innerHeight*.46+40)},stage);
  await motion.waitForFunction(s=>document.querySelector('[data-tour-scene]').dataset.tourState===s,stage);
 }
 await motion.setViewportSize({width:390,height:844});
 await motion.goto(origin+'/');
 await motion.waitForFunction(()=>['webgl','canvas2d'].includes(document.querySelector('[data-particle-stage]').dataset.particleRenderer));
 assert.ok(await motion.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
 if(dir)await motion.screenshot({path:join(dir,'relay-mobile.png')});
 await motion.emulateMedia({reducedMotion:'reduce'});
 await motion.goto(origin+'/');
 await motion.waitForFunction(()=>document.querySelector('[data-particle-stage]').dataset.particleRenderer==='static');
 assert.equal(await motion.locator('[data-tour-scene]').getAttribute('data-tour-state'),'verify');
 assert.deepEqual(errors,[]);
 assert.deepEqual(external,[]);
 assert.deepEqual(failures,[]);
 console.log('Relay motion: three continuous particle stages, reversible four-step tour, mobile and reduced-motion under generated CSP');
}finally{
 if(browser)await browser.close();
 if(server)await new Promise(resolve=>server.close(resolve));
 await rm(root,{recursive:true,force:true});
}
