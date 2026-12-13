// Static product storytelling. These panels describe proposed behavior, not a runtime.
export function renderStudioTour(){
  return `<section class="section product-tour" id="studio-tour">
  <div class="section-head"><p class="eyebrow">PRODUCT TOUR / PROPOSED STUDIO</p><h2>A workspace for every test.</h2><p class="lede">Explore how conversations, events and account permissions could come together in a single local testing workspace.</p></div>
  <div class="studio-shell">
    <div class="studio-top"><span class="studio-brand"><img src="/assets/logo.svg" width="28" height="28" alt=""> Sandbox Studio concept</span><span class="studio-label">SYNTHETIC DATA · MOCKUP</span></div>
    <div class="studio-layout">
      <div class="studio-index"><p class="eyebrow">WORKSPACE / 01</p><strong>Order assistant</strong><p class="fine">Example environment</p><nav aria-label="Studio concept sections"><a href="#studio-chat">01 / Conversations</a><a href="#studio-inspector">02 / Event inspector</a><a href="#studio-business">03 / Business rights</a></nav><p class="studio-local"><span aria-hidden="true"></span> Proposed local boundary</p></div>
      <div class="studio-main">
        <details id="studio-chat" open><summary><span>01</span><strong>Conversations</strong><small>Virtual user journey</small></summary><div class="studio-detail"><div class="studio-conversation"><p class="eyebrow">ORDER FLOW / FIXTURE</p><div class="studio-message outgoing">Where is my order?</div><div class="studio-message">Your example order is ready.</div><div class="studio-message action-message">View order details <span aria-hidden="true">↗</span></div><div class="studio-message outgoing">View order details</div><div class="studio-message">Example order #1042 · Ready</div></div><div class="studio-side"><p class="eyebrow">EXPECTED STATE</p><dl><dt>Fixture</dt><dd>order-ready</dd><dt>Input</dt><dd>Callback selection</dd><dt>Assertion</dt><dd>Order status reply</dd></dl><p class="fine">Illustrative messages, not a connected bot.</p></div></div></details>
        <details id="studio-inspector"><summary><span>02</span><strong>Event inspector</strong><small>Observable behavior</small></summary><div class="studio-detail"><div class="studio-trace"><p class="eyebrow">EXAMPLE EVENT SEQUENCE</p><ol><li><span>01</span><code>message</code><small>Virtual user input</small></li><li><span>02</span><code>callback_query</code><small>Fixture selection</small></li><li><span>03</span><code>sendMessage</code><small>Expected Bot API method</small></li></ol></div><div class="studio-side"><p class="eyebrow">INSPECTION GOALS</p><p>Compare an observed update and response with the expected fixture. Planned inspection should expose method failures rather than hide them.</p></div></div></details>
        <details id="studio-business"><summary><span>03</span><strong>Business rights</strong><small>Permission boundaries</small></summary><div class="studio-detail"><div class="studio-rights"><p class="eyebrow">HYPOTHETICAL FIXTURE</p><dl><div><dt>Connection state</dt><dd>Enabled</dd></div><div><dt>Chat scope</dt><dd>Selected chat</dd></div><div><dt>Reply permission</dt><dd>Restricted</dd></div></dl></div><div class="studio-side"><p class="eyebrow">EXPECTED OUTCOME</p><p>A restricted action should be rejected explicitly. Future tests will need to verify connection state, rights and reply-window boundaries.</p></div></div></details>
      </div>
    </div>
    <p class="studio-footer">Interactive illustration of the proposed Studio. No live runtime, account, or API connection.</p>
  </div>
</section>`;
}

