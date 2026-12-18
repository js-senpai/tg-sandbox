import {test} from 'node:test';
import assert from 'node:assert/strict';
import {pages} from '../content.mjs';
import {render,siteConfig} from '../build.mjs';
test('development guide and landing describe the independent engines',()=>{
 const guide=pages.find(p=>p.path==='/docs/development/').body;
 assert.match(guide,/UNPUBLISHED 0\.2\.0/);
 assert.match(guide,/Sandbox.start\(\)/);
 assert.match(guide,/Go databases are not migrated/);
 const landing=pages.find(p=>p.path==='/').body;
 assert.match(landing,/Two engines/);
 assert.match(landing,/HTTP contract/);
 assert.doesNotMatch(landing,/One engine\.<br><em>Not two/);
});
test('roadmap explains the standalone engines and open release gate',()=>{
 const roadmap=pages.find(p=>p.path==='/roadmap/').body;
 assert.match(roadmap,/Standalone Node\.js and Python engines/);
 assert.match(roadmap,/development checkout/);
 assert.match(roadmap,/49\/49 scenarios/);
 assert.match(roadmap,/47\/47 checks/);
 assert.match(roadmap,/hosted Linux, macOS and Windows runtime verification/);
 assert.match(roadmap,/Go databases are not migrated/);
});
test('documentation portal has real routes, language counterparts and truthful release status',()=>{
 const paths=['/docs/','/docs/installation/node/','/docs/installation/python/','/docs/integration/node/','/docs/integration/python/','/docs/first-test/','/docs/features/','/docs/studio/','/docs/business/','/docs/automation/','/docs/api/','/docs/security/','/docs/troubleshooting/'];
 for(const path of paths){
  const page=pages.find(p=>p.path===path);assert.ok(page,path);
  const html=render(page,siteConfig({}));
  assert.match(html,/aria-label="Documentation navigation"/);
  assert.match(html,/aria-label="On this page"/);
  assert.match(html,/v0\.1\.0-rc\.1/);
  assert.match(html,/UNPUBLISHED 0\.2\.0/);
  assert.doesNotMatch(html,/pre-alpha|runtime and SDKs are not yet released/i);
  assert.match(html,/<link rel="stylesheet" href="\/assets\/docs.css">/);
  assert.doesNotMatch(html,/<script/i);
  assert.doesNotMatch(html,/\bgo\s+(?:build|run)\b|Go 1\.27/i);
  for(const match of page.body.matchAll(/href="(\/docs\/[^"#]*)"/g))assert.ok(pages.some(p=>p.path===match[1]),match[1]);
  for(const match of page.body.matchAll(/href="#([^"]+)"/g))assert.ok(page.body.includes('id="'+match[1]+'"'),match[1]);
 }
 for(const topic of ['installation','integration'])for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/'+topic+'/'+lang+'/');
  assert.ok(page.body.includes('href="/docs/'+topic+'/'+(lang==='node'?'python':'node')+'/"'));
  assert.match(page.body,/aria-label="SDK language"/);
 }
 assert.match(pages.find(p=>p.path==='/docs/integration/node/').body,/apiRoot/);
 assert.match(pages.find(p=>p.path==='/docs/integration/python/').body,/TelegramAPIServer/);
});

test('language installation pages have distinct titles',()=>{const node=pages.find(p=>p.path==='/docs/installation/node/');const python=pages.find(p=>p.path==='/docs/installation/python/');assert.match(node.title,/Node\.js/);assert.match(python.title,/Python/);assert.notEqual(node.title,python.title);});


test('source installation is actionable while engine packages remain unpublished',()=>{
 for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/installation/'+lang+'/');
  assert.match(page.body,/npm install \/path\/to\/tg-sandbox\/sdk\/node|python -m pip install \/path\/to\/tg-sandbox\/sdk\/python/);
  assert.match(page.body,/0\.2\.0/);
  assert.match(page.body,/unpublished/i);
  assert.ok(page.body.includes(lang==='node'?'node first-test.mjs':'python first-test.py'));
  assert.ok(page.body.includes(lang==='node'?'Sandbox.start()':'Sandbox.start()'));
  assert.doesNotMatch(page.body,/Installation not available yet/i);
  assert.match(page.body,/historical/i);
  assert.doesNotMatch(page.body,/\bgo\s+(?:build|run)\b|Go 1\.27/i);
 }
});


