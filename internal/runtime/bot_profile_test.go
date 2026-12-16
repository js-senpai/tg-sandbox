package runtime

import (
 "encoding/json"
 "fmt"
 "path/filepath"
 "strings"
 "testing"
)

func profileValue(t *testing.T,h *server,path,method,body,field,want string){
 t.Helper()
 code,res:=call(t,h,"POST",path+method,body,"")
 if code!=200||res["result"].(map[string]any)[field]!=want{t.Fatal(code,res,want)}
}
func TestBotProfileMetadata(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 profileValue(t,h,botPath,"getMyName","{}","name","Sandbox Bot")
 profileValue(t,h,botPath,"getMyDescription","{}","description","")
 for _,item:=range []struct{set,get,field,value string;max int}{
  {"setMyName","getMyName","name","Support",64},
  {"setMyDescription","getMyDescription","description","Test service",512},
  {"setMyShortDescription","getMyShortDescription","short_description","Local only",120},
 }{
  body,_:=json.Marshal(map[string]string{item.field:item.value})
  if code,_:=call(t,h,"POST",botPath+item.set,string(body),"");code!=200{t.Fatal(code)}
  profileValue(t,h,botPath,item.get,`{"language_code":"uk"}`,item.field,item.value)
  body,_=json.Marshal(map[string]string{item.field:"Локально","language_code":"uk"})
  if code,_:=call(t,h,"POST",botPath+item.set,string(body),"");code!=200{t.Fatal(code)}
  profileValue(t,h,botPath,item.get,`{"language_code":"uk"}`,item.field,"Локально")
  body,_=json.Marshal(map[string]string{item.field:strings.Repeat("x",item.max+1)})
  if code,_:=call(t,h,"POST",botPath+item.set,string(body),"");code!=400{t.Fatal(code)}
  if code,_:=call(t,h,"POST",botPath+item.set,`{"language_code":"uk"}`,"");code!=200{t.Fatal(code)}
  profileValue(t,h,botPath,item.get,`{"language_code":"uk"}`,item.field,item.value)
 }
 profileValue(t,h,botPath,"getMe","{}","first_name","Support")
 _,res:=call(t,h,"GET","/sandbox/v1/bots","",controlKey)
 if res["result"].([]any)[0].(map[string]any)["first_name"]!="Support"{t.Fatal(res)}
 _,res=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"new"}`,"")
 if res["result"].(map[string]any)["from"].(map[string]any)["first_name"]!="Support"{t.Fatal(res)}
 _,token:=addBot(t,h,"Other","other_profile_bot")
 profileValue(t,h,"/bot"+token+"/","getMyName","{}","name","Other")
 profileValue(t,h,"/bot"+token+"/","getMyDescription","{}","description","")
 for _,body:=range []string{`{"name":null}`,`{"name":"x","language_code":"uk-UA"}`,`{"name":"x","unknown":true}`}{
  if code,_:=call(t,h,"POST",botPath+"setMyName",body,"");code!=400{t.Fatal(code)}
 }
 if code,_:=call(t,h,"GET",botPath+"setMyName?name=Renamed","","");code!=200{t.Fatal(code)}
 profileValue(t,h,botPath,"getMe","{}","first_name","Renamed")
 if code,_:=call(t,h,"POST",botPath+"setMyName",`{"name":""}`,"");code!=200{t.Fatal(code)}
 profileValue(t,h,botPath,"getMe","{}","first_name","Sandbox Bot")
}
func TestBotProfileRestartRollback(t *testing.T){
 path:=filepath.Join(t.TempDir(),"profile.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 id,token:=addBot(t,h,"Other","other_profile_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/setMyName",`{"name":"Updated"}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"setMyDescription",`{"description":"Saved"}`,"");code!=200{t.Fatal(code)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,res:=call(t,h,"GET",fmt.Sprintf("/sandbox/v1/bots/%d",id),"",controlKey)
 token=res["result"].(map[string]any)["bot_token"].(string)
 if res["result"].(map[string]any)["bot"].(map[string]any)["first_name"]!="Updated"{t.Fatal(res)}
 profileValue(t,h,"/bot"+token+"/","getMe","{}","first_name","Updated")
 profileValue(t,h,botPath,"getMyDescription","{}","description","Saved")
 stale,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer stale.Close()
 if code,_:=call(t,h,"POST",botPath+"setMyDescription",`{"description":"New"}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,stale,"POST",botPath+"setMyDescription",`{"description":"Stale"}`,"");code!=503{t.Fatal(code)}
 profileValue(t,stale,botPath,"getMyDescription","{}","description","Saved")
 profileValue(t,h,botPath,"getMyDescription","{}","description","New")
}
