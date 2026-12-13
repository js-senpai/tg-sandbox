import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
const read=path=>readFileSync(new URL(path,import.meta.url),'utf8');
const runtime='../../internal/runtime/studio/';
test('brand assets match across public site and embedded Studio',()=>{
 for(const name of ['logo.svg','brand.css'])assert.equal(read('../assets/'+name),read(runtime+name));
 assert.match(read('../assets/logo.svg'),/viewBox="0 0 64 64"/);
 assert.doesNotMatch(read('../assets/logo.svg'),/<(?:script|image|foreignObject)\b|\bhref\s*=/i);
 assert.match(read(runtime+'index.html'),/href="\/studio\/brand.css"/);
});
function luminance(hex){
 const channels=hex.slice(1).match(/../g).map(c=>parseInt(c,16)/255).map(c=>c<=0.04045?c/12.92:((c+0.055)/1.055)**2.4);
 return channels[0]*0.2126+channels[1]*0.7152+channels[2]*0.0722;
}
test('brand text and action contrast',()=>{
 const css=read('../assets/brand.css');
 const token=name=>{const match=new RegExp('--brand-'+name+': (#[0-9A-Fa-f]{6});').exec(css);assert.ok(match,name);return match[1]};
 for(const [a,b] of [['ink','paper'],['muted','paper'],['muted','surface'],['surface','blue'],['success','surface'],['warning','surface'],['danger','surface'],['ink','highlight']]){
  const x=luminance(token(a)),y=luminance(token(b));
  assert.ok((Math.max(x,y)+0.05)/(Math.min(x,y)+0.05)>=4.5,a+' on '+b);
 }
});

test('Relay Studio matches the current desktop landing palette and contrast',()=>{
 const css=read('../assets/brand.css');
 const token=name=>{const match=new RegExp('--relay-'+name+': (#[0-9A-Fa-f]{6});').exec(css);assert.ok(match,name);return match[1].toLowerCase()};
 const site=read('../assets/style.css');
 const relay=site.slice(site.indexOf('/* Relay —'));
 for(const [name,alias] of [['paper','paper'],['ink','ink'],['muted','muted'],['accent','blue']]){
  assert.match(relay,new RegExp('--'+alias+':'+token(name),'i'));
 }
 for(const [a,b] of [['ink','paper'],['ink','surface'],['muted','paper'],['muted','surface'],['ink','raised'],['ink','user'],['muted','input'],['accent','surface'],['action-ink','action'],['focus','input'],['success','paper']]){
  const x=luminance(token(a)),y=luminance(token(b));
  assert.ok((Math.max(x,y)+0.05)/(Math.min(x,y)+0.05)>=4.5,a+' on '+b);
 }
 const x=luminance(token('control-line')),y=luminance(token('input'));
 assert.ok((Math.max(x,y)+0.05)/(Math.min(x,y)+0.05)>=3,'input border');
 assert.match(read(runtime+'style.css'),/color-scheme:dark/);
});

test('Studio keeps keyboard access and section labels consistent',()=>{
 const html=read(runtime+'index.html'),css=read(runtime+'style.css');
 assert.match(html,/<div class="trace-scroll" role="region" aria-label="Bot API request journal" tabindex="0">/);
 assert.match(css,/\.skip:focus\{[^}]*position:fixed[^}]*z-index:30/);
 assert.match(css,/\.trace-scroll:focus-visible\{[^}]*outline:/);
 assert.deepEqual([...html.matchAll(/DEVELOPER TOOLS \/ (\d+)/g)].map(m=>m[1]),['02','03','04','05','06','07']);
 assert.match(css,/@media\(max-width:600px\)\{[^}]*\.studio-header\{position:static/);
});
