import assert from 'node:assert/strict';
import {Telegraf} from 'telegraf';
import {Bot} from 'grammy';

const {TG_TEST_API_ROOT:root,TG_TEST_BOT_TOKEN:token}=process.env;
assert.match(root,/^http:\/\/127\.0\.0\.1:\d+$/);
assert.match(token,/^123456:[a-f0-9]+$/);
const kind=process.argv[2];
const reply='reply from '+kind;
if(kind==='telegraf'){
 const bot=new Telegraf(token,{telegram:{apiRoot:root}});
 bot.start(ctx=>ctx.reply(reply));
 assert.equal((await bot.telegram.getMe()).username,'sandbox_fixture_bot');
 await bot.telegram.deleteWebhook({drop_pending_updates:false});
 const updates=await bot.telegram.callApi('getUpdates',{timeout:1,allowed_updates:['message']});
 assert.equal(updates.length,1);
 await bot.handleUpdate(updates[0]);
 await bot.telegram.callApi('getUpdates',{offset:updates[0].update_id+1,timeout:0});
}else if(kind==='grammy'){
 const bot=new Bot(token,{client:{apiRoot:root}});
 bot.command('start',ctx=>ctx.reply(reply));
 await bot.init();
 await bot.api.deleteWebhook({drop_pending_updates:false});
 const updates=await bot.api.getUpdates({timeout:1,allowed_updates:['message']});
 assert.equal(updates.length,1);
 await bot.handleUpdate(updates[0]);
 await bot.api.getUpdates({offset:updates[0].update_id+1,timeout:0});
}else throw Error('Unknown fixture');
console.log(kind+' command dispatch passed');

