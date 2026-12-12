import assert from 'node:assert/strict';
import {Telegraf} from 'telegraf';
import {Bot} from 'grammy';
import {Sandbox} from '../../sdk/node/index.mjs';
const root=await Sandbox.start({binary:process.env.TG_SANDBOX_BINARY});
let secondary,a,b,ta,tb,readyA=false,readyB=false,stopping=false,error;
const wait=async predicate=>{
 const deadline=Date.now()+12000;
 while(Date.now()<deadline){if(error)throw error;if(await predicate())return;await new Promise(r=>setTimeout(r,40))}
 throw Error('Multi-bot scenario timed out');
};
try{
 secondary=await root.createBot({first_name:'Support',username:'support_test_bot'});
 a=new Telegraf(root.token,root.adapters.telegraf());
 b=new Bot(secondary.token,secondary.adapters.grammy());
 a.start(ctx=>ctx.reply('primary '+ctx.message.text));
 b.command('start',ctx=>ctx.reply('secondary '+ctx.message.text));
 ta=a.launch({allowedUpdates:['message']},()=>{readyA=true});
 tb=b.start({timeout:1,allowed_updates:['message'],onStart:()=>{readyB=true}});
 for(const task of [ta,tb])task.catch(e=>{if(!stopping)error=e});
 await wait(()=>readyA&&readyB);
 await Promise.all([root.sendMessage('/start A'),secondary.sendMessage('/start B')]);
 await wait(async()=>(await root.messages()).length===2&&(await secondary.messages()).length===2);
 assert.deepEqual((await root.messages()).map(m=>m.text),['/start A','primary /start A']);
 assert.deepEqual((await secondary.messages()).map(m=>m.text),['/start B','secondary /start B']);
 await wait(async()=>(await root.botApi('getWebhookInfo')).pending_update_count===0&&(await secondary.botApi('getWebhookInfo')).pending_update_count===0);
 stopping=true;await Promise.all([a.stop(),b.stop()]);await Promise.all([ta,tb]);
 console.log('Telegraf + grammY simultaneous multi-bot polling passed');
}catch(e){console.error('Multi-bot fixture failed: '+String(e.message).replaceAll(root.token,'[token]').replaceAll(secondary?.token||root.token,'[token]').replaceAll(root.config.control_key,'[key]'));process.exitCode=1}
finally{
 stopping=true;
 if(a)try{await a.stop()}catch{}
 if(b)try{await b.stop()}catch{}
 if(secondary)await secondary.stop();
 await root.stop();
 await Promise.allSettled([ta,tb]);
}
