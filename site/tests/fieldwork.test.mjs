import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {pages} from '../content.mjs';
import {render,siteConfig} from '../build.mjs';

test('Original rebrand provides an original mark and a complete scroll narrative',async()=>{
 const html=render(pages[0],siteConfig({}));
 for(const id of ['fieldwork','story','product-experience','studio-tour','capabilities','architecture','integrations','agent-loop','roadmap','faq']) assert.ok(html.includes('id="'+id+'"'),id);
 for(const phase of ['arrange','act','assert']) assert.ok(html.includes('data-chapter="'+phase+'"'),phase);
 assert.match(html,/class="story-instrument"/);
 assert.match(html,/v0\.1\.0-rc\.1 source preview/);
 assert.match(html,/Native packages are not released/);
 assert.match(html,/No real bot or API connection/);
 const logo=await readFile(new URL('../assets/logo.svg',import.meta.url),'utf8');
 assert.match(logo,/Relay Gate/);
 assert.doesNotMatch(logo,/<script|<image|<use|href=|<foreignObject/i);
});
test('scroll director clamps progress and selects stable narrative stages',async()=>{
 const {chapterAt,clampProgress}=await import('../assets/motion-model.mjs');
 assert.equal(clampProgress(-2),0);
 assert.equal(clampProgress(2),1);
 assert.equal(chapterAt(0),'arrange');
 assert.equal(chapterAt(.5),'act');
 assert.equal(chapterAt(1),'assert');
});


test('roadmap marks verified source-wrapper distribution available without native binaries',()=>{
 const html=render(pages[0],siteConfig({}));
 const block=html.match(/<section class="roadmap band" id="roadmap">[\s\S]*?<\/section>/)?.[0];
 assert.ok(block);
 assert.equal((block.match(/<span>AVAILABLE IN RC1<\/span>/g)||[]).length,4);
 assert.doesNotMatch(block,/IN DEVELOPMENT/);
 assert.match(block,/<h3>npm &amp; PyPI distribution<\/h3>[\s\S]*?<span>AVAILABLE IN RC1<\/span>/);
 assert.match(block,/Native packages are not released/);
});
