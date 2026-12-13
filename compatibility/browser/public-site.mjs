import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {mkdtemp, readFile, rm, mkdir} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {chromium} from 'playwright';
import {build} from '../../site/build.mjs';
import {pages} from '../../site/content.mjs';

const root=await mkdtemp(join(tmpdir(),'tg-public-site-'));
let browser,server;
try{
 await build(root,{});
 const files=new Map();
 for(const p of pages)files.set(p.path,[join(root,p.path,'index.html'),'text/html; charset=utf-8']);
 for(const asset of ['logo.svg','brand.css','style.css'])files.set('/assets/'+asset,[join(root,'assets',asset),asset.endsWith('.svg')?'image/svg+xml':'text/css; charset=utf-8']);
 server=createServer(async(req,res)=>{
  const file=files.get(req.url);
  if(!file){res.writeHead(404);res.end();return}
  try{res.writeHead(200,{'Content-Type':file[1]});res.end(await readFile(file[0]))}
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
   if(dir&&(width===1440||width===390))await page.screenshot({path:join(dir,'public-'+(p.path.replaceAll('/','')||'home')+'-'+width+'.png'),fullPage:true,animations:'disabled'});
  }
 }
 assert.deepEqual(external,[]);
 assert.deepEqual(failures,[]);
 console.log('Static public pages: 4 routes × 4 viewport sizes, JavaScript disabled, no external requests');
}finally{
 if(browser)await browser.close();
 if(server)await new Promise(resolve=>server.close(resolve));
 await rm(root,{recursive:true,force:true});
}
