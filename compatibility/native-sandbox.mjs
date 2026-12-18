import {spawn} from 'node:child_process';
import {once} from 'node:events';
import {createInterface} from 'node:readline';
import {Sandbox} from '../sdk/node/index.mjs';

// Browser fixtures can exercise either engine through the same HTTP client.
export async function startNativeSandbox(){
 const command=process.env.TG_SANDBOX_ENGINE;
 if(!command)return Sandbox.start();
 const argv=JSON.parse(command);
 if(!Array.isArray(argv)||!argv.length||argv.some(v=>typeof v!=='string'))throw Error('Invalid engine command');
 const child=spawn(argv[0],argv.slice(1),{stdio:['ignore','pipe','ignore']});
 const exited=once(child,'exit');
 const lines=createInterface({input:child.stdout});
 let timer;
 try{
  const line=await Promise.race([
   once(lines,'line').then(([value])=>value),
   exited.then(()=>{throw Error('Engine exited before startup')}),
   new Promise((_,reject)=>{timer=setTimeout(()=>reject(Error('Engine startup timed out')),15000)})
  ]);
  const client=await Sandbox.attach(JSON.parse(line));
  const stop=client.stop.bind(client);
  let closed=false;
  client.stop=async()=>{
   if(closed)return;
   closed=true;
   try{await stop()}finally{
    child.kill('SIGTERM');
    const kill=setTimeout(()=>child.kill('SIGKILL'),5000);
    try{await exited}finally{clearTimeout(kill);lines.close()}
   }
  };
  return client;
 }catch(error){child.kill('SIGKILL');lines.close();await exited.catch(()=>{});throw error}
 finally{clearTimeout(timer)}
}
