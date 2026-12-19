import {docsPages} from './docs.mjs';
import {readFileSync} from 'node:fs';
export const repo='https://github.com/js-senpai/tg-sandbox';
const source=repo+'/blob/main/';
export const capabilities=[
 ['01','Conversations','Create virtual bots and users. Test private conversations, shared groups, channels and supported interactive keyboards.'],
 ['02','Scenario & Snapshot automation','Build repeatable scenarios, check expected replies and restore a fixed-topology environment.'],
 ['03','API Inspector & Fault injection','Inspect request metadata, simulate HTTP failures, rate limits and delays without retaining raw payloads.'],
 ['04','Bot setup','Manage localized names, descriptions and command menus.'],
 ['05','Business','Exercise synthetic connections, supported rights, customer messages and the virtual reply window.'],
 ['06','Mini Apps','Generate signed local launch fixtures, test CloudStorage and sendData, or run apps in isolated Chromium via the SDK.'],
 ['07','Stars','Simulate XTR balances, checkout, subscription renewal and payment time. No real money.'],
];
export const verified=[['Telegraf','4.16.3','Node.js'],['grammY','1.35.0','Node.js'],['aiogram','3.34.0','Python'],['python-telegram-bot','22.4','Python']];
const versionRows=verified.map(([name,version,ecosystem])=>'<tr><th scope="row">'+name+'</th><td><code>'+version+'</code></td><td>'+ecosystem+'</td><td>Tested slice</td></tr>').join('');
export const pages=[
{path:'/',title:'TG Sandbox — Local Telegram Bot API testing',description:'Standalone Node.js and Python engines for local Telegram Bot API testing. See registry installation and development guides.',body:readFileSync(new URL('./landing.html',import.meta.url),'utf8')},
...docsPages,
{path:'/compatibility/',title:'Verified framework compatibility — TG Sandbox',description:'Pinned real-framework test evidence for Telegraf, grammY, aiogram and python-telegram-bot, plus unsupported integration boundaries.',body:`<article class="doc"><p class="eyebrow">Documentation / 02</p><h1>Framework compatibility</h1><p class="lede">Versioned executable evidence, not a blanket compatibility guarantee.</p><h2>Verified standalone engine slice</h2><p>Node.js 22 and Python 3.12 on Linux. Native polling, command dispatch, inline callbacks, text reply/edit/delete and reply keyboard interaction were exercised with actual framework handlers against standalone engines. These framework fixtures were verified on Linux. Framework behavior on other platforms remains unverified.</p><div class="table-wrap"><table><thead><tr><th scope="col">Framework</th><th scope="col">Tested version</th><th scope="col">Ecosystem</th><th scope="col">Status</th></tr></thead><tbody>${versionRows}</tbody></table></div><p><a href="${repo}/actions/runs/49112495805">Verified upgraded framework CI</a> · <a href="${repo}/actions/runs/48975084736">Initial framework CI</a> · <a href="${repo}/actions/runs/48978234192">Message lifecycle CI</a> · <a href="${repo}/actions/runs/49103118414">Workspace redesign framework regression</a></p><p>An independent audit of published package 0.2.1 separately reports tests on Debian with Telegraf 4.16.3, grammY 1.48.0, aiogram 3.34.0 and python-telegram-bot 22.8. Those versions are external audit results, not the pinned project CI matrix above or a general support claim.</p><h2>Other targets</h2><p>node-telegram-bot-api, NestJS / Telegraf module integration, GramIO and pyTelegramBotAPI remain unverified as independent integrations. Configurable API roots alone do not establish compatibility. Framework coverage outside Linux and broader version ranges is unverified.</p><h2>MTProto is separate</h2><p>GramJS, Telethon, Pyrogram and TDLib use MTProto rather than the HTTP Bot API. They are not supported adapters.</p><p><a href="${source}docs/COMPATIBILITY.md">Full coverage and test strategy</a>.</p></article>`},
{path:'/roadmap/',title:'Development roadmap — TG Sandbox',description:'Standalone engine development status, verified integration slices and remaining release gates.',body:`<article class="doc"><p class="eyebrow">Documentation / 03</p><h1>Development roadmap</h1><p class="lede">Standalone Node.js and Python engines share a local HTTP contract.</p><h2>Implemented in development</h2><ul><li>Independent Node.js and Python engines with a shared HTTP contract.</li><li>Local SDKs, synthetic accounts, chats, supported media and webhooks.</li><li>Scenarios, snapshots, faults, bounded request inspector and experimental MCP tools.</li><li>Business, Mini App console and virtual Stars fixtures.</li><li>Responsive seven-workspace Studio and Relay public design.</li></ul><h2>Historical source RC1</h2><p><a href="https://github.com/js-senpai/tg-sandbox/releases/tag/v0.1.0-rc.1">v0.1.0-rc.1</a> and its npm and PyPI source wrappers remain available. That historical release uses the Go runtime. It is separate from the current standalone engines.</p><h2>Current package status</h2><p>Node.js and Python have separate SDK packages. Version 0.2.3 is published on npm and PyPI. See the installation guides. The local Node.js and Python suites passed. Shared behavior fixtures passed 49/49 scenarios and method validation passed 47/47 checks; selected Telegraf, grammY, aiogram and python-telegram-bot fixtures also passed.</p><h2>Database compatibility</h2><p>The standalone engines use a new database format. Go databases are not migrated; retain the matching historical Go release for legacy data.</p><h2>Open release gates</h2><ol><li>Verify future releases from npm and PyPI with the release workflow.</li></ol><p><a href="/docs/development/">Development setup</a> · <a href="${source}docs/ROADMAP.md">Engineering roadmap</a> · <a href="${source}docs/STATUS.md">Implementation status and CI evidence</a></p></article>`}
];

