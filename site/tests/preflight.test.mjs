import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,readFile,writeFile,symlink,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {build,siteConfig} from '../build.mjs';
import {verifyOutput,preflight} from '../preflight.mjs';

const production={SITE_URL:'https://example.com',CF_PAGES:'1',CF_PAGES_BRANCH:'main'};
test('Pages preflight verifies reproducible production, preview and unconfigured builds',async()=>{
 const result=await preflight();
 assert.deepEqual(result.map(x=>x.mode),['production','preview','unconfigured','missing-branch']);
 assert.deepEqual(result.map(x=>x.indexable),[true,false,false,false]);
 for(const item of result){
  assert.ok(item.files>=11);
  assert.ok(item.bytes>0&&item.bytes<512*1024);
  assert.match(item.sha256,/^[a-f0-9]{64}$/);
 }
 assert.notEqual(result[0].sha256,result[1].sha256);
});
test('Pages output rejects unexpected files and broken links',async()=>{
 const root=await mkdtemp(join(tmpdir(),'tg-pages-test-'));
 try{
  await build(root,production);
  const config=siteConfig(production);
  await verifyOutput(root,config);
  await writeFile(join(root,'.env'),'SECRET=fixture');
  await assert.rejects(verifyOutput(root,config),/Unexpected output/);
  await rm(join(root,'.env'));
  const path=join(root,'index.html'),html=await readFile(path,'utf8');
  await writeFile(path,html.replace('href="/docs/"','href="/missing/"'));
  await assert.rejects(verifyOutput(root,config),/Broken internal link/);
  await writeFile(path,html.replace('href="/docs/"','href="/docs/#missing"'));
  await assert.rejects(verifyOutput(root,config),/Missing fragment/);
  await writeFile(path,html.replace('</main>','<script src="/assets/extra.js"></script></main>'));
  await assert.rejects(verifyOutput(root,config),/Executable or embedded content/);
  await writeFile(path,html);
  await writeFile(join(root,'assets/experience.mjs'),'// unexpected modification');
  await assert.rejects(verifyOutput(root,config),/Asset differs from reviewed source/);
 }finally{await rm(root,{recursive:true,force:true})}
});
test('Pages output rejects symlinks, stale sitemap and indexing mismatches',async()=>{
 const root=await mkdtemp(join(tmpdir(),'tg-pages-test-'));
 try{
  await build(root,production);
  await rm(join(root,'assets/logo.svg'));
  await symlink(join(root,'robots.txt'),join(root,'assets/logo.svg'));
  await assert.rejects(verifyOutput(root,siteConfig(production)),/Non-regular output/);
  const env={...production,CF_PAGES_BRANCH:'preview'};
  await build(root,env);
  await writeFile(join(root,'sitemap.xml'),'<urlset/>');
  await assert.rejects(verifyOutput(root,siteConfig(env)),/Unexpected output/);
  await rm(join(root,'sitemap.xml'));
  const path=join(root,'index.html'),html=await readFile(path,'utf8');
  await writeFile(path,html.replace('noindex, follow','index, follow'));
  await assert.rejects(verifyOutput(root,siteConfig(env)),/Robots metadata/);
 }finally{await rm(root,{recursive:true,force:true})}
});
