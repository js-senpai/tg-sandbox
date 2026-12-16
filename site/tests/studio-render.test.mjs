import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';

function studio(){
 const nodes=new Map();
 const node=()=>({children:[],textContent:'',scrollHeight:0,scrollTop:0,clientHeight:0,addEventListener(){},replaceChildren(){this.children=[]},append(child){this.children.push(child)}});
 const document={getElementById(id){if(!nodes.has(id))nodes.set(id,node());return nodes.get(id)},createElement:node};
 const requests=[];
 const context=vm.createContext({document,setInterval(){},fetch:async(url,options)=>{requests.push({url,options});return {ok:true,json:async()=>({ok:true,result:[]})}}});
 vm.runInContext(readFileSync(new URL('../../internal/runtime/studio/app.js',import.meta.url),'utf8'),context);
 return {context,requests,render(messages){context.fixture=messages;vm.runInContext('render(fixture)',context);return nodes.get('messages').children}};
}
test('Studio renders channel and media messages without a sender or text',()=>{
 const {render}=studio();
 const chat={id:-1000123456001,type:'channel',title:'Fixture Channel'};
 const result=render([{message_id:1,chat,sender_chat:chat,date:1,text:'Announcement'},{message_id:2,chat:{id:100001,type:'private'},from:{is_bot:false,first_name:'User'},date:2,document:{file_name:'fixture.txt'}}]);
 assert.equal(result[0].textContent,'Announcement');
 assert.match(result[0].children[0].textContent,/Fixture Channel/);
 assert.match(result[1].textContent,/fixture.txt/);
});
test('Studio refreshes edits and deletions even with the same latest message ID',()=>{
 const {render}=studio();
 const msg=(id,text)=>({message_id:id,chat:{id:100001},from:{is_bot:true,first_name:'Bot'},date:1,text});
 render([msg(1,'first'),msg(2,'old')]);
 assert.equal(render([msg(1,'first'),msg(2,'edited')])[1].textContent,'edited');
 assert.equal(render([msg(2,'edited')]).length,1);
 assert.equal(render([]).length,0);
});

test('Studio uses only fixed local routes and forwards JSON import bytes unchanged',async()=>{
 const {context,requests}=studio();
 await assert.rejects(vm.runInContext("api('GET',undefined,'https://example.com')",context),/Invalid local control route/);
 await assert.rejects(vm.runInContext("api('GET',undefined,'faults','123457/../')",context),/Invalid local control route/);
 await assert.rejects(vm.runInContext("api('GET',undefined,'snapshots','123457')",context),/Invalid local control route/);
 context.rawFixture='{ "version":1 }';
 await vm.runInContext("api('POST',rawFixture,'scenarios/validate','123457',true)",context);
 assert.equal(requests.length,1);
 assert.equal(requests[0].url,'/sandbox/v1/bots/123457/scenarios/validate');
 assert.equal(requests[0].options.body,context.rawFixture);
 assert.equal(requests[0].options.redirect,'error');
});

test('Studio accepts signed group IDs but rejects arbitrary dynamic routes',async()=>{
 const {context,requests}=studio();
 await vm.runInContext("api('GET',undefined,'messages','123456',false,'-1000123456001')",context);
 await vm.runInContext("api('POST',{user_id:100001,text:'x'},'groups/-1000123456001/messages','123456')",context);
 await assert.rejects(vm.runInContext("api('GET',undefined,'keyboards','123456',false,'-1000123456001')",context),/Invalid local control route/);
 await assert.rejects(vm.runInContext("api('POST',{},'groups/-1/../bots','123456')",context),/Invalid local control route/);
 assert.equal(requests[0].url,'/sandbox/v1/bots/123456/messages?chat_id=-1000123456001');
 assert.equal(requests[1].url,'/sandbox/v1/bots/123456/groups/-1000123456001/messages');
});

