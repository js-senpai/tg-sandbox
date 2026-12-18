const assert = require('node:assert/strict');
const {resolve, dirname, join} = require('node:path');
const {readFileSync} = require('node:fs');
const {Sandbox} = require(require.resolve('tg-sandbox', {paths: [process.cwd()]}));

async function main() {
  const packageRoot = dirname(require.resolve('tg-sandbox', {paths: [process.cwd()]}));
  const readme = readFileSync(join(packageRoot, 'README.md'), 'utf8');
  assert.match(readme, /^# TG Sandbox for Node\.js/m);
  assert.match(readme, /npm install --save-dev tg-sandbox@/);
  assert.match(readme, /Sandbox\.start\(\)/);
  const metadata = JSON.parse(readFileSync(join(packageRoot, 'package.json'), 'utf8'));
  assert.equal(metadata.name, 'tg-sandbox');
  assert.match(readme, new RegExp('tg-sandbox@' + metadata.version.replaceAll('.', '\\.')));
  const databasePath = resolve('installed-node.sqlite');
  let sandbox = await Sandbox.start({databasePath});
  try {
    assert.equal((await sandbox.botApi('getMe')).is_bot, true);
    await sandbox.sendMessage('/start');
  } finally {
    await sandbox.stop();
  }

  sandbox = await Sandbox.start({databasePath});
  try {
    assert.equal((await sandbox.messages())[0].text, '/start');
  } finally {
    await sandbox.stop();
  }
}

main().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
