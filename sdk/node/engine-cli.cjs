#!/usr/bin/env node
'use strict';
const {createEngine}=require('./runtime.cjs');
async function main(){
 const args=process.argv.slice(2);let databasePath,port=0;
 for(let i=0;i<args.length;i++){
  if(args[i]==='-json')continue;
  if(args[i]==='-db'&&args[i+1])databasePath=args[++i];
  else if(args[i]==='-port'&&args[i+1]!==undefined)port=Number(args[++i]);
  else throw Error('Invalid argument');
 }
 const engine=createEngine({databasePath,port}),config=await engine.start();
 process.stdout.write(JSON.stringify(config)+'\n');
 let closing=false;const close=async()=>{if(closing)return;closing=true;await engine.close()};
 process.on('SIGTERM',close);process.on('SIGINT',close);
}
main().catch(()=>{process.stderr.write('Unable to start sandbox\n');process.exitCode=1});
