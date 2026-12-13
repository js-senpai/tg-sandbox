// Original analytic point geometry. Every target uses a fixed point identity.
const TAU=Math.PI*2;
const tracks=[[[10,27],[10,11],[43,11],[54,22],[29,22],[29,31]],[[54,37],[54,53],[21,53],[10,42],[35,42],[35,33]]];
const check=[[-.65,.03],[-.18,-.43],[.75,.55]];
const clamp=n=>Math.max(0,Math.min(1,Number.isFinite(n)?n:0));
export function morphAt(progress){const value=clamp(progress);const anchors=[.15,.34,.64,.94];let from=0;while(from<2&&value>=anchors[from+1])from++;const t=clamp((value-anchors[from])/(anchors[from+1]-anchors[from]));return {from,to:from+1,mix:t*t*(3-2*t)};}
function random(seed){let a=seed>>>0;return ()=>{a=(Math.imul(1664525,a)+1013904223)>>>0;return a/4294967296;};}
function line(points,t){const lengths=points.slice(1).map((p,i)=>Math.hypot(p[0]-points[i][0],p[1]-points[i][1]));let d=t*lengths.reduce((a,b)=>a+b,0);for(let i=0;i<lengths.length;i++){if(d<=lengths[i]||i===lengths.length-1){const s=d/lengths[i];return [points[i][0]+(points[i+1][0]-points[i][0])*s,points[i][1]+(points[i+1][1]-points[i][1])*s];}d-=lengths[i];}}
const vary=(r,n)=> (r()-.5)*n;
function logoPoint(r,i){const p=line(tracks[i%2],r());return [(p[0]-32)/15+vary(r,.27),(32-p[1])/15+vary(r,.34),vary(r,.38)];}
function sphere(r,radius){const u=r()*2-1,a=r()*TAU,s=Math.sqrt(1-u*u);return [radius*s*Math.cos(a),radius*u,radius*s*Math.sin(a)];}
function chamber(r,i){if(i%5===0)return sphere(r,.55+vary(r,.16));const a=1.22,axis=i%3,s=r()<.5?-a:a,t=r()<.5?-a:a;const p=[s,t,vary(r,a*2)];if(i%4===0){p[1]=vary(r,a*2);p[2]=vary(r,a*2);}else{p[0]+=vary(r,.08);p[1]+=vary(r,.08);p[2]+=vary(r,.06);}return axis===0?p:axis===1?[p[2],p[0],p[1]]:[p[1],p[2],p[0]];}
const bubble=[[-.85,-.35],[-.85,.45],[.8,.45],[.8,-.35],[.15,-.35],[-.3,-.68],[-.3,-.35],[-.85,-.35]];
function conversation(r,i){if(i%11===0){const t=r()*2-1;return [t*.7,Math.sin(t*5)*.18,t*.65];}const side=i%2?1:-1;let p;if(i%4===0)p=[vary(r,1.5),vary(r,.68)];else p=line(bubble,r());return [p[0]+side*.43+vary(r,.075),p[1]+side*.54+vary(r,.075),side*.64+vary(r,.23)];}
function replay(r,i){if(i%3===0){const p=line(check,r());return [p[0]+vary(r,.21),p[1]+vary(r,.21),vary(r,.24)];}const a=r()*TAU,b=r()*TAU;const radius=1.22+.16*Math.cos(b);return [radius*Math.cos(a),radius*Math.sin(a),.16*Math.sin(b)];}
export function createTargets(count=8000){if(!Number.isInteger(count)||count<1||count>24000)throw new RangeError('Invalid point count');return [logoPoint,chamber,conversation,replay].map((fn,k)=>{const a=new Float32Array(count*3);const r=random(20261213+k*239);for(let i=0;i<count;i++)a.set(fn(r,i),i*3);return a;});}
