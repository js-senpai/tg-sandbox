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
 assert.match(html,/historical v0\.1\.0-rc\.1 source preview/i);
 assert.match(html,/Node\.js and Python engines/);
 assert.match(html,/SDK installation guides/);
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


test('roadmap separates historical RC1 from standalone engines',()=>{
 const html=render(pages[0],siteConfig({}));
 const block=html.match(/<section class="roadmap band" id="roadmap">[\s\S]*?<\/section>/)?.[0];
 assert.ok(block);
 assert.match(block,/Historical source RC1/);
 assert.match(block,/v0\.1\.0-rc\.1/);
 assert.doesNotMatch(block,/Shared behavior fixtures passed|Both 0\.2\.1 registry installations passed release verification/);
 assert.match(block,/SDK packages/);
 assert.doesNotMatch(block,/npm &amp; PyPI distribution[\s\S]*?AVAILABLE IN RC1/);
});