test('registry publication and verified SDK installations are accurately described',()=>{
 const intro=pages.find(p=>p.path==='/docs/');
 assert.match(intro.body,/id="registry-release"/);
 assert.match(intro.body,/Version 0\.2\.0 development packages; unpublished/);
 assert.match(intro.body,/Historical RC1/);
 assert.match(intro.body,/npm 0\.1\.0-rc\.1/);
 assert.match(intro.body,/49\/49 scenarios/);
 assert.doesNotMatch(intro.body,/public install smoke (?:is )?pending/i);
 assert.match(intro.body,/historical Go runtime/);
 for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/installation/'+lang+'/');
  assert.match(page.body,/historic|Historical/);
  assert.match(page.body,/0\.2\.0/);
 }
 assert.match(pages.find(p=>p.path==='/').body,/href="\/docs\/#registry-release"/);
 assert.match(pages.find(p=>p.path==='/roadmap/').body,/Historical source RC1/);
});

test('native engine development guide is discoverable and gives source-only instructions',()=>{
 const page=pages.find(p=>p.path==='/docs/development/');
 assert.ok(page);
 const html=render(page,siteConfig({}));
 assert.match(html,/Node\.js 22\.13/);
 assert.match(html,/Python 3\.10/);
 assert.match(html,/npm install \/path\/to\/tg-sandbox\/sdk\/node/);
 assert.match(html,/python -m pip install \/path\/to\/tg-sandbox\/sdk\/python/);
 assert.match(html,/Sandbox\.start\(\)/);
 assert.match(html,/Go databases/);
 assert.match(html,/unpublished/i);
 assert.match(pages.find(p=>p.path==='/').body,/href="\/docs\/development\/"/);
 assert.match(pages.find(p=>p.path==='/docs/').body,/href="\/docs\/development\/"/);
});

test('native engine release status separates completed local QA from open release gates',()=>{
 const page=pages.find(p=>p.path==='/docs/development/');
 assert.match(page.body,/Local Node\.js and Python suites passed/i);
 assert.match(page.body,/49\/49 scenarios/);
 assert.match(page.body,/47\/47 checks/);
 assert.match(page.body,/Telegraf, grammY, aiogram and python-telegram-bot/i);
 assert.match(page.body,/hosted Linux, macOS and Windows runtime verification remains open/i);
 assert.match(page.body,/Historical RC1 packages continue to use the Go runtime/i);
 assert.doesNotMatch(page.body,/full Go feature-inventory comparison/);
});

test('current site presents standalone 0.2.0 engines and keeps RC1 historical',()=>{
 const home=render(pages.find(p=>p.path==='/'),siteConfig({}));
 const intro=pages.find(p=>p.path==='/docs/');
 const roadmap=pages.find(p=>p.path==='/roadmap/');
 assert.match(home,/standalone Node\.js and Python engines/i);
 assert.match(home,/0\.2\.0/);
 assert.match(home,/unpublished/i);
 assert.match(home,/historical[^<]{0,80}v0\.1\.0-rc\.1/i);
 assert.match(intro.body,/standalone Node\.js and Python engines/i);
 assert.match(intro.body,/0\.2\.0/);
 assert.match(intro.body,/unpublished/i);
 assert.match(intro.body,/historical[^<]{0,120}Go runtime/i);
 assert.match(roadmap.body,/Historical source RC1/);
 assert.match(roadmap.body,/Independent Node\.js and Python engines/);
 assert.doesNotMatch(roadmap.body,/Local Go runtime/);
});

test('current installation pages use standalone source packages, not historical wrappers',()=>{
 for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/installation/'+lang+'/');
  assert.match(page.body,/0\.2\.0/);
  assert.match(page.body,/unpublished/i);
  assert.match(page.body,lang==='node'?/npm install \/path\/to\/tg-sandbox\/sdk\/node/:/python -m pip install \/path\/to\/tg-sandbox\/sdk\/python/);
  assert.match(page.body,/historical/i);
  assert.match(page.body,/v0\.1\.0-rc\.1/);
  assert.doesNotMatch(page.body,/go build|go run|Go 1\.27/);
  assert.doesNotMatch(page.body,lang==='node'?/npm install tg-sandbox@0\.1\.0-rc\.1/:/pip install tg-sandbox==0\.1\.0rc1/);
 }
});
