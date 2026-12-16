package runtime

import (
 "fmt"
 "testing"
)

func TestStudioBotProfileControl(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 child,token:=addBot(t,h,"Child","studio_profile_bot")
 path:=fmt.Sprintf("/sandbox/v1/bots/%d/bot-profile",child)
 if code,_:=call(t,h,"POST",path,`{"action":"read"}`,"");code!=401{t.Fatal(code)}
 sharedGroupPost(t,h,path,`{"action":"profile","name":"Child Default","description":"Default description","short_description":"Short"}`,200)
 sharedGroupPost(t,h,path,`{"action":"profile","language_code":"uk","name":"Локальний бот","description":"","short_description":""}`,200)
 _,res:=call(t,h,"POST",path,`{"action":"read","language_code":"uk"}`,controlKey)
 view:=res["result"].(map[string]any)
 if view["name"]!="Локальний бот"||view["description"]!=""||view["effective_description"]!="Default description"{t.Fatal(view)}
 sharedGroupPost(t,h,path,`{"action":"commands","scope":"all_private_chats","language_code":"uk","commands":[{"command":"start","description":"Початок"}]}`,200)
 _,res=call(t,h,"POST","/bot"+token+"/getMyCommands",`{"scope":{"type":"all_private_chats"},"language_code":"uk"}`,"")
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 _,res=call(t,h,"POST","/bot"+token+"/getMyName",`{"language_code":"uk"}`,"")
 if res["result"].(map[string]any)["name"]!="Локальний бот"{t.Fatal(res)}
 for _,bad:=range []string{
  `{"action":"profile","name":"Partial"}`,
  `{"action":"profile","name":"bad","description":"x","short_description":"x","commands":[]}`,
  `{"action":"commands","commands":[{"command":"UPPER","description":"bad"}]}`,
  `{"action":"read","language_code":"uk-UA"}`,
 }{sharedGroupPost(t,h,path,bad,400)}
 sharedGroupPost(t,h,path,`{"action":"delete_commands","scope":"all_private_chats","language_code":"uk"}`,200)
 _,res=call(t,h,"POST","/bot"+token+"/getMyCommands",`{"scope":{"type":"all_private_chats"},"language_code":"uk"}`,"")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 _,res=call(t,h,"POST",botPath+"getMyName",`{}`,"")
 if res["result"].(map[string]any)["name"]!="Sandbox Bot"{t.Fatal(res)}
}
