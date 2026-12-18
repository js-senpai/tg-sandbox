const assert = require('node:assert/strict');
const {resolve} = require('node:path');
const {Sandbox} = require(require.resolve('tg-sandbox', {paths: [process.cwd()]}));

async function main() {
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
