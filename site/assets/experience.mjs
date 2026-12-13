import './walkthrough.mjs';
import './motion.mjs';
import {simulate} from './experience-model.mjs';

const lab=document.getElementById('exp-lab');
if(lab){
  const $=id=>document.getElementById(id);
  const scenario=$('exp-scenario'),rights=$('exp-rights'),run=$('exp-run'),reset=$('exp-reset');
  const trace=$('exp-trace'),input=$('exp-input'),reply=$('exp-reply'),outcome=$('exp-outcome'),summary=$('exp-summary'),count=$('exp-count');
  const motion=matchMedia('(prefers-reduced-motion: reduce)');
  let timer=null, generation=0;
  function setStage(stage){
    lab.dataset.stage=String(stage);
    for(const item of lab.querySelectorAll('[data-phase]')){
      if(Number(item.dataset.phase)===stage) item.setAttribute('aria-current','step');
      else item.removeAttribute('aria-current');
    }
  }
  function clear(){
    generation++; clearTimeout(timer); timer=null;
    const fixture=simulate(scenario.value,rights.checked);
    input.textContent=fixture.input; reply.textContent='Awaiting scenario';
    trace.replaceChildren();
    const placeholder=document.createElement('li');placeholder.className='exp-placeholder';placeholder.textContent='Run a scenario to populate the synthetic trace.';trace.append(placeholder);
    count.textContent='00 / 04'; outcome.textContent='Ready to explore';summary.textContent='Select a fixture and run the demonstration.';
    lab.dataset.outcome='idle';setStage(0);
    run.disabled=false;scenario.disabled=false;rights.disabled=scenario.value!=='permission';reset.disabled=false;
  }
  function start(){
    clear(); const id=generation;const fixture=simulate(scenario.value,rights.checked);
    run.disabled=true;scenario.disabled=true;rights.disabled=true;trace.replaceChildren();
    outcome.textContent='Running example';summary.textContent='Tracing synthetic events…';lab.dataset.outcome='running';
    let index=0;
    const next=()=>{
      if(id!==generation)return;
      const e=fixture.events[index++];
      setStage(e.stage);count.textContent=String(index).padStart(2,'0')+' / 04';
      const li=document.createElement('li');li.className='exp-event';li.dataset.kind=e.kind;
      const num=document.createElement('span');num.textContent=String(index).padStart(2,'0');
      const body=document.createElement('div');const title=document.createElement('strong');title.textContent=e.label;
      const detail=document.createElement('small');detail.textContent=e.detail;body.append(title,detail);li.append(num,body);trace.append(li);
      if(index===3)reply.textContent=fixture.reply;
      if(index===fixture.events.length){
        lab.dataset.outcome=fixture.outcome;outcome.textContent=fixture.outcome==='blocked'?'Expected block':'Example matched';summary.textContent=fixture.summary;
        run.disabled=false;scenario.disabled=false;rights.disabled=scenario.value!=='permission';timer=null;
      }else if(motion.matches)next();else timer=setTimeout(next,500);
    };
    next();
  }
  scenario.addEventListener('change',clear);rights.addEventListener('change',clear);
  run.addEventListener('click',start);reset.addEventListener('click',clear);
  clear();
}
