// All essential narrative and controls are server-rendered.
export function renderExperience(){
  return `<section class="section experience" id="product-experience" aria-labelledby="experience-title">
  <div class="exp-heading"><div><p class="eyebrow">01 / PRODUCT EXPERIENCE</p><h2 id="experience-title">See the signal.<br><em>Control the outcome.</em></h2></div><p>Explore the intended workflow in a browser-only test laboratory. Send a synthetic event, trace its path, change a permission and inspect the example response.</p></div>
  <div class="exp-shell" id="exp-lab" data-stage="0">
    <div class="exp-top"><div><img src="/assets/logo.svg" width="32" height="32" alt=""><strong>Sandbox<span> / Experience</span></strong></div><span class="exp-mode"><i></i> Browser-only simulation</span></div>
    <div class="exp-controls"><div><label for="exp-scenario">SCENARIO / 01</label><select id="exp-scenario" disabled><option value="callback">Callback flow</option><option value="permission">Business rights</option><option value="retry">Delivery retry</option></select></div><label class="exp-toggle"><input id="exp-rights" type="checkbox" disabled><span>Allow business reply</span></label><div class="exp-actions"><button id="exp-run" type="button" disabled>Run scenario <span aria-hidden="true">↗</span></button><button id="exp-reset" type="button" disabled>Reset</button></div></div>
    <div class="exp-stage">
      <div class="exp-visual"><div class="exp-view-header"><span>EVENT TOPOLOGY</span><span>FIXTURE / SYNTHETIC</span></div>
        <svg class="exp-map" viewBox="0 0 600 360" role="img" aria-label="Signal map: a synthetic event travels from the virtual user through the sandbox fixture to the reply and expected outcome">
          <defs><pattern id="exp-grid" width="24" height="24" patternUnits="userSpaceOnUse"><path d="M24 0H0V24" fill="none" stroke="#213449" stroke-width=".6"/></pattern><linearGradient id="exp-plane" x1="0" x2="1" y1="0" y2="1"><stop stop-color="#234967"/><stop offset="1" stop-color="#101d32"/></linearGradient><filter id="exp-glow" x="-100%" y="-100%" width="300%" height="300%"><feGaussianBlur stdDeviation="4" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter></defs>
          <rect width="600" height="360" fill="url(#exp-grid)" opacity=".55"/>
          <path d="M300 40 482 130 482 230 300 320 118 230 118 130Z" fill="#0b1524" stroke="#405a76" stroke-dasharray="4 6"/>
          <path d="M300 66 452 142 300 218 148 142Z M148 142V218L300 294 452 218V142 M300 218V294" fill="none" stroke="#416484" stroke-width="1.2"/>
          <g class="exp-core"><path d="M300 98 400 148 300 198 200 148Z" fill="url(#exp-plane)" stroke="#70c8f3" stroke-width="1.5"/><path d="M200 148V190L300 240 400 190V148L300 198Z" fill="#162d48" stroke="#497fa7"/><path d="M300 198V240" stroke="#497fa7"/><path d="M300 114 370 149 300 184 230 149Z" fill="#101c30" stroke="#86b7e5"/><path d="M300 128 340 148 300 168 260 148Z" fill="#70e3dc" opacity=".22" stroke="#70e3dc"/><circle cx="300" cy="148" r="6" fill="#70e3dc" filter="url(#exp-glow)"/></g>
          <path class="exp-wire" d="M76 180H150L226 142M374 158L450 196H524M300 240V302H400" fill="none" stroke="#537b9c" stroke-width="2"/>
          <path class="exp-signal signal-one" d="M76 180H150L226 142" fill="none" stroke="#70e3dc" stroke-width="3"/>
          <path class="exp-signal signal-two" d="M374 158L450 196H524" fill="none" stroke="#8ac4ff" stroke-width="3"/>
          <path class="exp-signal signal-three" d="M300 240V302H400" fill="none" stroke="#70e3dc" stroke-width="3"/>
          <g fill="#101c30" stroke="#7599be" stroke-width="1.5"><rect x="32" y="158" width="44" height="44" rx="5"/><rect x="524" y="174" width="44" height="44" rx="5"/><rect x="400" y="280" width="44" height="44" rx="5"/></g>
          <g fill="none" stroke="#e0efff" stroke-width="2"><circle cx="54" cy="174" r="5"/><path d="M44 190Q54 179 64 190M536 187H556V201H542L536 206ZM412 302L419 309 433 295"/></g>
          <g fill="#b6cce2" font-size="10" font-family="monospace"><text x="32" y="145">INPUT</text><text x="524" y="162">REPLY</text><text x="400" y="271">ASSERT</text><text x="300" y="257" text-anchor="middle">FIXTURE CORE</text></g>
        </svg>
        <ol class="exp-phases" aria-label="Simulation stages"><li data-phase="1">01 <span>Input</span></li><li data-phase="2">02 <span>Fixture</span></li><li data-phase="3">03 <span>Reply</span></li><li data-phase="4">04 <span>Assert</span></li></ol>
      </div>
      <div class="exp-inspector"><div class="exp-view-header"><span>EVENT INSPECTOR</span><span id="exp-count">00 / 04</span></div><div class="exp-message"><span>VIRTUAL USER</span><p id="exp-input">View my order</p></div><ol id="exp-trace" class="exp-trace" aria-label="Example event log"><li class="exp-placeholder">Run a scenario to populate the synthetic trace.</li></ol><div class="exp-message exp-reply"><span>EXAMPLE RESPONSE</span><p id="exp-reply">Awaiting scenario</p></div></div>
    </div>
    <div class="exp-bottom"><div id="exp-result" role="status" aria-live="polite"><span class="exp-result-icon" aria-hidden="true">◈</span><div><small>EXPECTED OUTCOME</small><strong id="exp-outcome">Ready to explore</strong><p id="exp-summary">Select a fixture and run the demonstration.</p></div></div><div class="exp-boundary">NO REAL TOKENS<br>NO EXTERNAL REQUESTS<br>NO REAL TEST RESULTS</div></div>
    <noscript><p class="exp-noscript">The demonstration controls need JavaScript. The intended flow is input → fixture evaluation → example response → expected outcome. Callback, restricted business reply and transient retry are illustrative cases.</p></noscript>
  </div>
  <div class="exp-foot"><p>No real bot or API connection. Synthetic browser-only demonstration; the source preview runs separately on your machine.</p><a href="/#studio-tour">Explore the proposed Studio ↗</a></div>
</section>`;
}
