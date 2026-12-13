package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func expectCommandList(t *testing.T,h *server,path,params string,want ...string){
 t.Helper()
 code,res:=call(t,h,"POST",path+"getMyCommands",params,"")
 if code!=200{t.Fatal(code,res)}
 list,ok:=res["result"].([]any)
 if !ok||len(list)!=len(want){t.Fatal(res,want)}
 for i,v:=range list{if v.(map[string]any)["command"]!=want[i]{t.Fatal(res,want)}}
}
func TestBotCommandSettings(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 expectCommandList(t,h,botPath,`{}`)
 if code,res:=call(t,h,"POST",botPath+"setMyCommands",`{"commands":[{"command":"start","description":"Start here"},{"command":"help","description":"Help"}]}`,"");code!=200||res["result"]!=true{t.Fatal(code,res)}
 expectCommandList(t,h,botPath,`{}`,"start","help")
 if code,_:=call(t,h,"POST",botPath+"setMyCommands",`{"scope":{"type":"all_private_chats"},"language_code":"uk","commands":[{"command":"info","description":"Інформація"}]}`,"");code!=200{t.Fatal(code)}
 expectCommandList(t,h,botPath,`{"scope":{"type":"all_private_chats"},"language_code":"uk"}`,"info")
 expectCommandList(t,h,botPath,`{"language_code":"uk"}`)
 _,token:=addBot(t,h,"Other","other_test_bot")
 expectCommandList(t,h,"/bot"+token+"/",`{}`)
 for _,body:=range []string{`{}`,`{"commands":null}`,`{"commands":[{"command":"UP","description":"No"}]}`,`{"commands":[{"command":"a","description":""}]}`,`{"commands":[{"command":"a","description":"A"},{"command":"a","description":"B"}]}`,`{"commands":[],"scope":{"type":"chat","chat_id":100001}}`,`{"commands":[],"language_code":"uk-UA"}`,`{"commands":[],"scope":null}`,`{"commands":[{"command":"a","description":"A","is_ephemeral":true}]}`}{
  if code,_:=call(t,h,"POST",botPath+"setMyCommands",body,"");code!=400{t.Fatal(code,body)}
 }
 expectCommandList(t,h,botPath,`{}`,"start","help")
 if code,_:=call(t,h,"GET",botPath+"setMyCommands?commands=%5B%7B%22command%22%3A%22new%22%2C%22description%22%3A%22New%22%7D%5D","","");code!=200{t.Fatal(code)}
 expectCommandList(t,h,botPath,`{}`,"new")
 if code,_:=call(t,h,"POST",botPath+"deleteMyCommands",`{}`,"");code!=200{t.Fatal(code)}
 expectCommandList(t,h,botPath,`{}`)
 expectCommandList(t,h,botPath,`{"scope":{"type":"all_private_chats"},"language_code":"uk"}`,"info")
}
func TestBotCommandsPersistenceAndRollback(t *testing.T){
 path:=filepath.Join(t.TempDir(),"commands.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 id,token:=addBot(t,h,"Other","other_test_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/setMyCommands",`{"commands":[{"command":"shop","description":"Shop"}]}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"setMyCommands",`{"commands":[{"command":"help","description":"Help"}]}`,"");code!=200{t.Fatal(code)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 expectCommandList(t,h,botPath,`{}`,"help")
 _,res:=call(t,h,"GET",fmt.Sprintf("/sandbox/v1/bots/%d",id),"",controlKey)
 token=res["result"].(map[string]any)["bot_token"].(string)
 expectCommandList(t,h,"/bot"+token+"/",`{}`,"shop")
 stale,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer stale.Close()
 if code,_:=call(t,h,"POST",botPath+"deleteMyCommands",`{}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,stale,"POST",botPath+"setMyCommands",`{"commands":[{"command":"stale","description":"Stale"}]}`,"");code!=503{t.Fatal(code)}
 expectCommandList(t,stale,botPath,`{}`,"help")
 expectCommandList(t,h,botPath,`{}`)
}
