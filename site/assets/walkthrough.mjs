import {tourStages,tourStageAt} from './walkthrough-model.mjs';
const track=document.querySelector('[data-tour-track]');
const scene=track?.querySelector('[data-tour-scene]');
if(track&&scene){
 const chapters=[...track.querySelectorAll('[data-tour-step]')];
 const media=matchMedia('(prefers-reduced-motion: reduce)');
 const narrow=matchMedia('(max-width: 820px)');
 const labels=['CONNECT LOCAL API','VIRTUAL USER EVENT','INSPECT BOT REPLY','ASSERT & REPLAY'];
 const counts=['01 EVENT','02 EVENTS','03 EVENTS','03 EVENTS'];
 let frame=0,last=-1;
 function paint(){
  frame=0;
  const bounds=track.getBoundingClientRect();
  const line=innerHeight*(narrow.matches?.70:.46);
  // Read the chapter positions, not a fixed scroll height. Works with resized text.
  let index=0;
  for(let i=0;i<chapters.length;i++)if(chapters[i].getBoundingClientRect().top<=line)index=i;
  if(media.matches)index=3;
  const p=media.matches?1:Math.max(0,Math.min(1,(line-bounds.top)/Math.max(1,bounds.height)));
  scene.style.setProperty('--tour-progress',String(p));
  if(index===last)return;last=index;
  const stage=tourStageAt(index/4);
  scene.dataset.tourState=stage;
  scene.dataset.tourEnhanced='true';
  scene.querySelector('[data-tour-number]').textContent=String(index+1).padStart(2,'0');
  scene.querySelector('[data-tour-label]').textContent=labels[index];
  scene.querySelector('[data-tour-count]').textContent=counts[index];
  for(const el of scene.querySelectorAll('[data-tour-reveal]'))el.toggleAttribute('data-tour-visible',Number(el.dataset.tourReveal)<=index);
  for(const [i,chapter] of chapters.entries())chapter.toggleAttribute('data-tour-current',i===index);
 }
 function schedule(){if(!frame)frame=requestAnimationFrame(paint);}
 addEventListener('scroll',schedule,{passive:true});
 addEventListener('resize',schedule,{passive:true});
 media.addEventListener('change',schedule);
 new ResizeObserver(schedule).observe(track);
 schedule();
}