export function renderIntegrations(){
  return `<section class="section integrations" id="integrations">
  <div class="section-head"><p class="eyebrow">DEVELOPER EXPERIENCE / INTEGRATION PLAN</p><h2>Keep the code you already wrote.</h2><p class="lede">The proposed integration changes where a Bot API client sends requests, not the application’s business logic. Python and Node.js are intended to share one local runtime.</p></div>
  <div class="integration-grid">
    <article class="integration-card"><div class="integration-top"><strong>Python</strong><span>PLANNED</span></div><h3>Test the handler, not the network.</h3><p>Configure the existing client to use a synthetic token and local endpoint. Keep application handlers in place.</p><div class="concept-code"><div class="code-head">Conceptual configuration · not executable</div><pre><code><span class="code-comment"># Existing Python application</span>
<span class="code-key">client</span>       = existing bot framework
<span class="code-key">endpoint</span>     = local sandbox address
<span class="code-key">token</span>        = synthetic credential
<span class="code-key">test</span>         = arrange → act → assert</code></pre></div><p class="fine">Targets: aiogram, python-telegram-bot. Not verified support.</p></article>
    <article class="integration-card"><div class="integration-top"><strong>Node.js</strong><span>PLANNED</span></div><h3>Use the same test environment.</h3><p>Point a framework client at the same proposed Go runtime and verify the expected updates and replies.</p><div class="concept-code"><div class="code-head">Conceptual configuration · not executable</div><pre><code><span class="code-comment">// Existing Node.js application</span>
<span class="code-key">client</span>       = existing bot framework
<span class="code-key">apiRoot</span>      = local sandbox address
<span class="code-key">token</span>        = synthetic credential
<span class="code-key">test</span>         = arrange → act → assert</code></pre></div><p class="fine">Targets: Telegraf, grammY. Not verified support.</p></article>
  </div><p class="fine integration-note">No released SDK syntax or installation commands are shown. Package names and actual APIs remain subject to implementation and verification.</p><a href="/compatibility/">See the framework compatibility targets ↗</a>
</section>`;
}

export function renderAgentLoop(){
  return `<section class="section agent-loop" id="agent-loop">
  <div class="section-head"><p class="eyebrow">AI WORKFLOWS / PLANNED MCP</p><h2>Give agents a feedback loop, not a production token.</h2><p class="lede">The planned Model Context Protocol integration would expose bounded sandbox operations, synthetic fixtures and observable results to coding agents.</p></div>
  <figure class="agent-scene"><div class="agent-scene-head"><span class="eyebrow">ILLUSTRATED CONTROL FLOW</span><span class="studio-label">PROPOSED</span></div>
  <div class="agent-nodes"><div class="agent-node"><small>01 / INTENT</small><strong>Coding agent</strong><p>Describe a test case</p></div><div class="agent-node"><small>02 / CONTROL</small><strong>MCP interface</strong><p>Bounded test operations</p></div><div class="agent-node"><small>03 / STATE</small><strong>Local runtime</strong><p>Apply a synthetic fixture</p></div><div class="agent-node"><small>04 / FEEDBACK</small><strong>Assertion</strong><p>Inspect expected behavior</p></div></div>
  <div class="agent-wire" aria-hidden="true"><div class="agent-pulse"></div></div>
  <div class="agent-return"><span aria-hidden="true">↶</span><p><strong>Repeat with evidence.</strong> The intended agent workflow can revise the application or scenario using observable feedback.</p></div>
  <figcaption>Illustrative architecture. No MCP calls are executed and no agent is connected to this page.</figcaption></figure>
  <div class="agent-benefits"><article><h3>Bounded access</h3><p>Proposed authenticated local control operations, not production access.</p></article><article><h3>Repeatable inputs</h3><p>Planned fixtures, controlled state and deterministic replay.</p></article><article><h3>Explicit outcomes</h3><p>Future assertions should distinguish observed behavior from expectations.</p></article></div>
</section>`;
}

export function renderFaq(){
  return `<section class="section faq" id="faq"><div class="section-head"><p class="eyebrow">QUESTIONS / PROJECT STATUS</p><h2>What to know before you build.</h2></div><div class="faq-list">
  <details><summary>Can I install TG Sandbox today?</summary><p>No. The project is pre-alpha; the public site and technical plans are available, but the runtime and SDK packages have not been released.</p></details>
  <details><summary>Is this an official Telegram product?</summary><p>No. TG Sandbox is an independent project, not affiliated with, endorsed by or sponsored by Telegram.</p></details>
  <details><summary>Will it require real bot tokens?</summary><p>The proposed local workflow uses synthetic credentials and no automatic fallback to the real Telegram API. The runtime is not yet available.</p></details>
  <details><summary>Does it support MTProto or every Bot API method?</summary><p>No verified compatibility is claimed. MTProto is a separate research area. Method and framework support will depend on versioned executable tests.</p></details>
  <details><summary>Are the interactive examples real tests?</summary><p>No. They are browser-only illustrations and synthetic demonstrations that communicate the intended product workflow without connecting to a bot, account or runtime.</p></details>
  </div></section>`;
}
