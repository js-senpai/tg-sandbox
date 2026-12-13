import {clampProgress,chapterAt} from './motion-model.mjs';
const story=document.querySelector('[data-story]');
const instrument=story?.querySelector('.story-instrument');
const media=matchMedia('(prefers-reduced-motion: reduce)');
const desktop=matchMedia('(min-width: 661px)');
let frame=0;
function renderStory(){
 frame=0;if(!story||!instrument)return;
 const bounds=story.getBoundingClientRect();
 const progress=media.matches?0:clampProgress((innerHeight*.42-bounds.top)/Math.max(1,bounds.height-innerHeight*.4));
 const stage=chapterAt(progress);instrument.dataset.storyStage=stage;
 instrument.style.setProperty('--story-progress',String(progress));
 instrument.querySelector('[data-story-label]').textContent=stage.toUpperCase();
 instrument.querySelector('[data-story-index]').textContent=String(['arrange','act','assert'].indexOf(stage)+1).padStart(2,'0');
}
function schedule(){if(!frame)frame=requestAnimationFrame(renderStory);}
if(story&&instrument){addEventListener('scroll',schedule,{passive:true});addEventListener('resize',schedule,{passive:true});media.addEventListener('change',schedule);schedule();}
const hero=document.querySelector('.hero-visual');
if(hero){const pointer=matchMedia('(hover: hover) and (pointer: fine)');hero.addEventListener('pointermove',event=>{if(media.matches||!pointer.matches)return;const r=hero.getBoundingClientRect();hero.style.setProperty('--hero-x',((event.clientX-r.left)/r.width-.5)*12+'px');hero.style.setProperty('--hero-y',((event.clientY-r.top)/r.height-.5)*12+'px');});hero.addEventListener('pointerleave',()=>{hero.style.removeProperty('--hero-x');hero.style.removeProperty('--hero-y');});}
for(const anchor of document.querySelectorAll('.bench-index a[href^="#"]'))anchor.addEventListener('click',()=>{const detail=document.getElementById(anchor.hash.slice(1));if(detail instanceof HTMLDetailsElement)detail.open=true;});
