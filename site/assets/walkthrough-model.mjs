export const tourStages=Object.freeze(['connect','event','reply','verify']);
export function tourStageAt(progress){
 const p=Number.isFinite(progress)?Math.max(0,Math.min(1,progress)):0;
 return tourStages[Math.min(3,Math.floor(p*4))];
}
