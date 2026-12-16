import assert from 'node:assert/strict';
import {readFileSync,readdirSync} from 'node:fs';
const roles=["team-lead","senior-fullstack-developer","senior-ai-engineer","senior-seo-specialist","senior-qa-engineer","senior-marketing-specialist","senior-ui-ux-designer"];
for(const [dir,ext] of [['.codex/agents','.toml'],['.claude/agents','.md'],['.cursor/agents','.md'],['.agents/agents','.md']]){
 assert.deepEqual(readdirSync(dir).filter(x=>x.endsWith(ext)).sort(),roles.map(x=>x+ext).sort());
 for(const role of roles){const s=readFileSync(dir+'/'+role+ext,'utf8');assert.ok(s.includes('AGENTS.md')&&s.includes('docs/STATUS.md')&&s.includes('docs/agents/WORKFLOW.md'));}
}
console.log('Agent roster parity: 7 roles across 4 hosts');


for(const file of ['AGENTS.md','CLAUDE.md','.cursor/rules/project.mdc','.agents/rules/project.md','docs/agents/WORKFLOW.md']){const text=readFileSync(file,'utf8');assert.ok(text.includes('docs/HANDOFF.md')&&text.includes('docs/RELEASE-CHECKLIST.md'),file);}
for(const file of ['docs/HANDOFF.md','docs/RELEASE-CHECKLIST.md'])assert.ok(readFileSync(file,'utf8').length>100,file);
console.log('Canonical handoff and release checklist references verified');
