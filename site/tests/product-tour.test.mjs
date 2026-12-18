import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {pages} from '../content.mjs';
import {render,siteConfig} from '../build.mjs';

test('product tour and integration storytelling are static, truthful and navigable',()=>{
  const html=render(pages[0],siteConfig({}));
  for(const id of ['studio-tour','integrations','agent-loop','faq']) assert.ok(html.includes('id="'+id+'"'),id);
  for(const id of ['studio-chat','studio-inspector','studio-business']) assert.ok(html.includes('id="'+id+'"'),id);
  assert.match(html,/STUDIO CONCEPT/i);
  assert.match(html,/Conceptual configuration/);
  assert.match(html,/Examples above are conceptual/);
  assert.match(html,/Historical RC1 registry downloads and clean Linux runtime tests passed/);
  assert.match(html,/Native packages are unpublished/);
  assert.match(html,/No MCP calls are executed/);
  assert.match(html,/href="\/#studio-tour"/);
  assert.doesNotMatch(html.replace(/<script type="module" src="\/assets\/experience\.mjs"><\/script>/g,''),/<script|<iframe|<form\b/i);
});
test('scroll scenes are progressive and local',async()=>{
  const css=await readFile(new URL('../assets/style.css',import.meta.url),'utf8');
  assert.match(css,/\.story-instrument\{position:sticky/);
  assert.match(css,/animation-timeline:view\(\)/);
  assert.match(css,/prefers-reduced-motion:no-preference/);
  assert.match(css,/prefers-reduced-motion:reduce/);
  assert.doesNotMatch(css,/@import|url\(https?:/i);
});
test('shared documentation navigation identifies current page',()=>{
  const html=render(pages.find(p=>p.path==='/docs/'),siteConfig({}));
  assert.match(html,/<a href="\/docs\/" aria-current="page">Docs<\/a>/);
});
