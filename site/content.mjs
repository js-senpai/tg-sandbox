export const repo='https://github.com/js-senpai/tg-sandbox';
const source=repo+'/blob/feat/blue-studio-m0/';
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
{path:'/',title:'TG Sandbox — Local Telegram Bot API testing',description:'A source-only local Telegram Bot API emulator for Python, Node.js, CI and AI agents. Simulate chats, Mini Apps, Business and virtual payments.',body:`
<section class="hero landing-hero"><div class="hero-copy"><p class="eyebrow">01 / LOCAL BOT DEVELOPMENT</p><span class="tag">Pre-alpha · Source available</span><h1>Test your bot.<br><em>Control the environment.</em></h1><p class="lede">A local, stateful Telegram Bot API emulator for developers and AI agents. Build reproducible test conversations without a real Telegram account or production token.</p><div class="actions"><a class="button primary" href="/docs/">Start from source <span aria-hidden="true">→</span></a><a class="button" href="${repo}">Explore GitHub</a></div><p class="fine hero-note">SDK packages and the emulator are not yet released. Development branch only.</p></div>
<figure class="system-diagram" aria-labelledby="diagram-caption"><div class="diagram-head"><span> SIGNAL CHAMBER / SYSTEM MAP</span><span>LOCAL ONLY</span></div><div class="diagram-clients"><div class="diagram-node"><span>01 / CLIENT</span><strong>Your bot</strong><small>Node.js · Python</small></div><div class="diagram-node"><span>02 / CONTROL</span><strong>Test tools</strong><small>Studio · SDK · MCP</small></div></div><div class="diagram-connector"><span>Bot API</span><span>Control API</span></div><div class="diagram-core"><img src="/assets/logo.svg" width="56" height="56" alt=""><div><span>ISOLATED RUNTIME</span><strong>One Go process</strong><small>IPv4 loopback · Synthetic credentials</small></div></div><div class="diagram-connector bottom"><span>State &amp; events</span></div><div class="diagram-state"><span>Chats</span><span>Scenarios</span><span>Snapshots</span><span>Virtual time</span></div><figcaption id="diagram-caption">Architecture illustration — not a screenshot or live test result.</figcaption></figure></section>
<div class="bar proof-strip"><span>GO RUNTIME</span><span>NODE.JS + PYTHON</span><span>HTTP BOT API</span><span>LOCAL STDIO MCP</span></div>
<section class="section capability-section"><div class="section-head"><div><p class="eyebrow">02 / THE WORKSPACE</p><h2>One environment.<br>Seven ways to test.</h2></div><p>Control local fixtures, observe actual bot responses and explore the edge cases that matter to your application.</p></div><div class="capability-grid">${capabilities.map(([n,title,desc])=>'<article class="capability"><span class="cap-number">'+n+'</span><h3>'+title+'</h3><p>'+desc+'</p></article>').join('')}<article class="capability boundary"><span class="cap-number">LOCAL</span><h3>Nothing goes to Telegram.</h3><p>No production fallback. Explicit local destination authorization and bounded synthetic state.</p><a href="/docs/#limits">Read the limits →</a></article></div></section>
<section class="section workflow-section"><p class="eyebrow">03 / DEVELOPMENT FLOW</p><h2>From command to assertion.</h2><div class="workflow-grid"><article><span>01</span><h3>Start</h3><p>Build the Go binary and launch a local sandbox.</p></article><article><span>02</span><h3>Connect</h3><p>Point your supported framework at its local API root.</p></article><article><span>03</span><h3>Simulate</h3><p>Inject user events with Studio, SDK or MCP.</p></article><article><span>04</span><h3>Verify</h3><p>Inspect real replies and test repeatable scenarios.</p></article></div><div class="code-callout"><div><p class="eyebrow">SOURCE CHECKOUT</p><h3>Run the local Studio</h3><p>Go 1.27.5+. Use the printed local URL and synthetic control key.</p><a href="/docs/#quickstart">Read the quickstart →</a></div><pre><code>go run ./cmd/sandbox</code></pre></div></section>
<section class="section compatibility-section"><div class="section-head"><div><p class="eyebrow">04 / EXECUTABLE EVIDENCE</p><h2>Real frameworks.<br>Explicit coverage.</h2></div><p>Four pinned framework versions have passed selected native polling, command and keyboard scenarios on Linux. This is not a full API compatibility claim.</p></div><div class="table-wrap"><table><thead><tr><th scope="col">Framework</th><th scope="col">Version</th><th scope="col">Ecosystem</th><th scope="col">Evidence</th></tr></thead><tbody>${versionRows}</tbody></table></div><p><a href="/compatibility/">See scope, versions and CI evidence →</a></p></section>
<section class="closing"><p class="eyebrow">05 / OPEN DEVELOPMENT</p><h2>Build with evidence, not assumptions.</h2><p>Follow implementation progress, read the source and check the known limits before integrating.</p><div class="actions"><a class="button primary" href="/docs/">Developer documentation</a><a class="button" href="/roadmap/">Delivery roadmap</a></div></section>`},
{path:'/docs/',title:'Developer documentation — TG Sandbox',description:'Source checkout quickstart, local runtime, SDKs, Studio, MCP and supported testing boundaries.',body:`<article class="doc"><p class="eyebrow">Documentation / 01</p><h1>Developer documentation</h1><p class="lede">TG Sandbox is a pre-alpha, source-only testing environment. No public runtime or SDK release is available.</p><nav class="doc-toc" aria-label="On this page"><a href="#quickstart">Quickstart</a><a href="#architecture">Architecture</a><a href="#automation">Automation</a><a href="#limits">Limits</a></nav><h2 id="quickstart">Run from source</h2><p>Use a checkout of the development branch, Go 1.27.5 or a newer supported security-patched release, and the project root as your working directory.</p><pre><code>git clone --branch feat/blue-studio-m0 https://github.com/js-senpai/tg-sandbox.git
cd tg-sandbox
go run ./cmd/sandbox</code></pre><p>Open the printed Studio URL and enter the local control key. Select a virtual account, send a message and connect your bot to the printed synthetic API endpoint. Studio shows actual stored responses; it does not fabricate a bot reply.</p><p>See the <a href="${source}docs/LOCAL-DEVELOPMENT.md">local development guide</a> and <a href="${source}docs/SDK.md">native SDK guide</a>. Node.js 22+ and Python 3.10+ are the documented development SDK requirements. Do not install unpublished packages from a public registry.</p><h2 id="architecture">Architecture</h2><p>One Go executable implements the stateful HTTP Bot API subset and authenticated versioned Control API. SDKs manage native process lifecycle and adapters. Studio is embedded plain HTML, CSS and JavaScript. The public site is static and has no live Control API.</p><p>Runtime state is ephemeral by default; SQLite is optional. A single local runtime can host multiple bot partitions and explicitly linked synthetic identities. Keep local credentials private; do not commit test databases.</p><h2 id="automation">Test workflows</h2><ul><li>Use Studio for accounts, conversations, group settings, scenarios, snapshots, faults, API metadata and bot profiles.</li><li>Use the native SDK to run the bot and inspect actual replies.</li><li>Use the experimental local stdio MCP adapter to inspect and operate supported fixtures; read-only mode is available.</li><li>Use the isolated SDK Chromium runner for actual Mini App execution. Studio provides a test console rather than loading app pages.</li><li>Use virtual Business and Stars controls to exercise supported behavior, not real accounts or payments.</li></ul><p><a href="${source}docs/MCP.md">MCP setup and tool limits</a> · <a href="${source}docs/MINI-APP-STUDIO.md">Mini App console</a></p><h2 id="limits">Supported boundaries</h2><p>Only the implemented Bot API subset is supported. Full Telegram client behavior, MTProto, production Telegram fallback, real money and broad framework-version compatibility are not provided. Local webhook and Mini App destinations require explicit authorization. Snapshots are in-memory checkpoints with fixed bot topology; stop external clients before restore. API Inspector stores bounded metadata, not request bodies or secrets.</p><p>Review <a href="/compatibility/">verified framework coverage</a>, <a href="${source}docs/STATUS.md">current engineering status</a> and <a href="${source}docs/ARCHITECTURE.md">architecture notes</a>. Consult the <a href="https://core.telegram.org/bots/api">official Bot API reference</a> for upstream behavior.</p></article>`},
{path:'/compatibility/',title:'Verified framework compatibility — TG Sandbox',description:'Pinned real-framework test evidence for Telegraf, grammY, aiogram and python-telegram-bot, plus unsupported integration boundaries.',body:`<article class="doc"><p class="eyebrow">Documentation / 02</p><h1>Framework compatibility</h1><p class="lede">Versioned executable evidence, not a blanket compatibility guarantee.</p><h2>Verified source-only slice</h2><p>Node.js 22 and Python 3.12 on Linux. Native polling, command dispatch, inline callbacks, text reply/edit/delete and reply keyboard interaction were exercised with actual framework handlers.</p><div class="table-wrap"><table><thead><tr><th scope="col">Framework</th><th scope="col">Tested version</th><th scope="col">Ecosystem</th><th scope="col">Status</th></tr></thead><tbody>${versionRows}</tbody></table></div><p><a href="${repo}/actions/runs/49112495805">Verified upgraded framework CI</a> · <a href="${repo}/actions/runs/48975084736">Initial framework CI</a> · <a href="${repo}/actions/runs/48978234192">Message lifecycle CI</a> · <a href="${repo}/actions/runs/49103118414">Workspace redesign framework regression</a></p><h2>Other targets</h2><p>node-telegram-bot-api, NestJS / Telegraf module integration, GramIO and pyTelegramBotAPI remain unverified as independent integrations. Configurable API roots alone do not establish compatibility. Framework coverage outside Linux and broader version ranges is unverified.</p><h2>MTProto is separate</h2><p>GramJS, Telethon, Pyrogram and TDLib use MTProto rather than the HTTP Bot API. They are not supported adapters.</p><p><a href="${source}docs/COMPATIBILITY.md">Full coverage and test strategy</a>.</p></article>`},
{path:'/roadmap/',title:'Development roadmap — TG Sandbox',description:'Implemented development milestones and remaining design, documentation, security and release gates.',body:`<article class="doc"><p class="eyebrow">Documentation / 03</p><h1>Development roadmap</h1><p class="lede">Core testing surfaces are implemented on the development branch. Release remains gated by verification.</p><h2>Implemented in development</h2><ul><li>Local Go runtime, scoped synthetic accounts, chats, supported media and webhooks.</li><li>Native Node.js and Python SDKs; selected framework integration tests.</li><li>Scenarios, snapshots, faults, bounded request inspector and experimental MCP tools.</li><li>Business, Mini App console and virtual Stars fixtures.</li><li>Shared brand and responsive seven-workspace Studio.</li></ul><h2>Remaining release gates</h2><ol><li>Visual review of real Studio and landing screenshots.</li><li>Public documentation, SEO and LLM-readable content.</li><li>Static Cloudflare Pages deployment preparation.</li><li>Security, license, brand and release regression review.</li><li>Owner-approved release and deployment; no published package or production launch implied.</li></ol><p><a href="${source}docs/ROADMAP.md">Engineering roadmap</a> · <a href="${source}docs/STATUS.md">Implementation status and CI evidence</a></p></article>`}
];