export function knowledge(origin=''){
 const url=path=>origin+path;
 return [
  '# TG Sandbox — developer knowledge',
  '',
  '> Standalone Node.js and Python engines for local Telegram Bot API testing. See registry installation and development guides. Historical v0.1.0-rc.1 remains available for the Go runtime. Not affiliated with Telegram.',
  '',
  '## What it does',
  '',
  'The current development checkout provides standalone Node.js and Python engines with a shared HTTP Bot API and authenticated Control API. Each includes Studio and a local stdio MCP adapter. Synthetic users, bots and credentials stay local. SQLite persistence is optional. Historical v0.1.0-rc.1 packages use the Go runtime.',
  '',
  ...capabilities.map(([,title,desc])=>'- '+title+': '+desc),
  '',
  '## Verified framework slice',
  '',
  'Selected native polling, command dispatch, inline callbacks, text message lifecycle and reply keyboard scenarios on Linux (Node.js 22, Python 3.12). Not full compatibility or support for all versions.',
  ...verified.map(([name,version,ecosystem])=>'- '+name+' '+version+' ('+ecosystem+')'),
  '',
  '- [Versioned evidence]('+url('/compatibility/')+')',
  '- [Initial framework CI]('+repo+'/actions/runs/48975084736)',
  '- [Message lifecycle CI]('+repo+'/actions/runs/48978234192)',
  '',
  '## SDK quickstart',
  '',
  'Install the published version 0.2.3 from the registry. Node.js requires 22.13+; Python requires 3.10+.',
  '',
  '```sh',
  'npm install tg-sandbox@0.2.3',
  '# or',
  'python -m pip install tg-sandbox==0.2.3',
  '```',
  '',
  'The SDK starts and stops the local engine. Node.js owns a child process; Python runs the engine in its own process. Use synthetic credentials and the loopback endpoint it provides. Historical Go runtime instructions are in the v0.1.0-rc.1 release.',
  '',
  '## Native engine development',
  '',
  'Standalone Node.js and Python engines share a local HTTP contract. Local suites, 49/49 shared behavior scenarios and 47/47 method validation checks passed. Linux runtime suites and Windows smoke checks passed in the main CI run: https://github.com/js-senpai/tg-sandbox/actions/runs/50341538662. Version 0.2.3 registry descriptions and clean installations are verified in the protected-main release workflow: https://github.com/js-senpai/tg-sandbox/actions/workflows/publish-engines.yml See [source setup]('+url('/docs/development/')+'). Go databases are not migrated.',
  '',
  '## Registry releases',
  '',
  'Historical source wrappers for npm (0.1.0-rc.1) and PyPI (0.1.0rc1) use the Go runtime. Their registry and Linux smoke checks apply to that historical release only. Standalone SDK version 0.2.3 is published on npm and PyPI.',
  '- [npm](https://www.npmjs.com/package/tg-sandbox)',
  '- [PyPI](https://pypi.org/project/tg-sandbox/)',
  '- [Package release status]('+url('/docs/')+'#registry-release)',
  '- [Release workflow](https://github.com/js-senpai/tg-sandbox/actions/runs/50045462654)',
  '- [PyPI RC1](https://pypi.org/project/tg-sandbox/0.1.0rc1/)',
  '- [Maintainer publishing guide](https://github.com/js-senpai/tg-sandbox/blob/main/docs/REGISTRY-PUBLISHING.md)',
  '',
  '## Limits and safety',
  '',
  '- No MTProto or full Telegram client emulation. GramJS, Telethon, Pyrogram and TDLib adapters are not supported.',
  '- No real money, production credentials, account access, or implicit Telegram network requests.',
  '- Explicit local destination authorization for webhooks and Mini Apps; actual Mini App execution uses the isolated SDK Chromium runner.',
  '- Snapshots are in-memory and fixed-topology; stop external clients before restoring.',
  '- API Inspector stores bounded metadata, not request bodies, secrets or files.',
  '- The public site is static; it does not connect to the local runtime. Individual framework versions and methods not covered by tests remain unverified.',
  '',
  '## Documentation and primary sources',
  '',
  ...pages.map(page=>'- ['+page.title+']('+url(page.path)+'): '+page.description),
  ...[['Local development','LOCAL-DEVELOPMENT.md'],['SDK','SDK.md'],['MCP','MCP.md'],['Mini App console','MINI-APP-STUDIO.md'],['Compatibility','COMPATIBILITY.md'],['Current engineering status','STATUS.md'],['Architecture','ARCHITECTURE.md'],['Roadmap','ROADMAP.md']].map(([label,file])=>'- ['+label+']('+source+'docs/'+file+')'),
  '- [Source repository]('+repo+')',
  '- [Upstream Bot API reference](https://core.telegram.org/bots/api)',
  '',
  '## Release status',
  '',
  'Check npm and PyPI for available standalone SDK versions. Historical RC1: https://github.com/js-senpai/tg-sandbox/releases/tag/v0.1.0-rc.1. Search/AI citation is not guaranteed.',
  ''
 ].join('\n');
}
