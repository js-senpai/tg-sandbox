import assert from 'node:assert/strict';
import http from 'node:http';
import {once} from 'node:events';
import {chromium} from 'playwright';
import sdk from '../../sdk/node/index.cjs';
import {launchMiniAppBrowser} from '../../sdk/node/browser.mjs';

const {Sandbox}=sdk;
let deniedHits=0;
const denied=http.createServer((req,res)=>{deniedHits++;res.end('unexpected')});
const local=http.createServer((req,res)=>{
 if(req.url==='/redirect'){res.writeHead(302,{location:'http://127.0.0.1:'+denied.address().port+'/'});res.end();return}
 if(req.url==='/asset'){res.end('local asset');return}
 if(req.url!=='/app'){res.writeHead(404);res.end();return}
 res.setHeader('content-type','text/html; charset=utf-8');
 res.end(`<!doctype html><html><body><div id="result"></div><script>
 const app=window.Telegram.WebApp;
 app.ready();
 app.MainButton.setText('Send').show().onClick(()=>app.sendData('from browser'));
 app.CloudStorage.setItem('answer','42',(err)=>{if(err){document.body.dataset.error=err;return}app.CloudStorage.getItem('answer',(error,value)=>{document.querySelector('#result').textContent=error||value})});
 app.onEvent('themeChanged',()=>document.body.dataset.scheme=app.colorScheme);
 </script></body></html>`);
});
for(const server of [denied,local]){server.listen(0,'127.0.0.1');await once(server,'listening')}
let runtime,browser,session;
try{
 runtime=await Sandbox.start({binary:process.env.TG_SANDBOX_BINARY});
 browser=await chromium.launch({headless:true});
 const url='http://127.0.0.1:'+local.address().port+'/app';
 await assert.rejects(launchMiniAppBrowser(runtime,browser,{userId:100001,url,buttonText:'Open'}),/403/);
 await runtime.allowMiniApp(url);
 session=await launchMiniAppBrowser(runtime,browser,{userId:100001,url,buttonText:'Open',launchOptions:{platform:'ios',viewportHeight:640,viewportWidth:390}});
 const page=session.page;
 await page.waitForFunction(()=>document.querySelector('#result')?.textContent==='42');
 assert.equal((await session.state()).ready,true);
 assert.equal(await page.evaluate(()=>getComputedStyle(document.documentElement).getPropertyValue('--tg-viewport-height').trim()),'640px');
 assert.equal(await page.evaluate(()=>fetch('/asset').then(r=>r.text())),'local asset');
 assert.equal(await page.evaluate(url=>fetch(url).then(()=>false,()=>true),'http://127.0.0.1:'+denied.address().port+'/'),true);
 assert.equal(await page.evaluate(()=>fetch('/redirect').then(()=>false,()=>true)),true);
 assert.equal(deniedHits,0);
 assert.equal(await page.evaluate(()=>Object.values(window.Telegram.WebApp).some(v=>typeof v==='string'&&v.includes('control_key'))),false);
 const dark=(await runtime.miniAppLaunch(100001,url,{colorScheme:'dark'})).theme_params;
 await session.setTheme('dark',dark);
 assert.equal(await page.locator('body').getAttribute('data-scheme'),'dark');
 await session.clickMainButton();
 assert.equal((await session.state()).closed,true);
 assert.equal((await session.flushData()).web_app_data.data,'from browser');
 const updates=await runtime.botApi('getUpdates');
 assert.equal(updates.length,1);
 assert.equal(updates[0].message.web_app_data.button_text,'Open');
 assert.deepEqual(await runtime.miniAppStorage(100001,url,{operation:'get',keys:['answer']}),{answer:'42'});
 await session.close();session=null;
 console.log('Chromium Mini App bridge, local network policy, storage and data delivery passed');
}finally{
 await session?.close();await browser?.close();await runtime?.stop();
 for(const server of [local,denied]){server.closeAllConnections();await new Promise(resolve=>server.close(resolve))}
}
