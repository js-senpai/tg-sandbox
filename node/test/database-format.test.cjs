'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const os=require('node:os');
const path=require('node:path');
const {DatabaseSync}=require('node:sqlite');
const {Sandbox}=require('../../sdk/node/index.cjs');

test('rejects a foreign engine database without modifying it',async()=>{
 const dir=fs.mkdtempSync(path.join(os.tmpdir(),'tg-foreign-'));
 const filename=path.join(dir,'state.sqlite');
 try{
  const db=new DatabaseSync(filename);
  db.exec('PRAGMA journal_mode=WAL');
  db.exec('CREATE TABLE sandbox_state (id INTEGER PRIMARY KEY, version INTEGER NOT NULL, revision INTEGER NOT NULL, payload TEXT NOT NULL)');
  db.prepare('INSERT INTO sandbox_state VALUES (1,1,0,?)').run(JSON.stringify({bot:{id:123456},accounts:{}}));
  db.close();fs.chmodSync(filename,0o600);
  const original=fs.readFileSync(filename);
  await assert.rejects(Sandbox.start({databasePath:filename}),/database/i);
  assert.deepEqual(fs.readFileSync(filename),original);
 }finally{fs.rmSync(dir,{recursive:true,force:true})}
});
