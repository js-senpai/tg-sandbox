import assert from 'node:assert/strict';
import {Telegraf} from 'telegraf';
import {Bot} from 'grammy';
import {Sandbox} from '../../sdk/node/index.mjs';
const kind=process.argv[2];
assert.ok(['telegraf','grammy'].includes(kind));
const sandbox=await Sandbox.start();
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
  bot.command('menu',ctx=>ctx.reply('Choose',{reply_markup:{inline_keyboard:[[{text:'Confirm',callback_data:'confirm'}]]}}));
  bot.action('confirm',async ctx=>{await ctx.answerCbQuery('Confirmed');await ctx.reply('Callback handled')});
  bot.command('lifecycle',async ctx=>{
   const draft=await ctx.reply('Draft',{reply_parameters:{message_id:ctx.message.message_id}});
   await ctx.telegram.editMessageText(ctx.chat.id,draft.message_id,undefined,'Edited');
   await ctx.telegram.deleteMessage(ctx.chat.id,draft.message_id);
   await ctx.reply('Pick',{reply_markup:{keyboard:[[{text:'Yes'}]],one_time_keyboard:true}});
  });
  bot.hears('Yes',ctx=>ctx.reply('Accepted',{reply_markup:{remove_keyboard:true}}));
  task=bot.launch({allowedUpdates:['message','callback_query']},()=>{started=true});
 }else{
  bot=new Bot(sandbox.token,sandbox.adapters.grammy());
  bot.command('start',ctx=>ctx.reply('reply '+ctx.message.text));
  bot.command('menu',ctx=>ctx.reply('Choose',{reply_markup:{inline_keyboard:[[{text:'Confirm',callback_data:'confirm'}]]}}));
  bot.callbackQuery('confirm',async ctx=>{await ctx.answerCallbackQuery({text:'Confirmed'});await ctx.reply('Callback handled')});
  bot.command('lifecycle',async ctx=>{
   const draft=await ctx.reply('Draft',{reply_parameters:{message_id:ctx.message.message_id}});
   await ctx.api.editMessageText(ctx.chat.id,draft.message_id,'Edited');
   await ctx.api.deleteMessage(ctx.chat.id,draft.message_id);
   await ctx.reply('Pick',{reply_markup:{keyboard:[[{text:'Yes'}]],one_time_keyboard:true}});
  });
  bot.hears('Yes',ctx=>ctx.reply('Accepted',{reply_markup:{remove_keyboard:true}}));
  task=bot.start({timeout:1,allowed_updates:['message','callback_query'],onStart:()=>{started=true}});
 }
 task.catch(e=>{if(!stopping)failure=e});
 await until(()=>started);
 for(const text of ['/start first','/start second']){
  await sandbox.sendMessage(text);
  await until(async()=>(await sandbox.messages()).some(m=>m.from.is_bot&&m.text==='reply '+text));
 }
 await until(async()=>(await sandbox.botApi('getWebhookInfo')).pending_update_count===0);
 assert.deepEqual((await sandbox.messages()).map(m=>m.text),['/start first','reply /start first','/start second','reply /start second']);
 await sandbox.sendMessage('/menu');
 await until(async()=>(await sandbox.messages()).some(m=>m.text==='Choose'));
 const menu=(await sandbox.messages()).find(m=>m.text==='Choose');
 const query=await sandbox.clickButton(menu.message_id,0,0);
 await until(async()=>(await sandbox.messages()).some(m=>m.text==='Callback handled'));
 const answer=(await sandbox.callbacks()).find(c=>c.id===query.id);
 assert.equal(answer.answered,true);
 assert.equal(answer.text,'Confirmed');
 await until(async()=>(await sandbox.botApi('getWebhookInfo')).pending_update_count===0);
 assert.deepEqual((await sandbox.messages()).map(m=>m.text),['/start first','reply /start first','/start second','reply /start second','/menu','Choose','Callback handled']);
 await sandbox.sendMessage('/lifecycle');
 await until(async()=>(await sandbox.replyKeyboard(100001))!==null);
 assert.deepEqual((await sandbox.replyKeyboard(100001)).keyboard,[['Yes']]);
 assert.ok(!(await sandbox.messages()).some(m=>m.text==='Draft'||m.text==='Edited'));
 await sandbox.pressReplyButton(100001,0,0);
 await until(async()=>(await sandbox.messages()).some(m=>m.text==='Accepted'));
 assert.equal(await sandbox.replyKeyboard(100001),null);
 await until(async()=>(await sandbox.botApi('getWebhookInfo')).pending_update_count===0);
 const plan={version:1,steps:[
  {op:'send_message',user_id:100001,text:'/menu'},
  {op:'expect_message',user_id:100001,text:'Choose',timeout_ms:2000},
  {op:'click_inline',row:0,column:0},
  {op:'expect_message',user_id:100001,text:'Callback handled',timeout_ms:2000},
  {op:'send_message',user_id:100001,text:'/lifecycle'},
  {op:'expect_message',user_id:100001,text:'Pick',timeout_ms:2000},
  {op:'press_reply',user_id:100001,row:0,column:0},
  {op:'expect_message',user_id:100001,text:'Accepted',timeout_ms:2000}
 ]};
 const report=await sandbox.runScenario(plan);
 assert.equal(report.passed,true,JSON.stringify(report));
 assert.equal(report.steps.length,8);
 assert.equal(await sandbox.replyKeyboard(100001),null);
 assert.ok((await sandbox.callbacks()).at(-1).answered);
 await until(async()=>(await sandbox.botApi('getWebhookInfo')).pending_update_count===0);
 console.log(kind+': native scenario runner passed');
 stopping=true;
 await bot.stop();
 await task;
 // A stopped framework may still be closing its outstanding long poll.
 await until(async()=>{
  try{assert.deepEqual(await sandbox.botApi('getUpdates',{timeout:0}),[]);return true}
  catch(e){if(e.status===409)return false;throw e}
 });
 // Exercise actual framework error decoding, then explicit caller retry.
 const send=()=>kind==='telegraf'?bot.telegram.sendMessage(100001,'retry verified'):bot.api.sendMessage(100001,'retry verified');
 await sandbox.setFault({method:'sendMessage',kind:'rate_limit',count:1,retry_after:1});
 let retry;
 try{await send();assert.fail('expected rate limit')}catch(e){assert.equal(e.response?.error_code??e.error_code,429);retry=e.response?.parameters?.retry_after??e.parameters?.retry_after;assert.equal(retry,1)}
 assert.ok(!(await sandbox.messages()).some(m=>m.text==='retry verified'));
 await pause(retry*1000);
 await send();
 assert.equal((await sandbox.messages()).filter(m=>m.text==='retry verified').length,1);
 console.log(kind+': native rate limit decoding and explicit retry passed');
 console.log(kind+': native polling, commands, inline callback, message lifecycle, reply keyboard, acknowledgements and shutdown passed');
}catch(e){
 console.error(kind+' polling failed: '+String(e.message).replaceAll(sandbox.token,'[token]').replaceAll(sandbox.config.control_key,'[key]'));
 process.exitCode=1;
}finally{
 stopping=true;
 if(bot){try{await bot.stop()}catch{}}
 await sandbox.stop();
 if(task)await task.catch(()=>{});
}
