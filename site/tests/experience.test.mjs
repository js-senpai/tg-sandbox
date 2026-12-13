import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {pages} from '../content.mjs';
import {render,siteConfig} from '../build.mjs';

test('experience renders a crawlable, explicitly synthetic interactive workspace',()=>{
  const html=render(pages[0],siteConfig({}));
  for(const id of ['product-experience','exp-scenario','exp-run','exp-reset','exp-trace','exp-result','exp-rights']) assert.ok(html.includes('id="'+id+'"'),id);
  assert.match(html,/Browser-only simulation/);
  assert.match(html,/No real bot or API connection/);
  assert.match(html,/<script type="module" src="\/assets\/experience\.mjs"><\/script>/);
  assert.doesNotMatch(render(pages[1],siteConfig({})),/<script/i);
});
test('synthetic callback, denied/allowed permissions and retry traces are deterministic',async()=>{
  const {simulate}=await import('../assets/experience-model.mjs');
  assert.deepEqual(simulate('callback',false),simulate('callback',false));
  assert.equal(simulate('callback',false).outcome,'matched');
  assert.equal(simulate('permission',false).outcome,'blocked');
  assert.equal(simulate('permission',true).outcome,'matched');
  assert.deepEqual(simulate('retry',false).events.map(x=>x.kind),['input','fault','retry','assert']);
  assert.throws(()=>simulate('unknown',false),RangeError);
});
test('worker preview configuration points to static build and noindex is preserved',async()=>{
  const config=JSON.parse(await readFile(new URL('../../wrangler.json',import.meta.url),'utf8'));
  assert.equal(config.name,'tg-sandbox');
  assert.equal(config.assets.directory,'./site/dist');
  assert.equal(config.assets.not_found_handling,'404-page');
  assert.equal(config.build.command,'node site/build.mjs');
  assert.equal(siteConfig({SITE_URL:'https://example.com',WORKERS_CI_BRANCH:'design/premium-landing-scroll'}).indexable,false);
});