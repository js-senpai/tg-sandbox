// Dependency-free, explicitly installed local test bridge. No implicit fetch,
// automatic navigation, Telegram SDK import, or real platform signature check.
const events=new Set(['themeChanged','viewportChanged','mainButtonClicked','backButtonClicked','invoiceClosed']);
const platforms=new Set(['web','ios','android','tdesktop','macos']);
const color=/^#[0-9a-fA-F]{6}$/;
const dimension=n=>Number.isSafeInteger(n)&&n>=1&&n<=4096;
const themeKeys=new Set(['bg_color','text_color','hint_color','link_color','button_color','button_text_color','secondary_bg_color','header_bg_color','accent_text_color','section_bg_color','section_header_text_color','subtitle_text_color','destructive_text_color','section_separator_color','bottom_bar_bg_color']);
function localURL(raw){
 if(typeof raw!=='string'||raw.length>2048||!/^http:\/\/127\.0\.0\.1:[1-9][0-9]{0,4}\/[A-Za-z0-9._/-]*$/.test(raw))throw Error('Invalid local Mini App URL');
 const u=new URL(raw);
 if(Number(u.port||80)>65535||raw.split('/').some(p=>p==='.'||p==='..'))throw Error('Invalid local Mini App URL');
 return raw;
}
function themeParams(scheme,params){
 if(!['light','dark'].includes(scheme)||!params||typeof params!=='object'||Array.isArray(params))throw Error('Invalid Mini App theme');
 const out={};
 for(const [k,v] of Object.entries(params)){if(!themeKeys.has(k)||typeof v!=='string'||!color.test(v))throw Error('Invalid Mini App theme parameter');out[k]=v}
 if(!out.button_color||!out.button_text_color||!out.bg_color||!out.text_color)throw Error('Missing Mini App theme parameter');
 return Object.freeze(out);
}
function unsafeData(raw){
 if(typeof raw!=='string'||raw.length>16384)throw Error('Invalid init data');
 const p=new URLSearchParams(raw),out={};
 for(const [k,v] of p){
  if(!['user','auth_date','hash','start_param'].includes(k)||Object.hasOwn(out,k))throw Error('Invalid init data fields');
  out[k]=k==='user'?Object.freeze(JSON.parse(v)):k==='auth_date'?Number(v):v;
 }
 if(!out.user||!Number.isSafeInteger(out.user.id)||out.user.id<1||typeof out.user.first_name!=='string'||!Number.isSafeInteger(out.auth_date)||out.auth_date<1||!(/^[a-f0-9]{64}$/).test(out.hash||''))throw Error('Invalid init data');
 return Object.freeze(out);
}

