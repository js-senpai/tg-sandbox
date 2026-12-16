package runtime

import (
 "fmt"
 "path/filepath"
 "strings"
 "testing"
)

func TestSharedChatAdministration(t *testing.T){
 db:=filepath.Join(t.TempDir(),"chat-admin.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,token:=addBot(t,h,"Second","chat_admin_bot")
 owner:=createAccount(t,h,"Owner")
 id:=createGroupFixture(t,h,owner,"channel")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d",child)
 sharedGroupPost(t,h,fmt.Sprintf("%s/users/%d/attach",scoped,owner),`{"source_bot_id":123456}`,200)
 sharedGroupPost(t,h,path+"/attach",fmt.Sprintf(`{"bot_id":%d}`,child),200)
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 title:=fmt.Sprintf(`{"chat_id":%d,"title":"New title"}`,id)
 bot("setChatTitle",title,403)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_change_info":true}}`,h.bot.ID),200)
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_metadata BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 bot("setChatTitle",title,503)
 if h.groups[id].Chat.Title!="Test Group"||h.registry.bots[child].groups[id].Chat.Title!="Test Group"{t.Fatal("partial rename")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_metadata");err!=nil{t.Fatal(err)}
 bot("setChatTitle",title,200)
 bot("setChatDescription",fmt.Sprintf(`{"chat_id":%d,"description":"Local channel"}`,id),200)
 bot("setChatDescription",fmt.Sprintf(`{"chat_id":%d,"description":%q}`,id,strings.Repeat("a",256)),400)
 body:=fmt.Sprintf(`{"chat_id":%d}`,id)
 code,res:=call(t,h,"POST","/bot"+token+"/getChat",body,"")
 if code!=200||res["result"].(map[string]any)["title"]!="New title"||res["result"].(map[string]any)["description"]!="Local channel"{t.Fatal(code,res)}
 bot("getUpdates",`{"offset":999,"allowed_updates":["my_chat_member"]}`,200)
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_leave BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 bot("leaveChat",body,503)
 if h.groups[id].Members[h.bot.ID].Status!="administrator"||len(h.updates)!=0{t.Fatal("partial leave")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_leave");err!=nil{t.Fatal(err)}
 bot("leaveChat",body,200)
 bot("leaveChat",body,200)
 updates:=bot("getUpdates",`{}`,200)["result"].([]any)
 if len(updates)!=1{t.Fatal(updates)}
 event:=updates[0].(map[string]any)["my_chat_member"].(map[string]any)
 if event["from"].(map[string]any)["id"]!=float64(h.bot.ID)||event["new_chat_member"].(map[string]any)["status"]!="left"{t.Fatal(event)}
 bot("getChat",body,403)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 b:=h.registry.bots[child]
 if b.groups[id].Chat.Title!="New title"||b.groups[id].Description!="Local channel"||b.groups[id].Members[h.bot.ID].Status!="left"{t.Fatal("lost shared metadata or departure")}
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_change_info":true}}`,h.bot.ID),200)
 bot("setChatDescription",body,200)
 if h.groups[id].Description!=""||b.groups[id].Description!=""{t.Fatal("description not cleared")}
}

func TestChannelPromotionRights(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 owner:=createAccount(t,h,"Publisher")
 peer:=createAccount(t,h,"Subscriber")
 id:=createGroupFixture(t,h,owner,"channel")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member"}`,peer),200)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_promote_members":true,"can_post_messages":true,"can_change_info":true}}`,h.bot.ID),200)
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 bot("promoteChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d,"can_edit_messages":true}`,id,peer),403)
 bot("promoteChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d,"can_post_messages":true,"can_change_info":true}`,id,peer),200)
 member:=bot("getChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,peer),200)["result"].(map[string]any)
 if member["can_post_messages"]!=true||member["can_change_info"]!=true||member["can_be_edited"]!=true{t.Fatal(member)}
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"Allowed"}`,peer),200)
 bot("promoteChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,peer),200)
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"Denied"}`,peer),403)
}
