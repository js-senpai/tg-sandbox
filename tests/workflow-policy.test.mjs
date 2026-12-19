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
  assert.match(publish, /release-all/);
  assert.match(publish, /fromJSON\(needs\.prepare\.outputs\.matrix\)/);
  assert.match(publish, /verified-engine-\$\{\{ matrix\.tag \}\}/);
  assert.match(publish, /npm publish \.\/\*\.tgz/);
  assert.match(publish, /tag-release:/);
  assert.match(publish, /verify-registries:/);
  assert.match(publish, /verified-engine-\$\{\{ needs\.prepare\.outputs\.python_tag \}\}/);
  assert.match(publish, /inputs\.mode == 'publish-npm'/);
});

test('routine CI avoids duplicate branch pushes and macOS runners', () => {
  for (const name of ['engines.yml', 'foundation.yml', 'dependency-audit.yml', 'codeql.yml']) {
    const workflow = read(name);
    assert.doesNotMatch(workflow, /macos-(?:latest|\d)/i, name);
    assert.match(workflow, /push:\n    branches: \[main\]/, name);
    assert.match(workflow, /concurrency:/, name);
    assert.match(workflow, /cancel-in-progress: true/, name);
  }
});