test('Studio business history queries are scoped and reject arbitrary connection strings',async()=>{
 const {context,requests}=studio();
 await vm.runInContext("api('GET',undefined,'business/messages','123456',false,'','sandbox-business-123456-100001')",context);
 await assert.rejects(vm.runInContext("api('GET',undefined,'business/messages','123456',false,'','sandbox-business-123457-100001')",context),/Invalid local business route/);
 await assert.rejects(vm.runInContext("api('GET',undefined,'business/reads','123456',false,'','sandbox-business-123456-100001?secret=x')",context),/Invalid local business route/);
 await assert.rejects(vm.runInContext("api('GET',undefined,'business/messages','123456')",context),/Business connection required/);
 assert.equal(requests[0].url,'/sandbox/v1/bots/123456/business/messages?business_connection_id=sandbox-business-123456-100001');
});

test('Mini App console permits only canonical literal local destinations',()=>{
 const {context}=studio();
 assert.equal(vm.runInContext("validMiniURL('http://127.0.0.1:3000/app')",context),true);
 for(const url of ['https://example.com/app','http://localhost:3000/app','http://127.0.0.1:65536/app','http://127.0.0.1:3000/a/../b','http://127.0.0.1:3000/app?x=y','http://127.0.0.1:3000/app#hash','http://127.0.0.1:3000/a%2Fb']){context.fixtureURL=url;assert.equal(vm.runInContext('validMiniURL(fixtureURL)',context),false,url)}
 context.location={origin:'http://127.0.0.1:3000'};
 assert.equal(vm.runInContext("validMiniURL('http://127.0.0.1:3000/app')",context),false);
});

test('Studio Stars balance queries use the fixed user_id parameter',async()=>{
 const {context,requests}=studio();
 await vm.runInContext("api('GET',undefined,'payments/balance','123456',false,'100001')",context);
 await assert.rejects(vm.runInContext("api('GET',undefined,'payments/balance','123456',false,'-1001')",context),/Invalid local control route/);
 await assert.rejects(vm.runInContext("api('GET',undefined,'payments/balance?user_id=100001','123456')",context),/Invalid local control route/);
 assert.equal(requests[0].url,'/sandbox/v1/bots/123456/payments/balance?user_id=100001');
});

test('Stars identifiers require canonical same-bot synthetic IDs',()=>{
 const {context}=studio();
 const check=(value,bot,prefix)=>{context.identifier=value;context.bot=bot;context.prefix=prefix;return vm.runInContext('validStarsIdentifier(identifier,bot,prefix)',context)};
 assert.equal(check('https://tg-sandbox.invalid/invoice/123456-1','123456','https://tg-sandbox.invalid/invoice/'),true);
 for(const value of ['https://tg-sandbox.invalid/invoice/123457-1','https://tg-sandbox.invalid/invoice/123456-01','https://tg-sandbox.invalid/invoice/123456-9007199254740992','https://tg-sandbox.invalid/invoice/123456-1?x=1','https://tg-sandbox.invalid/invoice/123456-1\\n'])assert.equal(check(value,'123456','https://tg-sandbox.invalid/invoice/'),false,value);
 assert.equal(check('sandbox-charge-123456-1','123456','sandbox-charge-'),true);
 assert.equal(check('sandbox-charge-123457-1','123456','sandbox-charge-'),false);
});

test('Studio canonical numeric IDs reject trailing whitespace and unsafe numbers',()=>{
 const {context}=studio();
 for(const value of ['123456\\n','123456 ','00123456','9007199254740992']){context.idFixture=value;assert.equal(vm.runInContext('safeID(idFixture)',context),false)}
 for(const value of ['-123456\\n','-00123456','-9007199254740992']){context.idFixture=value;assert.equal(vm.runInContext('safeGroupID(idFixture)',context),false)}
});
test('Studio disconnect clears loaded panels and retains authored scenario steps',()=>{
 const {context}=studio();
 vm.runInContext("steps=[{op:'send_message',user_id:100001,text:'draft'}];workspaceBot='123456';workspaceUser='100001';traceEntries=[{method:'getMe'}];starsState={bot:'123456'};loadedProfile='old';businessState={bot:'123456'};miniState={bot:'123456'};connected(false)",context);
 assert.equal(vm.runInContext("workspaceBot===''&&workspaceUser===''&&traceEntries.length===0&&starsState===null&&loadedProfile===''&&businessState===null&&miniState===null&&steps.length===1",context),true);
});
