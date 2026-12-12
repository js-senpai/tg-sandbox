import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';

function studio(){
 const nodes=new Map();
 const node=()=>({children:[],textContent:'',scrollHeight:0,scrollTop:0,clientHeight:0,addEventListener(){},replaceChildren(){this.children=[]},append(child){this.children.push(child)}});
 const document={getElementById(id){if(!nodes.has(id))nodes.set(id,node());return nodes.get(id)},createElement:node};
 const context=vm.createContext({document,setInterval(){}});
 vm.runInContext(readFileSync(new URL('../../internal/runtime/studio/app.js',import.meta.url),'utf8'),context);
 return {render(messages){context.fixture=messages;vm.runInContext('render(fixture)',context);return nodes.get('messages').children}};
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