export function installWebApp(manifest,{target=globalThis.window,onSendData,onStorage,onInvoice}={}){
 if(!target||!manifest||localURL(manifest.url)!==target.location?.href||'Telegram' in target)throw Error('Mini App target is not an authorized empty local context');
 if(!platforms.has(manifest.platform)||!dimension(manifest.viewport_height)||!dimension(manifest.viewport_width))throw Error('Invalid Mini App device');
 if(onSendData!==undefined&&typeof onSendData!=='function')throw Error('Invalid Mini App data handler');
 if(onStorage!==undefined&&typeof onStorage!=='function')throw Error('Invalid Mini App storage handler');
 if(onInvoice!==undefined&&typeof onInvoice!=='function')throw Error('Invalid invoice handler');
 let invoiceOpen=false;
 const initData=manifest.init_data,initDataUnsafe=unsafeData(initData),platform=manifest.platform;
 let scheme=manifest.color_scheme,theme=themeParams(scheme,manifest.theme_params);
 const maxHeight=manifest.viewport_height;
 let height=maxHeight,width=manifest.viewport_width,stableHeight=height,expanded=false,ready=false,closed=false,disposed=false,sending=false;
 const handlers=new Map();
 const style=()=>target.document?.documentElement?.style;
 const cssKeys=new Set();
 function css(key,value){style()?.setProperty(key,value);cssKeys.add(key)}
 function syncCSS(){
  for(const key of [...cssKeys])if(key.startsWith('--tg-theme-')&&!Object.keys(theme).some(k=>'--tg-theme-'+k.replaceAll('_','-')===key)){style()?.removeProperty(key);cssKeys.delete(key)}
  for(const [key,value] of Object.entries(theme))css('--tg-theme-'+key.replaceAll('_','-'),value);
  css('--tg-viewport-height',height+'px');css('--tg-viewport-stable-height',stableHeight+'px');
 }
 function active(){if(closed||disposed)throw Error('Mini App is closed')}
 function on(type,fn){
  active();if(!events.has(type)||typeof fn!=='function')throw Error('Unsupported Mini App event');
  if(!handlers.has(type))handlers.set(type,new Set());
  handlers.get(type).add(fn);
 }
 function off(type,fn){if(!events.has(type)||typeof fn!=='function')throw Error('Unsupported Mini App event');handlers.get(type)?.delete(fn)}
 function emit(type,...args){for(const fn of [...(handlers.get(type)||[])])fn.apply(app,args)}
 let text='Continue',visible=false,enabled=true,progress=false,buttonColor=null,textColor=null,backVisible=false;
 const main=Object.freeze({
  get text(){return text},get isVisible(){return visible},get isActive(){return enabled},get isProgressVisible(){return progress},
  get color(){return buttonColor||theme.button_color},get textColor(){return textColor||theme.button_text_color},
  setText(v){active();if(typeof v!=='string'||!v.trim()||Array.from(v).length>64)throw Error('Invalid MainButton text');text=v;return main},
  show(){active();visible=true;return main},hide(){active();visible=false;return main},
  enable(){active();enabled=true;return main},disable(){active();enabled=false;return main},
  showProgress(leaveActive=false){active();if(typeof leaveActive!=='boolean')throw Error('Invalid progress flag');progress=true;progressAllowsClick=leaveActive;return main},
  hideProgress(){active();progress=false;return main},
  setParams(p){
   active();if(!p||typeof p!=='object'||Array.isArray(p))throw Error('Invalid MainButton parameters');
   for(const [k,v] of Object.entries(p)){
    if(k==='text'){if(typeof v!=='string'||!v.trim()||Array.from(v).length>64)throw Error('Invalid MainButton text')}
    else if(k==='color'||k==='text_color'){if(typeof v!=='string'||!color.test(v))throw Error('Invalid button color')}
    else if(k==='is_active'||k==='is_visible'){if(typeof v!=='boolean')throw Error('Invalid button flag')}
    else throw Error('Unsupported button parameter');
   }
   if('text' in p)text=p.text;if('color' in p)buttonColor=p.color;if('text_color' in p)textColor=p.text_color;if('is_active' in p)enabled=p.is_active;if('is_visible' in p)visible=p.is_visible;return main;
  },
  onClick(fn){on('mainButtonClicked',fn);return main},offClick(fn){off('mainButtonClicked',fn);return main}
 });
 let progressAllowsClick=false;
 const back=Object.freeze({get isVisible(){return backVisible},show(){active();backVisible=true;return back},hide(){active();backVisible=false;return back},onClick(fn){on('backButtonClicked',fn);return back},offClick(fn){off('backButtonClicked',fn);return back}});
 function viewport(h,w,stable){
  active();if(!dimension(h)||!dimension(w)||typeof stable!=='boolean')throw Error('Invalid viewport');
  height=h;width=w;if(stable)stableHeight=h;syncCSS();emit('viewportChanged',{isStateStable:stable});
 }
 const storageKey=k=>typeof k==='string'&&k.length>=1&&k.length<=128&&!/[^A-Za-z0-9_-]/.test(k);
 function storageKeys(keys){
  if(!Array.isArray(keys)||keys.length<1||keys.length>128||!keys.every(storageKey)||new Set(keys).size!==keys.length)throw Error('Invalid CloudStorage keys');
  return [...keys];
 }
 function storageOperation(op,callback,required,project=x=>x){
  active();
  if((required||callback!==undefined)&&typeof callback!=='function')throw Error('Invalid CloudStorage callback');
  // No browser credentials or scope in the operation. The trusted host
  // binds user and URL. Suppress callbacks after simulated close/disposal.
  Promise.resolve().then(()=>{
   if(closed||disposed)throw Error('Mini App is closed');
   if(!onStorage)throw Error('No local CloudStorage handler');
   return onStorage(op);
  }).then(project).then(value=>{
   if(!closed&&!disposed)callback?.(null,value);
  },()=>{
   if(!closed&&!disposed)callback?.('CloudStorage operation failed');
  });
  return cloudStorage;
 }
 const booleanResult=v=>{if(typeof v!=='boolean')throw Error('Invalid storage result');return v};
 const mapResult=(v,keys)=>{
  if(!v||typeof v!=='object'||Array.isArray(v))throw Error('Invalid storage result');
  return Object.fromEntries(keys.map(k=>{if(Object.hasOwn(v,k)&&typeof v[k]!=='string')throw Error('Invalid storage result');return [k,Object.hasOwn(v,k)?v[k]:'']}));
 };
 const cloudStorage=Object.freeze({
  setItem(key,value,callback){if(!storageKey(key)||typeof value!=='string'||Array.from(value).length>4096)throw Error('Invalid CloudStorage item');return storageOperation({operation:'set',key,value},callback,false,booleanResult)},
  getItem(key,callback){const keys=storageKeys([key]);return storageOperation({operation:'get',keys},callback,true,v=>mapResult(v,keys)[key])},
  getItems(input,callback){const keys=storageKeys(input);return storageOperation({operation:'get',keys},callback,true,v=>mapResult(v,keys))},
  removeItem(key,callback){return storageOperation({operation:'remove',keys:storageKeys([key])},callback,false,booleanResult)},
  removeItems(keys,callback){return storageOperation({operation:'remove',keys:storageKeys(keys)},callback,false,booleanResult)},
  getKeys(callback){return storageOperation({operation:'get_keys'},callback,true,v=>{if(!Array.isArray(v)||v.length>1024||!v.every(storageKey)||new Set(v).size!==v.length)throw Error('Invalid storage result');return [...v]})}
 });
 const app=Object.freeze({
  initData,initDataUnsafe,platform,
  get colorScheme(){return scheme},get themeParams(){return theme},
  get viewportHeight(){return height},get viewportStableHeight(){return stableHeight},get isExpanded(){return expanded},
  MainButton:main,BackButton:back,CloudStorage:cloudStorage,
  onEvent:on,offEvent:off,
  ready(){active();ready=true},
  expand(){active();expanded=true;viewport(maxHeight,width,true)},
  close(){if(!disposed)closed=true},
  openInvoice(link,callback){
   active();
   if(typeof link!=='string'||!/^https:\/\/tg-sandbox\.invalid\/invoice\/[1-9][0-9]{0,15}-[1-9][0-9]{0,15}$/.test(link)||link.trim()!==link)throw Error('Invalid local invoice link');
   if(invoiceOpen||callback!==undefined&&typeof callback!=='function')throw Error('Invoice already open or invalid callback');
   if(!onInvoice)throw Error('No local invoice handler');
   invoiceOpen=true;
   Promise.resolve().then(()=>onInvoice(link)).then(status=>['paid','failed','cancelled','pending'].includes(status)?status:'failed',()=> 'failed').then(status=>{
    invoiceOpen=false;
    if(!closed&&!disposed){emit('invoiceClosed',{url:link,status});callback?.(status)}
   });
  },
  sendData(value){
   active();if(sending||typeof value!=='string'||!value||new TextEncoder().encode(value).length>4096)throw Error('Invalid Web App data');
   if(!onSendData)throw Error('No local Web App data handler');
   sending=true;
   try{onSendData(value);closed=true}finally{sending=false}
  }
 });
 const namespace=Object.freeze({WebApp:app});
 Object.defineProperty(target,'Telegram',{value:namespace,configurable:true});
 syncCSS();
 // Preload scripts can run before the document element exists.
 const syncAfterLoad=()=>{if(!disposed)syncCSS()};
 if(!style())target.document?.addEventListener?.('DOMContentLoaded',syncAfterLoad,{once:true});
 return Object.freeze({
  state:()=>({ready,closed,expanded,viewportHeight:height,viewportWidth:width,viewportStableHeight:stableHeight,mainButton:{text,isVisible:visible,isActive:enabled,isProgressVisible:progress},backButton:{isVisible:backVisible}}),
  setTheme(next,params){active();const checked=themeParams(next,params);scheme=next;theme=checked;syncCSS();emit('themeChanged')},
  setViewport:viewport,
  clickMainButton(){active();if(visible&&enabled&&(!progress||progressAllowsClick))emit('mainButtonClicked')},
  clickBackButton(){active();if(backVisible)emit('backButtonClicked')},
  dispose(){if(disposed)return;disposed=true;closed=true;target.document?.removeEventListener?.('DOMContentLoaded',syncAfterLoad);handlers.clear();for(const key of cssKeys)style()?.removeProperty(key);if(target.Telegram===namespace)delete target.Telegram}
 });
}
