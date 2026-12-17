import {test} from 'node:test';
import assert from 'node:assert/strict';
import {pages} from '../content.mjs';
import {render,siteConfig} from '../build.mjs';
test('documentation portal has real routes, language counterparts and truthful release status',()=>{
 const paths=['/docs/','/docs/installation/node/','/docs/installation/python/','/docs/integration/node/','/docs/integration/python/','/docs/first-test/','/docs/features/','/docs/studio/','/docs/business/','/docs/automation/','/docs/api/','/docs/security/','/docs/troubleshooting/'];
 for(const path of paths){
  const page=pages.find(p=>p.path===path);assert.ok(page,path);
  const html=render(page,siteConfig({}));
  assert.match(html,/aria-label="Documentation navigation"/);
  assert.match(html,/aria-label="On this page"/);
  assert.match(html,/v0\.1\.0-rc\.1/);
  assert.match(html,/Native binaries are not released/i);
  assert.doesNotMatch(html,/pre-alpha|runtime and SDKs are not yet released/i);
  assert.match(html,/<link rel="stylesheet" href="\/assets\/docs.css">/);
  assert.doesNotMatch(html,/<script/i);
  if(path==='/docs/installation/node/')assert.match(html,/npm install tg-sandbox@0\.1\.0-rc\.1/);
  else assert.doesNotMatch(html,/npm install\s+tg-sandbox/i);
  if(path==='/docs/installation/python/')assert.match(html,/python -m pip install tg-sandbox==0\.1\.0rc1/);
  else assert.doesNotMatch(html,/pip install\s+tg-sandbox/i);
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


test('source installation is actionable while native distribution remains unpublished',()=>{
 for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/installation/'+lang+'/');
  assert.match(page.body,/git clone --branch v0\.1\.0-rc\.1/);
  assert.match(page.body,/go build -mod=readonly -o sandbox-sdk\.exe \.\/cmd\/sandbox/);
  assert.ok(page.body.includes(lang==='node'?'node first-test.mjs':'python first-test.py'));
  assert.ok(page.body.includes(lang==='node'?'./sdk/node/index.mjs':'from tg_sandbox import Sandbox'));
  assert.match(page.body,/No public runtime binary is distributed/i);
  assert.match(page.body,/only SDK hash manifests/);
  assert.doesNotMatch(page.body,/Installation not available yet/i);
  if(lang==='node')assert.match(page.body,/npm install tg-sandbox@0\.1\.0-rc\.1/);
  if(lang==='python')assert.match(page.body,/python -m pip install tg-sandbox==0\.1\.0rc1/);
 }
});


test('registry publication and verified SDK installations are accurately described',()=>{
 const intro=pages.find(p=>p.path==='/docs/');
 assert.match(intro.body,/id="registry-release"/);
 assert.match(intro.body,/CI-tested on Linux, macOS and Windows; explicit local runtime required/);
 assert.match(intro.body,/Both source-wrapper RC1 packages are public/);
 assert.match(intro.body,/npm 0\.1\.0-rc\.1/);
 assert.match(intro.body,/Both clean installations and local runtime smoke tests passed on Linux/);
 assert.doesNotMatch(intro.body,/public install smoke (?:is )?pending/i);
 assert.match(intro.body,/REGISTRY-PUBLISHING\.md/);
 for(const lang of ['node','python']){
  const page=pages.find(p=>p.path==='/docs/installation/'+lang+'/');
  assert.match(page.body,/three-platform preflight/i);
  assert.match(page.body,/href="\/docs\/#registry-release"/);
  if(lang==='node')assert.match(page.body,/npm install tg-sandbox@0\.1\.0-rc\.1/);
  if(lang==='python')assert.match(page.body,/python -m pip install tg-sandbox==0\.1\.0rc1/);
 }
 assert.match(pages.find(p=>p.path==='/').body,/href="\/docs\/#registry-release"/);
 assert.match(pages.find(p=>p.path==='/roadmap/').body,/Both public RC1 downloads and clean Linux runtime tests verified/);
});
