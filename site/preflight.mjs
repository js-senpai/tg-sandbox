import {createHash} from 'node:crypto';
import {lstat,readdir,readFile,mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join,dirname} from 'node:path';
import {fileURLToPath} from 'node:url';
import {build,siteConfig,publicAssets,homeModule} from './build.mjs';
import {pages} from './content.mjs';

const here=dirname(fileURLToPath(import.meta.url));
const baseFiles=['404.html','robots.txt','llms.txt','llms-full.txt','_headers',...publicAssets.map(name=>'assets/'+name),...pages.map(p=>p.path.slice(1)+'index.html')];
const assetLimit=256*1024,totalLimit=512*1024;
const check=(ok,message)=>{if(!ok)throw Error(message)};
const routeFiles=new Map(pages.map(p=>[p.path,p.path.slice(1)+'index.html']));
const routeFor=(path)=>routeFiles.get(path)??path.slice(1);
const htmlIds=html=>new Set([...html.matchAll(/\bid="([^"]+)"/g)].map(m=>m[1]));
const robotsTag=html=>html.match(/<meta name="robots" content="([^"]+)">/)?.[1];

export async function verifyOutput(root,config){
 check((await lstat(root)).isDirectory(),'Non-regular output root');
 const expected=new Set([...baseFiles,...(config.indexable?['sitemap.xml']:[])]);
 const allowedDirs=new Set([...expected].flatMap(path=>{
  const parts=path.split('/');parts.pop();return parts.map((_,i)=>parts.slice(0,i+1).join('/'));
 }));
 const content=new Map();
 async function walk(dir,relative=''){
  for(const entry of await readdir(dir,{withFileTypes:true})){
   const path=relative+entry.name,full=join(dir,entry.name);
   if(entry.isDirectory()){
    check(allowedDirs.has(path),'Unexpected output directory: '+path);
    await walk(full,path+'/');
   }else{
    check(entry.isFile()&&!entry.isSymbolicLink(),'Non-regular output: '+path);
    check(expected.has(path),'Unexpected output: '+path);
    const stat=await lstat(full);
    check(stat.isFile()&&stat.size>0&&stat.size<=assetLimit,'Invalid output size/type: '+path);
    content.set(path,await readFile(full));
   }
  }
 }
 await walk(root);
 for(const path of expected)check(content.has(path),'Missing output: '+path);
 const total=[...content.values()].reduce((n,buf)=>n+buf.length,0);
 check(total<totalLimit,'Output exceeds static size budget');
 const str=path=>content.get(path).toString('utf8');
 const expectedRobots=config.indexable?'index, follow':'noindex, follow';
 for(const [route,path] of routeFiles){
  const html=str(path);
  check(robotsTag(html)===expectedRobots,'Robots metadata mismatch: '+route);
  const canonical=[...html.matchAll(/<link rel="canonical" href="([^"]+)">/g)].map(m=>m[1]);
  check(config.origin?canonical.length===1&&canonical[0]===config.origin+route:canonical.length===0,'Canonical mismatch: '+route);
  const scripts=[...html.matchAll(/<script type="application\/ld\+json">[^<]*<\/script>/g)];
  const moduleCount=html.split(homeModule).length-1;
  check(moduleCount===(route==='/'?1:0),'Unexpected local module: '+route);
  const inert=html.replace(homeModule,'').replace(/<script type="application\/ld\+json">[^<]*<\/script>/g,'');
  check(!/<(?:script|iframe|object|embed|form)\b|\son[a-z]+\s*=/i.test(inert),'Executable or embedded content: '+route);
  check(scripts.length===(config.indexable?1:0),'Unexpected structured data: '+route);
  if(config.indexable){
   const data=JSON.parse(scripts[0][0].slice('<script type="application/ld+json">'.length,-'</script>'.length));
   check(data['@context']==='https://schema.org'&&data['@graph']?.some(n=>n['@type']==='WebPage'&&n.url===config.origin+route),'Invalid structured data: '+route);
  }
  // The generator emits quoted, root-relative local references. External links are
  // documentation references, not dependencies, and are not fetched by preflight.
  for(const m of html.matchAll(/\b(href|src)="([^"]+)"/g)){
   const [,kind,raw]=m;
   const value=raw.replaceAll('&amp;','&');
   if(/^[a-z][a-z0-9+.-]*:/i.test(value)){
    check(kind==='href'&&value.startsWith('https://'),'Unsafe resource reference: '+route);
    continue;
   }
   check(!value.startsWith('//')&&(value.startsWith('/')||value.startsWith('#')),'Unexpected reference: '+route);
   const u=new URL(value,'https://preflight.invalid'+route);
   check(u.origin==='https://preflight.invalid'&&!u.search,'Unsafe local reference: '+route);
   const target=routeFor(u.pathname);
   check(content.has(target),'Broken internal link: '+route+' -> '+value);
   if(u.hash)check(target.endsWith('.html')&&htmlIds(str(target)).has(decodeURIComponent(u.hash.slice(1))),'Missing fragment: '+route+' -> '+value);
  }
 }
 const notFound=str('404.html');
 check(robotsTag(notFound)==='noindex'&&!/<(?:script|iframe|object|embed|form)\b/i.test(notFound),'Invalid 404 document');
 const robots=str('robots.txt');
 const sitemapLine=config.indexable?'Sitemap: '+config.origin+'/sitemap.xml\n':'';
 check(robots==='User-agent: *\nAllow: /\n'+sitemapLine,'Unexpected robots.txt');
 if(config.indexable){
  const locs=[...str('sitemap.xml').matchAll(/<loc>([^<]+)<\/loc>/g)].map(m=>m[1]);
  check(JSON.stringify(locs)===JSON.stringify(pages.map(p=>config.origin+p.path)),'Sitemap routes mismatch');
 }
 const headers=str('_headers'),global=headers.split('\n/')[0];
 for(const rule of ["Content-Security-Policy: default-src 'none'","script-src 'self'","connect-src 'none'","frame-ancestors 'none'","X-Content-Type-Options: nosniff","X-Frame-Options: DENY","Permissions-Policy: camera=(), microphone=(), geolocation=()"])check(global.includes(rule),'Missing security header: '+rule);
 check(global.includes('X-Robots-Tag: noindex')===!config.indexable,'Global noindex mismatch');
 for(const path of ['llms.txt','llms-full.txt'])check(headers.includes('/'+path+'\n  Content-Type: text/plain; charset=utf-8'),'Missing text MIME rule: '+path);
 check(headers.includes('/404.html\n  X-Robots-Tag: noindex'),'Missing 404 noindex rule');
 check(!/@import\b|url\s*\(\s*["']?\s*(?:https?:|\/\/|data:)/i.test(publicAssets.filter(name=>name.endsWith('.css')).map(name=>str('assets/'+name)).join('\n')),'External CSS dependency');
 check(!/<(?:script|foreignObject)\b|\son[a-z]+\s*=|(?:href|src)\s*=/i.test(str('assets/logo.svg')),'Unsafe SVG');
 for(const asset of publicAssets)check(content.get('assets/'+asset).equals(await readFile(join(here,'assets',asset))),'Asset differs from reviewed source: '+asset);
 const digest=createHash('sha256');
 for(const path of [...content.keys()].sort()){
  digest.update(path+'\0'+content.get(path).length+'\0');digest.update(content.get(path));
 }
 return {indexable:config.indexable,files:content.size,bytes:total,sha256:digest.digest('hex')};
}

export async function preflight(){
 const root=await mkdtemp(join(tmpdir(),'tg-pages-preflight-'));
 const production={SITE_URL:'https://example.com',CF_PAGES:'1',CF_PAGES_BRANCH:'main'};
 const cases=[['production',production],['preview',{...production,CF_PAGES_BRANCH:'preview'}],['unconfigured',{}],['missing-branch',{SITE_URL:production.SITE_URL,CF_PAGES:'1'}]];
 try{
  const results=[];
  for(const [mode,env] of cases){
   const out=join(root,'dist');
   await build(out,env);
   const config=siteConfig(env),first=await verifyOutput(out,config);
   await build(out,env);
   const second=await verifyOutput(out,config);
   check(first.sha256===second.sha256,'Non-reproducible build: '+mode);
   results.push({mode,...second});
  }
  return results;
 }finally{await rm(root,{recursive:true,force:true})}
}
if(process.argv[1]&&fileURLToPath(import.meta.url)===process.argv[1]){
 if(process.argv[2]==='--verify')console.log(JSON.stringify(await verifyOutput(join(here,'dist'),siteConfig(process.env)),null,2));
 else if(process.argv.length===2)console.log(JSON.stringify(await preflight(),null,2));
 else throw Error('Usage: node site/preflight.mjs [--verify]');
}
