package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func TestGroupMembershipUpdates(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 owner:=createAccount(t,h,"Owner")
 peer:=createAccount(t,h,"Member")
 id:=createGroupFixture(t,h,owner,"supergroup")
 path:=fmt.Sprintf("%s/%d/members",groupsPath,id)
 change:=func(uid int64,status string,want int){
  t.Helper()
  if code,res:=call(t,h,"POST",path,fmt.Sprintf(`{"user_id":%d,"status":%q}`,uid,status),controlKey);code!=want{t.Fatal(code,res)}
 }
 change(peer,"member",200)
 change(h.bot.ID,"administrator",200)
 _,res:=call(t,h,"POST",botPath+"getUpdates",`{"allowed_updates":["chat_member","my_chat_member"]}`,"")
 updates:=res["result"].([]any)
 if len(updates)!=1{t.Fatal(res)}
 event:=updates[0].(map[string]any)["my_chat_member"].(map[string]any)
 if event["old_chat_member"].(map[string]any)["status"]!="member"||event["new_chat_member"].(map[string]any)["status"]!="administrator"||event["from"].(map[string]any)["id"]!=float64(owner){t.Fatal(event)}
 offset:=int64(updates[0].(map[string]any)["update_id"].(float64))+1
 change(peer,"administrator",200)
 change(peer,"administrator",200)
 change(h.bot.ID,"left",200)
 change(peer,"left",200)
 _,res=call(t,h,"POST",botPath+"getUpdates",fmt.Sprintf(`{"offset":%d}`,offset),"")
 updates=res["result"].([]any)
 if len(updates)!=2||updates[0].(map[string]any)["chat_member"]==nil||updates[1].(map[string]any)["my_chat_member"]==nil{t.Fatal(res)}
 offset=int64(updates[1].(map[string]any)["update_id"].(float64))+1
 call(t,h,"POST",botPath+"getUpdates",fmt.Sprintf(`{"offset":%d,"allowed_updates":[]}`,offset),"")
 change(h.bot.ID,"administrator",200)
 change(peer,"member",200)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates=res["result"].([]any)
 if len(updates)!=1||updates[0].(map[string]any)["my_chat_member"]==nil{t.Fatal(res)}
}
func TestGroupPrivacyAndRestart(t *testing.T){
 db:=filepath.Join(t.TempDir(),"privacy.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 owner:=createAccount(t,h,"Owner")
 id:=createGroupFixture(t,h,owner,"group")
 path:=fmt.Sprintf("%s/%d/messages",groupsPath,id)
 if code,_:=call(t,h,"POST",groupsPath+"/privacy",`{"enabled":true}`,"");code!=401{t.Fatal(code)}
 if code,res:=call(t,h,"POST",groupsPath+"/privacy",`{"enabled":true}`,controlKey);code!=200{t.Fatal(code,res)}
 _,res:=call(t,h,"POST",botPath+"getMe","{}","")
 if res["result"].(map[string]any)["can_read_all_group_messages"]!=false{t.Fatal(res)}
 inject:=func(text string,reply int64){
  t.Helper()
  p:=fmt.Sprintf(`{"user_id":%d,"text":%q,"reply_to_message_id":%d}`,owner,text,reply)
  if code,res:=call(t,h,"POST",path,p,controlKey);code!=200{t.Fatal(code,res)}
 }
 inject("ordinary",0)
 inject("/start@other_bot",0)
 inject("/start",0)
 inject("/start@SANDBOX_FIXTURE_BOT",0)
 code,res:=call(t,h,"POST",botPath+"sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"answer"}`,id),"")
 if code!=200{t.Fatal(code,res)}
 reply:=int64(res["result"].(map[string]any)["message_id"].(float64))
 inject("reply to bot",reply)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates:=res["result"].([]any)
 if len(updates)!=3{t.Fatal(res)}
 if updates[2].(map[string]any)["message"].(map[string]any)["reply_to_message"]==nil{t.Fatal(res)}
 offset:=int64(updates[2].(map[string]any)["update_id"].(float64))+1
 call(t,h,"POST",botPath+"getUpdates",fmt.Sprintf(`{"offset":%d}`,offset),"")
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 inject("still private",0)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 call(t,h,"POST",fmt.Sprintf("%s/%d/members",groupsPath,id),fmt.Sprintf(`{"user_id":%d,"status":"administrator"}`,h.bot.ID),controlKey)
 inject("admin sees all",0)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates=res["result"].([]any)
 if len(updates)!=2||updates[0].(map[string]any)["my_chat_member"]==nil||updates[1].(map[string]any)["message"]==nil{t.Fatal(res)}
}
