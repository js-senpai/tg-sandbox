import { mkdir, writeFile, copyFile, rm } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { join, dirname } from 'node:path';
import { pages, repo, knowledge } from './content.mjs';
const here=dirname(fileURLToPath(import.meta.url));
const escape=s=>s.replaceAll('&','&amp;').replaceAll('"','&quot;').replaceAll('<','&lt;').replaceAll('>','&gt;');
export function siteConfig(env={}){
 const raw=env.SITE_URL;
 let origin='';
 if(raw){const u=new URL(raw);if(u.protocol!=='https:'||u.pathname!=='/'||u.search||u.hash||u.username||u.password)throw Error('SITE_URL must be an HTTPS origin');origin=u.origin;}
 const branches=[env.CF_PAGES_BRANCH,env.WORKERS_CI_BRANCH].filter(Boolean);
 const production=env.PRODUCTION_BRANCH||'main';
 return {origin,indexable:!!origin&&(!env.CF_PAGES||!!env.CF_PAGES_BRANCH)&&(!env.WORKERS_CI||!!env.WORKERS_CI_BRANCH)&&branches.every(b=>b===production)};
}
function structuredData(page,origin){
 const website=origin+'/#website', project=origin+'/#project', url=origin+page.path;
 const graph=[
  {'@type':'WebSite','@id':website,url:origin+'/',name:'TG Sandbox',inLanguage:'en'},
  {'@type':'SoftwareSourceCode','@id':project,name:'TG Sandbox',description:pages[0].description,codeRepository:repo,programmingLanguage:['Go','JavaScript','Python']},
  {'@type':'WebPage','@id':url+'#page',url,name:page.title,description:page.description,inLanguage:'en',isPartOf:{'@id':website},about:{'@id':project},...(page.path==='/'?{mainEntity:{'@id':project}}:{breadcrumb:{'@id':url+'#breadcrumb'}})}
 ];
 if(page.path!=='/')graph.push({'@type':'BreadcrumbList','@id':url+'#breadcrumb',itemListElement:[{'@type':'ListItem',position:1,name:'TG Sandbox',item:origin+'/'},{'@type':'ListItem',position:2,name:page.title,item:url}]});
 // JSON data only: escape HTML-significant characters to prevent closing the element.
 return '<script type="application/ld+json">'+JSON.stringify({'@context':'https://schema.org','@graph':graph}).replace(/</g,'\\u003c').replace(/>/g,'\\u003e').replace(/&/g,'\\u0026')+'</script>';
}
export const publicAssets=['logo.svg','brand.css','style.css','experience.css','experience.mjs','experience-model.mjs','motion-model.mjs','motion.mjs','particle-model.mjs','particle-renderer.mjs','walkthrough-model.mjs','walkthrough.mjs','docs.css'];
export const homeModule='<script type="module" src="/assets/experience.mjs"></script>';
export function render(page,config){
 const {origin,indexable}=config;
 const url=origin+page.path;
 const navLink=(path,label)=>'<a href="'+path+'"'+(page.path===path?' aria-current="page"':'')+'>'+label+'</a>';
 const experienceAssets=page.path==='/'?'<link rel="stylesheet" href="/assets/experience.css">'+homeModule:'';
 const docsAssets=page.path.startsWith('/docs/')?'<link rel="stylesheet" href="/assets/docs.css">':'';
 const meta=origin?'<link rel="canonical" href="'+escape(url)+'"><meta property="og:url" content="'+escape(url)+'">':'';
 return '<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>'+escape(page.title)+'</title><meta name="description" content="'+escape(page.description)+'"><meta name="robots" content="'+(indexable?'index, follow':'noindex, follow')+'">'+meta+'<meta property="og:type" content="website"><meta property="og:title" content="'+escape(page.title)+'"><meta property="og:description" content="'+escape(page.description)+'"><meta property="og:site_name" content="TG Sandbox"><meta property="og:locale" content="en_US"><meta name="twitter:card" content="summary"><meta name="twitter:title" content="'+escape(page.title)+'"><meta name="twitter:description" content="'+escape(page.description)+'"><meta name="theme-color" content="#080c14"><link rel="icon" href="/assets/logo.svg" type="image/svg+xml"><link rel="stylesheet" href="/assets/style.css">'+experienceAssets+docsAssets+(indexable?structuredData(page,origin):'')+'</head><body><a class="skip" href="#main">Skip to content</a><div class="wrap"><header class="mast"><a class="brand" href="/"><img src="/assets/logo.svg" alt="" width="40" height="40"><span class="brand-wordmark">tg <strong>sandbox</strong></span></a><nav class="nav" aria-label="Main"><a href="/#product-experience">Experience</a>'+navLink('/docs/','Docs')+navLink('/compatibility/','Compatibility')+navLink('/roadmap/','Roadmap')+'<a href="https://github.com/js-senpai/tg-sandbox">GitHub ↗</a></nav></header><main id="main">'+page.body+'</main><footer class="foot"><span>TG Sandbox · Independent developer project. Not affiliated with, endorsed by or sponsored by Telegram.</span><span><a href="/docs/">Documentation</a><a href="/llms.txt">LLM index</a><a href="/llms-full.txt">Plain-text guide</a><a href="https://github.com/js-senpai/tg-sandbox">Source</a></span></footer></div></body></html>';
}
export async function build(out=join(here,'dist'),env=process.env){
 const config=siteConfig(env);
 await rm(out,{recursive:true,force:true});await mkdir(join(out,'assets'),{recursive:true});
 for(const asset of publicAssets)await copyFile(join(here,'assets',asset),join(out,'assets',asset));
 for(const page of pages){const dir=join(out,page.path);await mkdir(dir,{recursive:true});await writeFile(join(dir,'index.html'),render(page,config));}
 await writeFile(join(out,'404.html'),'<!doctype html><html lang="en"><meta charset="utf-8"><meta name="robots" content="noindex"><title>Page not found — TG Sandbox</title><h1>Page not found</h1><a href="/">Return home</a></html>');
 await writeFile(join(out,'robots.txt'),'User-agent: *\nAllow: /\n'+(config.indexable?'Sitemap: '+config.origin+'/sitemap.xml\n':''));
 if(config.indexable)await writeFile(join(out,'sitemap.xml'),'<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'+pages.map(p=>'<url><loc>'+escape(config.origin+p.path)+'</loc></url>').join('')+'</urlset>');
 await writeFile(join(out,'llms.txt'),'# TG Sandbox\n\n> Independent local Telegram Bot API emulator. Public source-only release candidate v0.1.0-rc.1. PyPI RC1 download verified; npm RC1 staged for approval. Public installation verification is pending. Native binaries are not released.\n\n## Public documentation\n'+pages.map(p=>'- ['+p.title+']('+(config.origin||'')+p.path+'): '+p.description).join('\n')+'\n- [Plain-text developer guide]('+(config.origin||'')+'/llms-full.txt): consolidated capabilities, limits, quickstart and evidence.\n- [Source](https://github.com/js-senpai/tg-sandbox)\n');
 await writeFile(join(out,'llms-full.txt'),knowledge(config.origin));
 await writeFile(join(out,'_headers'),'/*\n  X-Content-Type-Options: nosniff\n  Referrer-Policy: strict-origin-when-cross-origin\n  X-Frame-Options: DENY\n  Permissions-Policy: camera=(), microphone=(), geolocation=()\n  Content-Security-Policy: default-src \'none\'; style-src \'self\'; img-src \'self\'; script-src \'self\'; connect-src \'none\'; base-uri \'none\'; frame-ancestors \'none\'; form-action \'none\'\n'+(config.indexable?'':'  X-Robots-Tag: noindex\n')+'/404.html\n  X-Robots-Tag: noindex\n/llms.txt\n  Content-Type: text/plain; charset=utf-8\n/llms-full.txt\n  Content-Type: text/plain; charset=utf-8\n');
 console.log('Built '+pages.length+' pages; indexable='+config.indexable);
}
if(process.argv[1]&&fileURLToPath(import.meta.url)===process.argv[1])await build();

