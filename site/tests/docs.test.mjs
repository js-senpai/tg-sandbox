import {test} from 'node:test';
import assert from 'node:assert/strict';
import {pages} from '../content.mjs';
import {render,siteConfig} from '../build.mjs';
test('documentation routes expose navigation and historical context',()=>{
 const paths=['/docs/','/docs/installation/node/','/docs/installation/python/','/docs/integration/node/','/docs/integration/python/','/docs/first-test/','/docs/features/','/docs/studio/','/docs/business/','/docs/automation/','/docs/api/','/docs/security/','/docs/troubleshooting/'];
 for(const path of paths){
  const page=pages.find(p=>p.path===path);assert.ok(page,path);
  const html=render(page,siteConfig({}));
  assert.match(html,/aria-label="Documentation navigation"/);
  assert.match(html,/aria-label="On this page"/);
  assert.match(html,/v0\.1\.0-rc\.1/);
  assert.match(html,/SDK DOCUMENTATION/);
  assert.match(html,/<link rel="stylesheet" href="\/assets\/docs.css">/);
  assert.doesNotMatch(html,/<script|\bgo\s+(?:build|run)\b/i);
  for(const match of page.body.matchAll(/href="(\/docs\/[^"#]*)"/g))assert.ok(pages.some(p=>p.path===match[1]),match[1]);
  for(const match of page.body.matchAll(/href="#([^"]+)"/g))assert.ok(page.body.includes('id="'+match[1]+'"'),match[1]);
 }
 for(const topic of ['installation','integration'])for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/'+topic+'/'+lang+'/');
  assert.ok(page.body.includes('href="/docs/'+topic+'/'+(lang==='node'?'python':'node')+'/"'));
  assert.match(page.body,/aria-label="SDK language"/);
 }
});
test('registry installation guides distinguish standalone SDKs from historical wrappers',()=>{
 for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/installation/'+lang+'/');
  assert.match(page.title,lang==='node'?/Node\.js/:/Python/);
  assert.match(page.body,lang==='node'?/npm install tg-sandbox@0\.2\.3/:/pip install tg-sandbox==0\.2\.3/);
  assert.match(page.body,lang==='node'?/npmjs\.com\/package\/tg-sandbox/:/pypi\.org\/project\/tg-sandbox/);
  assert.match(page.body,/\/path\/to\/tg-sandbox\/sdk\//);
  assert.match(page.body,/historical/i);
  assert.match(page.body,/Sandbox\.start\(\)/);
  assert.doesNotMatch(page.body,/go build|go run|Go 1\.27/);
 }
});
test('development and compatibility evidence remains discoverable',()=>{
 const intro=pages.find(p=>p.path==='/docs/').body;
 const guide=pages.find(p=>p.path==='/docs/development/').body;
 const roadmap=pages.find(p=>p.path==='/roadmap/').body;
 assert.match(intro,/id="registry-release"/);
 assert.match(intro,/49\/49 scenarios/);
 assert.match(guide,/Node\.js 22\.13/);
 assert.match(guide,/Python 3\.10/);
 assert.match(guide,/Sandbox\.start\(\)/);
 assert.match(guide,/47\/47 checks/);
 assert.match(roadmap,/Historical source RC1/);
 assert.match(roadmap,/Legacy databases are not migrated/);
 assert.match(pages.find(p=>p.path==='/docs/integration/node/').body,/apiRoot/);
 assert.match(pages.find(p=>p.path==='/docs/integration/python/').body,/TelegramAPIServer/);
});
