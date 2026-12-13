export function clampProgress(value){return Number.isFinite(value)?Math.min(1,Math.max(0,value)):0;}
export function chapterAt(progress){const p=clampProgress(progress);return p<1/3?'arrange':p<2/3?'act':'assert';}
