import assert from 'node:assert/strict';
import {Telegraf} from 'telegraf';
import {Bot} from 'grammy';
import {Sandbox} from '../../sdk/node/index.mjs';
const kind=process.argv[2];
assert.ok(['telegraf','grammy'].includes(kind));
const sandbox=await Sandbox.start({binary:process.env.TG_SANDBOX_BINARY});
let bot,task,started=false,stopping=false,failure;
const pause=ms=>new Promise(r=>setTimeout(r,ms));
async function until(check){
 const end=Date.now()+12000;
 while(Date.now()<end){if(failure)throw failure;if(await check())return;await pause(40)}
 throw Error('Polling scenario deadline exceeded');
}
try{
 if(kind==='telegraf'){
  bot=new Telegraf(sandbox.token,sandbox.adapters.telegraf());
  bot.start(ctx=>ctx.reply('reply '+ctx.message.text));
  task=bot.launch({allowedUpdates:['message']},()=>{started=true});
 }else{
  bot=new Bot(sandbox.token,sandbox.adapters.grammy());
  bot.command('start',ctx=>ctx.reply('reply '+ctx.message.text));
  task=bot.start({timeout:1,allowed_updates:['message'],onStart:()=>{started=true}});
 }
 task.catch(e=>{if(!stopping)failure=e});
 await until(()=>started);
 for(const text of ['/start first','/start second']){
  await sandbox.sendMessage(text);
  await until(async()=>(await sandbox.messages()).some(m=>m.from.is_bot&&m.text==='reply '+text));
 }
 await until(async()=>(await sandbox.botApi('getWebhookInfo')).pending_update_count===0);
 assert.deepEqual((await sandbox.messages()).map(m=>m.text),['/start first','reply /start first','/start second','reply /start second']);
 stopping=true;
 await bot.stop();
 await task;
 assert.deepEqual(await sandbox.botApi('getUpdates',{timeout:0}),[]);
 console.log(kind+': native polling, two commands, acknowledgements and shutdown passed');
}catch(e){
 console.error(kind+' polling failed: '+String(e.message).replaceAll(sandbox.token,'[token]').replaceAll(sandbox.config.control_key,'[key]'));
 process.exitCode=1;
}finally{
 stopping=true;
 if(bot){try{await bot.stop()}catch{}}
 await sandbox.stop();
 if(task)await task.catch(()=>{});
}