export function knowledge(origin=''){
 const url=path=>origin+path;
 return [
  '# TG Sandbox — developer knowledge',
  '',
  '> Independent pre-alpha, source-only local Telegram Bot API testing environment. Runtime and SDK packages are not released. Not affiliated with Telegram.',
  '',
  '## What it does',
  '',
  'One Go runtime with a bounded HTTP Bot API subset and authenticated versioned Control API. Embedded HTML/CSS/JavaScript Studio, Node.js and Python SDKs, experimental local stdio MCP adapter. Synthetic users, bots and credentials. Loopback only by default, no production Telegram fallback. Optional SQLite persistence; ephemeral by default.',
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
  'Development checkout; Go 1.27.5 or a newer supported security-patched release. No public installation command or published release is available.',
  '',
  '```sh',
  'git clone --branch feat/blue-studio-m0 https://github.com/js-senpai/tg-sandbox.git',
  'cd tg-sandbox',
  'go run ./cmd/sandbox',
  '```',
  '',
  'Open the printed local Studio URL and enter the synthetic control key. Point the bot framework at the printed local API root. SDK development requires Node.js 22+ or Python 3.10+.',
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
  'Development only. Visual, security, brand/license and release review remain gates. No deployment, package availability, or search/AI citation guarantee is implied.',
  ''
 ].join('\n');
}
