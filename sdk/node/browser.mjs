// Optional trusted-fixture browser runner. The caller supplies a Playwright
// Browser; importing this module installs nothing and opens no network socket.
import {readFile} from 'node:fs/promises';

const key=k=>typeof k==='string'&&k.length>=1&&k.length<=128&&!/[^A-Za-z0-9_-]/.test(k);
function storageOperation(op){
 if(!op||typeof op!=='object'||Array.isArray(op))throw Error('Invalid storage operation');
 const names=Object.keys(op).sort().join(',');
 if(op.operation==='set'&&names==='key,operation,value'&&key(op.key)&&typeof op.value==='string'&&Array.from(op.value).length<=4096)return {operation:'set',key:op.key,value:op.value};
 if(['get','remove'].includes(op.operation)&&names==='keys,operation'&&Array.isArray(op.keys)&&op.keys.length>=1&&op.keys.length<=128&&op.keys.every(key)&&new Set(op.keys).size===op.keys.length)return {operation:op.operation,keys:[...op.keys]};
 if(op.operation==='get_keys'&&names==='operation')return {operation:'get_keys'};
 throw Error('Invalid storage operation');
}

export async function launchMiniAppBrowser(sandbox,browser,{userId,url,buttonText='Open app',launchOptions={},onInvoiceCheckout}={}){
 if(!Number.isSafeInteger(userId)||userId<1||typeof buttonText!=='string'||!buttonText.trim()||Array.from(buttonText).length>64)throw Error('Invalid Mini App browser options');
 if(onInvoiceCheckout!==undefined&&typeof onInvoiceCheckout!=='function')throw Error('Invalid invoice checkout handler');
 if(typeof url!=='string')throw Error('Invalid Mini App URL');
 const destination=new URL(url);
 if(destination.origin===new URL(sandbox.apiRoot).origin)throw Error('Mini App must use a separate local origin from the runtime');
 const manifest=await sandbox.miniAppLaunch(userId,url,launchOptions);
 if(manifest.url!==url)throw Error('Invalid launch manifest');
 const origin=destination.origin;
 const source=await readFile(new URL('./webapp.mjs',import.meta.url),'utf8');
 const bridge=source.replace('export function installWebApp(','function installWebApp(');
 if(bridge===source)throw Error('WebApp preload unavailable');
 const context=await browser.newContext({viewport:{width:manifest.viewport_width,height:manifest.viewport_height},serviceWorkers:'block',acceptDownloads:false});
 let page,closed=false,submitted=false,delivery=null,pending=0,calls=0,firstNavigation=true,invoicePending=false,invoiceCalls=0;
 const isSource=({page:p,frame})=>!closed&&p===page&&frame===page.mainFrame()&&frame.url()===url;
 try{
  page=await context.newPage();
  context.setDefaultTimeout(10000);
  context.setDefaultNavigationTimeout(10000);
  // Route every intercepted HTTP request, including assets, through a
  // no-redirect fetch. Never continue an unchecked redirect chain.
  await context.route('**/*',async route=>{
   const req=route.request();
   try{
    const dest=new URL(req.url());
    if(closed||dest.origin!==origin||dest.protocol!=='http:'||dest.username||dest.password){await route.abort('blockedbyclient');return}
    if(req.isNavigationRequest()){
     if(!firstNavigation||req.url()!==url||req.frame()!==page.mainFrame()){await route.abort('blockedbyclient');return}
     firstNavigation=false;
    }
    const response=await route.fetch({maxRedirects:0,maxRetries:0,timeout:10000});
    try{
     if(response.status()>=300&&response.status()<400){await route.abort('blockedbyclient');return}
     await route.fulfill({response});
    }finally{await response.dispose()}
   }catch{await route.abort('failed').catch(()=>{})}
  });
  await context.routeWebSocket('**/*',socket=>socket.close({code:1008,reason:'Local fixture WebSockets disabled'}));
  context.on('page',other=>{if(other!==page)void other.close().catch(()=>{})});
  await page.exposeBinding('__tgSandboxStorage',async (src,op)=>{
   if(!isSource(src)||pending>=8||calls>=4096)throw Error('Local storage unavailable');
   calls++;pending++;
   try{return await sandbox.miniAppStorage(userId,url,storageOperation(op))}
   catch{throw Error('Local storage operation failed')}
   finally{pending--}
  });
  await page.exposeBinding('__tgSandboxSend',async(src,data)=>{
   if(!isSource(src)||submitted||typeof data!=='string'||!data||Buffer.byteLength(data,'utf8')>4096)throw Error('Local data delivery unavailable');
   submitted=true;
   delivery=sandbox.submitMiniAppData(userId,url,data,buttonText);
   try{await delivery;return true}catch{throw Error('Local data delivery failed')}
  });
  // Payment is opt-in. The app supplies only a local link; the trusted
  // host owns the bot, user, URL and settlement decision.
  if(onInvoiceCheckout)await page.exposeBinding('__tgSandboxInvoice',async(src,link)=>{
   if(!isSource(src)||submitted||invoicePending||invoiceCalls>=128||typeof link!=='string'||link.trim()!==link||!/^https:\/\/tg-sandbox\.invalid\/invoice\/[1-9][0-9]{0,15}-[1-9][0-9]{0,15}$/.test(link))throw Error('Local invoice unavailable');
   invoicePending=true;invoiceCalls++;
   try{
    const {message_id,pre_checkout_query}=await sandbox.checkoutInvoiceLink(userId,link,url);
    if(closed)throw Error('Mini App browser is closed');
    // The handler can drive a real bot or an explicit fixture. It cannot
    // supply the final status: only persisted runtime state is authoritative.
    try{await onInvoiceCheckout(Object.freeze({link,messageId:message_id,preCheckoutQuery:pre_checkout_query}))}catch{ /* Query actual state even if the trusted handler failed. */ }
    if(closed)throw Error('Mini App browser is closed');
    const {status}=await sandbox.invoiceLinkStatus(userId,message_id,pre_checkout_query.id,url);
    if(!['paid','failed','pending'].includes(status))throw Error('Invalid local invoice status');
    return status;
   }catch{throw Error('Local invoice operation failed')}
   finally{invoicePending=false}
  });
  // Exact top-level app document only. The manifest contains no token or
  // control key; bindings close over the scope in this trusted Node process.
  const preload='(()=>{if(window.top!==window||location.href!=='+JSON.stringify(url)+')return;\n'+bridge+'\n'+
   'let handoff=null;const host=installWebApp('+JSON.stringify(manifest)+',{onStorage:op=>window.__tgSandboxStorage(op),onSendData:data=>{handoff=window.__tgSandboxSend(data);handoff.catch(()=>{});}'+(onInvoiceCheckout?',onInvoice:link=>window.__tgSandboxInvoice(link)':'')+'});'+
   'Object.defineProperty(window,"__tgSandboxHost",{value:host});Object.defineProperty(window,"__tgSandboxFlush",{value:()=>{if(!handoff)throw Error("No data submitted");return handoff;}});})();';
  await page.addInitScript({content:preload});
  const response=await page.goto(url,{waitUntil:'domcontentloaded'});
  if(!response?.ok()||page.url()!==url||!await page.evaluate(()=>Boolean(window.Telegram?.WebApp&&window.__tgSandboxHost)))throw Error('Mini App browser initialization failed');
  const invoke=(method,args=[])=>{if(closed)throw Error('Mini App browser is closed');return page.evaluate(({method,args})=>window.__tgSandboxHost[method](...args),{method,args})};
  return Object.freeze({
   page,
   state:()=>invoke('state'),
   setTheme:(scheme,params)=>invoke('setTheme',[scheme,params]),
   async setViewport(height,width,stable=true){await invoke('setViewport',[height,width,stable]);await page.setViewportSize({height,width})},
   clickMainButton:()=>invoke('clickMainButton'),
   clickBackButton:()=>invoke('clickBackButton'),
   async flushData(){if(closed)throw Error('Mini App browser is closed');await page.evaluate(()=>window.__tgSandboxFlush());if(!delivery)throw Error('No data submitted');return await delivery},
   async close(){if(closed)return;closed=true;await context.close()}
  });
 }catch(error){closed=true;await context.close().catch(()=>{});throw error}
}
