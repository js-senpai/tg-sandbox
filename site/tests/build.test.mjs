import {test} from 'node:test';import assert from 'node:assert/strict';import {mkdtemp,readFile,rm,access} from 'node:fs/promises';import {tmpdir} from 'node:os';import {join} from 'node:path';import {build,siteConfig,render} from '../build.mjs';import {pages} from '../content.mjs';
test('canonical origin and preview indexing',()=>{assert.equal(siteConfig({}).indexable,false);assert.equal(siteConfig({SITE_URL:'https://example.com',CF_PAGES_BRANCH:'feature'}).indexable,false);assert.equal(siteConfig({SITE_URL:'https://example.com',CF_PAGES_BRANCH:'main'}).indexable,true);assert.throws(()=>siteConfig({SITE_URL:'http://example.com'}));assert.throws(()=>siteConfig({SITE_URL:'https://example.com/docs'}));});
test('semantic pages, truthful status, no JS dependency',()=>{const cfg=siteConfig({SITE_URL:'https://example.com'});assert.equal(new Set(pages.map(p=>p.title)).size,pages.length);for(const p of pages){const html=render(p,cfg);assert.equal((html.match(/<h1>/g)||[]).length,1);assert.match(html,/<main id="main">/);assert.ok(html.includes('https://example.com'+p.path));assert.doesNotMatch(html,/<script/i);assert.ok(html.includes('lang="en"'));}assert.match(render(pages[0],cfg),/not yet released/);});
test('build outputs linked files and production sitemap; preview removes sitemap',async()=>{const out=await mkdtemp(join(tmpdir(),'tg-site-'));try{await build(out,{SITE_URL:'https://example.com'});for(const p of pages)await access(join(out,p.path,'index.html'));for(const p of ['assets/logo.svg','assets/brand.css','assets/style.css','404.html','llms.txt','robots.txt','_headers'])await access(join(out,p));const sitemap=await readFile(join(out,'sitemap.xml'),'utf8');for(const p of pages)assert.ok(sitemap.includes('https://example.com'+p.path));await build(out,{SITE_URL:'https://example.com',CF_PAGES_BRANCH:'preview'});await assert.rejects(access(join(out,'sitemap.xml')));assert.match(await readFile(join(out,'_headers'),'utf8'),/X-Robots-Tag: noindex/);}finally{await rm(out,{recursive:true,force:true});}});


test('landing and documentation describe implemented development features without claiming release',()=>{
 const cfg=siteConfig({});
 const home=render(pages.find(p=>p.path==='/'),cfg);
 assert.match(home,/not yet released/);
 assert.match(home,/Architecture illustration/);
 for(const feature of ['Scenario','Snapshot','Fault injection','Business','Mini Apps','Stars','MCP'])assert.ok(home.includes(feature),feature);
 const docs=render(pages.find(p=>p.path==='/docs/'),cfg);
 assert.match(docs,/plain HTML, CSS and JavaScript/);
 assert.doesNotMatch(docs,/embedded React|No SDK, webhook/);
 const compat=render(pages.find(p=>p.path==='/compatibility/'),cfg);
 for(const version of ['4.16.3','1.35.0','3.18.0','21.11.1'])assert.ok(compat.includes(version),version);
 assert.match(compat,/48975084736/);
 assert.match(compat,/MTProto/);
 for(const html of [home,docs,compat])assert.doesNotMatch(html,/<iframe|<script|<img[^>]+src="https?:/i);
});
