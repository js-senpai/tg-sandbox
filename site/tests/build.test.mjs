import {test} from 'node:test';import assert from 'node:assert/strict';import {mkdtemp,readFile,rm,access} from 'node:fs/promises';import {tmpdir} from 'node:os';import {join} from 'node:path';import {build,siteConfig,render,homeModule,publicAssets} from '../build.mjs';import {pages} from '../content.mjs';
test('canonical origin and preview indexing',()=>{assert.equal(siteConfig({}).indexable,false);assert.equal(siteConfig({SITE_URL:'https://example.com',CF_PAGES_BRANCH:'feature'}).indexable,false);assert.equal(siteConfig({SITE_URL:'https://example.com',CF_PAGES_BRANCH:'main'}).indexable,true);assert.throws(()=>siteConfig({SITE_URL:'http://example.com'}));assert.throws(()=>siteConfig({SITE_URL:'https://example.com/docs'}));});
test('semantic pages, truthful status, no JS dependency',()=>{const cfg=siteConfig({SITE_URL:'https://example.com'});assert.equal(new Set(pages.map(p=>p.title)).size,pages.length);for(const p of pages){const html=render(p,cfg);assert.equal((html.match(/<h1(?:\s[^>]*)?>/g)||[]).length,1);assert.match(html,/<main id="main">/);assert.ok(html.includes('https://example.com'+p.path));assert.equal(html.split(homeModule).length-1,p.path==='/'?1:0);assert.doesNotMatch(html.replace(homeModule,''),/<script(?! type="application\/ld\+json">)/i);assert.ok(html.includes('lang="en"'));}assert.match(render(pages[0],cfg),/v0\.1\.0-rc\.1/);});
test('build outputs linked files and production sitemap; preview removes sitemap',async()=>{const out=await mkdtemp(join(tmpdir(),'tg-site-'));try{await build(out,{SITE_URL:'https://example.com'});for(const p of pages)await access(join(out,p.path,'index.html'));for(const p of [...publicAssets.map(a=>'assets/'+a),'404.html','llms.txt','robots.txt','_headers'])await access(join(out,p));const sitemap=await readFile(join(out,'sitemap.xml'),'utf8');for(const p of pages)assert.ok(sitemap.includes('https://example.com'+p.path));await build(out,{SITE_URL:'https://example.com',CF_PAGES_BRANCH:'preview'});await assert.rejects(access(join(out,'sitemap.xml')));assert.match(await readFile(join(out,'_headers'),'utf8'),/X-Robots-Tag: noindex/);}finally{await rm(out,{recursive:true,force:true});}});


test('landing and documentation describe verified RC1 distribution',()=>{
 const cfg=siteConfig({});
 const home=render(pages.find(p=>p.path==='/'),cfg);
 assert.match(home,/v0\.1\.0-rc\.1/);
 assert.match(home,/Architecture illustration/);
 for(const feature of ['Scenario','Snapshot','Fault injection','Business','Mini Apps','Stars','MCP'])assert.ok(home.includes(feature),feature);
 const docs=render(pages.find(p=>p.path==='/docs/'),cfg);
 assert.match(docs,/plain HTML, CSS and JavaScript/);
 assert.doesNotMatch(docs,/embedded React|No SDK, webhook/);
 const compat=render(pages.find(p=>p.path==='/compatibility/'),cfg);
 for(const version of ['4.16.3','1.35.0','3.34.0','22.4'])assert.ok(compat.includes(version),version);
 assert.match(compat,/48975084736/);
 assert.match(compat,/MTProto/);
 for(const html of [home,docs,compat])assert.doesNotMatch(html.replace(homeModule,''),/<iframe|<script(?! type="application\/ld\+json">)|<img[^>]+src="https?:/i);
});

test('production discovery is canonical, structured and truthful; preview is fail-closed',()=>{
 const cfg=siteConfig({SITE_URL:'https://example.com',CF_PAGES:'1',CF_PAGES_BRANCH:'main'});
 assert.equal(siteConfig({SITE_URL:'https://example.com',CF_PAGES:'1'}).indexable,false);
 assert.equal(siteConfig({SITE_URL:'https://example.com',WORKERS_CI:'1'}).indexable,false);
 assert.equal(siteConfig({SITE_URL:'https://example.com',WORKERS_CI_BRANCH:'main',CF_PAGES_BRANCH:'preview'}).indexable,false);
 for(const page of pages){
  const html=render(page,cfg);
  assert.equal((html.match(/rel="canonical"/g)||[]).length,1);
  assert.match(html,/<meta name="twitter:card" content="summary">/);
  const json=html.match(/<script type="application\/ld\+json">([^<]+)<\/script>/);
  assert.ok(json,page.path);
  const data=JSON.parse(json[1]);
  assert.equal(data['@context'],'https://schema.org');
  assert.ok(data['@graph'].some(n=>n['@type']==='WebPage'&&n.url==='https://example.com'+page.path));
  assert.doesNotMatch(json[1],/aggregateRating|offers|downloadUrl|softwareVersion/);
  assert.equal(data['@graph'].some(n=>n['@type']==='BreadcrumbList'),page.path!=='/');
  assert.doesNotMatch(render(page,siteConfig({SITE_URL:'https://example.com',CF_PAGES_BRANCH:'preview'})),/application\/ld\+json/);
 }
});
test('plain-text knowledge is linked, bounded to tested scope, and preview cannot advertise a sitemap',async()=>{
 const out=await mkdtemp(join(tmpdir(),'tg-discovery-'));
 try{
  await build(out,{SITE_URL:'https://example.com',CF_PAGES_BRANCH:'main'});
  const index=await readFile(join(out,'llms.txt'),'utf8');
  const full=await readFile(join(out,'llms-full.txt'),'utf8');
  assert.match(index,/https:\/\/example.com\/llms-full\.txt/);
  for(const word of ['Telegraf','4.16.3','grammY','1.35.0','aiogram','3.34.0','22.4','MTProto','v0.1.0-rc.1','npmjs.com/package/tg-sandbox','pypi.org/project/tg-sandbox','no real money'])assert.ok(full.toLowerCase().includes(word.toLowerCase()),word);
  assert.match(full,/Historical source wrappers for npm/);
  assert.match(full,/49\/49 shared behavior scenarios/);
  assert.doesNotMatch(full,/npm public install smoke pending/);
  assert.match(full,/version 0\.2\.1/);
  assert.doesNotMatch(full,/<script/i);
  assert.match(full,/npm install tg-sandbox@0\.2\.1/);
  assert.match(full,/pip install tg-sandbox==0\.2\.1/);
  const headers=await readFile(join(out,'_headers'),'utf8');
  assert.match(headers,/Content-Security-Policy: default-src 'none'/);
  assert.match(headers,/\/llms-full\.txt\n  Content-Type: text\/plain; charset=utf-8/);
  assert.match(headers,/\/404\.html\n  X-Robots-Tag: noindex/);
  assert.match(await readFile(join(out,'robots.txt'),'utf8'),/Sitemap: https:\/\/example.com\/sitemap.xml/);
  await build(out,{SITE_URL:'https://example.com',CF_PAGES:'1',CF_PAGES_BRANCH:'preview'});
  assert.doesNotMatch(await readFile(join(out,'robots.txt'),'utf8'),/Sitemap:/);
  assert.match(await readFile(join(out,'_headers'),'utf8'),/X-Robots-Tag: noindex/);
  await assert.rejects(access(join(out,'sitemap.xml')));
 }finally{await rm(out,{recursive:true,force:true})}
});
