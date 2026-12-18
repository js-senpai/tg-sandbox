import assert from 'node:assert/strict';
import {readFileSync, readdirSync} from 'node:fs';
import test from 'node:test';

const read = name => readFileSync(new URL('../.github/workflows/' + name, import.meta.url), 'utf8');
const trigger = source => source.match(/^on:\n([\s\S]*?)(?=^permissions:)/m)?.[1] ?? '';

test('active workflows use standalone engines', () => {
  const workflows = readdirSync(new URL('../.github/workflows/', import.meta.url));
  for (const name of workflows.filter(name => /\.ya?ml$/.test(name))) {
    assert.doesNotMatch(read(name), /actions\/setup-go|\bgo (build|test|install|mod)\b|go-version-file:/, name);
  }
  assert.match(read('engines.yml'), /compare-native-engines\.py/);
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
