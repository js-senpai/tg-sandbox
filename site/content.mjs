import {docsPages} from './docs.mjs';
import {readFileSync} from 'node:fs';
export const repo='https://github.com/js-senpai/tg-sandbox';
const source=repo+'/blob/v0.1.0-rc.1/';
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
{path:'/',title:'TG Sandbox — Local Telegram Bot API testing',description:'A source-only local Telegram Bot API emulator for Python, Node.js, CI and AI agents. Simulate chats, Mini Apps, Business and virtual payments.',body:readFileSync(new URL('./landing.html',import.meta.url),'utf8')},
...docsPages,
{path:'/compatibility/',title:'Verified framework compatibility — TG Sandbox',description:'Pinned real-framework test evidence for Telegraf, grammY, aiogram and python-telegram-bot, plus unsupported integration boundaries.',body:`<article class="doc"><p class="eyebrow">Documentation / 02</p><h1>Framework compatibility</h1><p class="lede">Versioned executable evidence, not a blanket compatibility guarantee.</p><h2>Verified source-only slice</h2><p>Node.js 22 and Python 3.12 on Linux. Native polling, command dispatch, inline callbacks, text reply/edit/delete and reply keyboard interaction were exercised with actual framework handlers.</p><div class="table-wrap"><table><thead><tr><th scope="col">Framework</th><th scope="col">Tested version</th><th scope="col">Ecosystem</th><th scope="col">Status</th></tr></thead><tbody>${versionRows}</tbody></table></div><p><a href="${repo}/actions/runs/49112495805">Verified upgraded framework CI</a> · <a href="${repo}/actions/runs/48975084736">Initial framework CI</a> · <a href="${repo}/actions/runs/48978234192">Message lifecycle CI</a> · <a href="${repo}/actions/runs/49103118414">Workspace redesign framework regression</a></p><h2>Other targets</h2><p>node-telegram-bot-api, NestJS / Telegraf module integration, GramIO and pyTelegramBotAPI remain unverified as independent integrations. Configurable API roots alone do not establish compatibility. Framework coverage outside Linux and broader version ranges is unverified.</p><h2>MTProto is separate</h2><p>GramJS, Telethon, Pyrogram and TDLib use MTProto rather than the HTTP Bot API. They are not supported adapters.</p><p><a href="${source}docs/COMPATIBILITY.md">Full coverage and test strategy</a>.</p></article>`},
{path:'/roadmap/',title:'Development roadmap — TG Sandbox',description:'Implemented development milestones and remaining design, documentation, security and release gates.',body:`<article class="doc"><p class="eyebrow">Documentation / 03</p><h1>Development roadmap</h1><p class="lede">Core testing surfaces are available in the public source-only release candidate. Native distribution remains gated by verification.</p><h2>Implemented in development</h2><ul><li>Local Go runtime, scoped synthetic accounts, chats, supported media and webhooks.</li><li>Native Node.js and Python SDKs; selected framework integration tests.</li><li>Scenarios, snapshots, faults, bounded request inspector and experimental MCP tools.</li><li>Business, Mini App console and virtual Stars fixtures.</li><li>Responsive seven-workspace Studio and Relay public design.</li></ul><h2>Public source preview</h2><p><a href="https://github.com/js-senpai/tg-sandbox/releases/tag/v0.1.0-rc.1">v0.1.0-rc.1</a> and the static website are public. No precompiled runtime binaries are distributed.</p><h2>Registry submission</h2><p>Both public RC1 downloads and clean Linux runtime tests verified in <a href="https://github.com/js-senpai/tg-sandbox/actions/runs/50051336121">the public registry verification run</a>. Both require an explicitly supplied local Go runtime. Both clean Linux installations and local runtime tests passed. <a href="/docs/#registry-release">Package release status</a>.</p><h2>Independent Node.js and Python engines</h2><p>The development checkout contains two independent engines. The first release requires all current Go features, shared contract tests and clean installation checks for both engines. <a href="/docs/development/">Read the source development guide</a>. Go databases are not migrated. Existing releases retain their documented behavior.</p><h2>Remaining distribution gates</h2><ol><li>Configure and verify npm Trusted Publishing for subsequent releases.</li><li>Resolve applicable native dependency obligations before distributing affected binaries.</li></ol><p><a href="${source}docs/ROADMAP.md">Engineering roadmap</a> · <a href="${source}docs/STATUS.md">Implementation status and CI evidence</a></p></article>`}
];

export function knowledge(origin=''){
 const url=path=>origin+path;
 return [
  '# TG Sandbox — developer knowledge',
  '',
  '> Independent source-only release candidate v0.1.0-rc.1 for local Telegram Bot API testing. Both RC1 registry downloads and clean Linux runtime tests passed. Native binaries are not released. Not affiliated with Telegram.',
  '',
  '## What it does',
  '',
  'The public RC1 uses a Go runtime. The development checkout provides independent Node.js and Python engines with a shared HTTP Bot API and authenticated Control API. Each includes Studio and a local stdio MCP adapter. Synthetic users, bots and credentials stay local. SQLite persistence is optional.',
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
  '## Source quickstart',
  '',
  'Source release checkout; Go 1.27.5 or a newer supported security-patched release. Build the runtime locally; both clean Linux installations and local runtime tests passed.',
  '',
  '```sh',
  'git clone --branch v0.1.0-rc.1 https://github.com/js-senpai/tg-sandbox.git',
  'cd tg-sandbox',
  'go run ./cmd/sandbox',
  '```',
  '',
  'Open the printed local Studio URL and enter the synthetic control key. Point the bot framework at the printed local API root. SDK development requires Node.js 22+ or Python 3.10+.',
  '',
  '## Native engine development',
  '',
  'Independent Node.js and Python engines are in development and unpublished. See [source setup]('+url('/docs/development/')+'). Go databases are not migrated.',
  '',
  '## Registry submission',
  '',
  'Source wrappers for npm (0.1.0-rc.1) and PyPI (0.1.0rc1) passed Linux, macOS and Windows preflight. Both require an explicit locally built Go runtime; no runtime binary is bundled or downloaded. Both RC1 registry downloads and clean Linux runtime tests passed. Native binaries are not released.',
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
  'Public source preview v0.1.0-rc.1: https://github.com/js-senpai/tg-sandbox/releases/tag/v0.1.0-rc.1. Native distribution remains gated by license obligations and platform verification. Search/AI citation is not guaranteed.',
  ''
 ].join('\n');
}
