import assert from 'node:assert/strict';
import {Client} from '@modelcontextprotocol/sdk/client/index.js';
import {StdioClientTransport} from '@modelcontextprotocol/sdk/client/stdio.js';
import {startNativeSandbox} from '../native-sandbox.mjs';
const sandbox=await startNativeSandbox();
const client=new Client({name:'tg-sandbox-interop',version:'1'});
const command=JSON.parse(process.env.TG_SANDBOX_MCP||'["node","sdk/node/mcp.cjs"]');
const transport=new StdioClientTransport({
 command:command[0],args:command.slice(1),
 env:{PATH:process.env.PATH,PYTHONPATH:process.env.PYTHONPATH||'sdk/python',TG_SANDBOX_API_ROOT:sandbox.apiRoot,TG_SANDBOX_CONTROL_KEY:sandbox.config.control_key},
 stderr:'pipe'
});
try{
 await client.connect(transport);
 const {tools}=await client.listTools();
 assert.equal(tools.length,14);
 assert.ok(tools.find(t=>t.name==='scenario_run').inputSchema.properties.bot_id);
 async function call(name,args={}){
  const result=await client.callTool({name,arguments:args});
  assert.equal(result.isError??false,false,name);
  assert.equal(result.content.length,1);
  assert.equal(result.content[0].type,'text');
  const text=result.content[0].text;
  assert.ok(!text.includes(sandbox.config.control_key)&&!text.includes(sandbox.token));
  return JSON.parse(text);
 }
 assert.equal((await call('health')).status,'ready');
 const child=await call('bot_create',{first_name:'Second',username:'interop_second_bot'});
 assert.equal(child.is_bot,true);
 assert.ok(!('bot_token' in child));
 assert.equal((await call('bots_list')).length,2);
 await call('snapshot_create',{name:'baseline'});
 const plan={bot_id:child.id,version:1,steps:[{op:'send_message',user_id:100001,text:'child only'}]};
 assert.equal((await call('scenario_validate',plan)).version,1);
 assert.equal((await call('scenario_run',plan)).passed,true);
 assert.deepEqual(await call('messages_list'),[]);
 assert.equal((await call('messages_list',{bot_id:child.id}))[0].text,'child only');
 await call('fault_set',{bot_id:child.id,method:'sendMessage',kind:'rate_limit',count:1,retry_after:1});
 assert.equal((await call('fault_list',{bot_id:child.id}))[0].retry_after,1);
 await call('snapshot_restore',{name:'baseline'});
 assert.deepEqual(await call('messages_list',{bot_id:child.id}),[]);
 assert.deepEqual(await call('fault_list',{bot_id:child.id}),[]);
 const bad=await client.callTool({name:'messages_list',arguments:{bot_id:'123457/../../'}});
 assert.equal(bad.isError,true);
 console.log('Official MCP TypeScript SDK stdio interoperability passed');
}finally{try{await client.close()}finally{await sandbox.stop()}}
