import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import test from 'node:test';

const read = name => readFileSync(new URL('../.github/workflows/' + name, import.meta.url), 'utf8');
const trigger = source => source.match(/^on:\n([\s\S]*?)(?=^permissions:)/m)?.[1] ?? '';

test('historical wrapper checks are manual and use an immutable source', () => {
  for (const name of ['packaging.yml', 'registry-preflight.yml', 'sdk.yml', 'compatibility.yml', 'mcp.yml', 'mini-app-browser.yml']) {
    const source = read(name);
    assert.match(trigger(source), /^  workflow_dispatch:\s*$/m, name);
    assert.doesNotMatch(trigger(source), /^  (push|pull_request):/m, name);
    assert.match(source, /ref: ba5be67d32229a47b8604a6488d320d77daca84b/, name);
  }
});

test('historical publishing rejects native commits and remains manually gated', () => {
  const source = read('publish.yml');
  assert.doesNotMatch(trigger(source), /^  (push|pull_request):/m);
  assert.match(source, /git merge-base --is-ancestor "\$GITHUB_SHA" ba5be67d32229a47b8604a6488d320d77daca84b/);
  assert.match(source, /github\.ref_protected/);
  assert.match(source, /id-token: write/);
});

test('native contracts reject skipped tests and publication is manual', () => {
  const engines = read('engines.yml');
  assert.match(engines, /not result\.skipped/);
  assert.match(engines, /TG_SANDBOX_ENGINE/);
  assert.match(engines, /TG_SANDBOX_MCP/);
  const publish = read('publish-engines.yml');
  assert.match(trigger(publish), /^  workflow_dispatch:/m);
  assert.doesNotMatch(trigger(publish), /^  (push|pull_request):/m);
  assert.match(publish, /github\.ref_protected/);
  assert.match(publish, /id-token: write/);
});
