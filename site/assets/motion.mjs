import {clampProgress,chapterAt} from './motion-model.mjs';
import {createParticleScene} from './particle-renderer.mjs';
const story=document.querySelector('[data-story]');
const instrument=story?.querySelector('.story-instrument');
const media=matchMedia('(prefers-reduced-motion: reduce)');
const scene=instrument?createParticleScene(instrument,{reduced:media}):null;
let frame=0;
function renderStory(){frame=0;if(!story||!instrument)return;const bounds=story.getBoundingClientRect();const progress=media.matches?0:clampProgress((innerHeight*.42-bounds.top)/Math.max(1,bounds.height-innerHeight*.4));const stage=chapterAt(progress);instrument.dataset.storyStage=stage;instrument.style.setProperty('--story-progress',String(progress));instrument.querySelector('[data-story-label]').textContent=stage.toUpperCase();instrument.querySelector('[data-story-index]').textContent=String(['arrange','act','assert'].indexOf(stage)+1).padStart(2,'0');scene?.setProgress(progress);}
function schedule(){if(!frame)frame=requestAnimationFrame(renderStory);}
if(story&&instrument){addEventListener('scroll',schedule,{passive:true});addEventListener('resize',schedule,{passive:true});media.addEventListener('change',schedule);schedule();}
for(const anchor of document.querySelectorAll('.bench-index a[href^="#"]'))anchor.addEventListener('click',()=>{const detail=document.getElementById(anchor.hash.slice(1));if(detail instanceof HTMLDetailsElement)detail.open=true;});
