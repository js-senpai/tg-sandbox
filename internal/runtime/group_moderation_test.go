package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func TestGroupModerationRights(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 owner:=createAccount(t,h,"Owner")
 peer:=createAccount(t,h,"Peer")
 id:=createGroupFixture(t,h,owner,"supergroup")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member"}`,peer),200)
 ban:=fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,peer)
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 bot("banChatMember",ban,403)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_restrict_members":true,"can_promote_members":true}}`,h.bot.ID),200)
 bot("getUpdates",`{"offset":999,"allowed_updates":["chat_member","my_chat_member","message"]}`,200)
 bot("banChatMember",ban,200)
 res:=bot("getChatMember",ban,200)
 if res["result"].(map[string]any)["status"]!="kicked"{t.Fatal(res)}
 updates:=bot("getUpdates",`{}`,200)["result"].([]any)
 if len(updates)!=1||updates[0].(map[string]any)["chat_member"].(map[string]any)["from"].(map[string]any)["id"]!=float64(h.bot.ID){t.Fatal(updates)}
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"blocked"}`,peer),403)
 bot("unbanChatMember",ban,200)
 if bot("getChatMember",ban,200)["result"].(map[string]any)["status"]!="left"{t.Fatal("unban joined user")}
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member"}`,peer),200)
 bot("restrictChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d,"permissions":{"can_send_messages":false}}`,id,peer),200)
 restricted:=bot("getChatMember",ban,200)["result"].(map[string]any)
 if restricted["status"]!="restricted"||restricted["can_send_messages"]!=false||restricted["can_react_to_messages"]!=false||restricted["can_edit_tag"]!=false{t.Fatal("incomplete restricted status",restricted)}
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"muted"}`,peer),403)
 bot("restrictChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d,"permissions":{"can_send_messages":true}}`,id,peer),200)
 bot("setChatPermissions",fmt.Sprintf(`{"chat_id":%d,"permissions":{"can_send_messages":false}}`,id),200)
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"group muted"}`,peer),403)
 bot("promoteChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d,"can_restrict_members":true}`,id,peer),200)
 res=bot("getChatMember",ban,200)
 if res["result"].(map[string]any)["can_restrict_members"]!=true||res["result"].(map[string]any)["can_be_edited"]!=true||res["result"].(map[string]any)["can_send_welcome_messages"]!=false{t.Fatal(res)}
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"admin bypass"}`,peer),200)
 bot("banChatMember",ban,403)
 bot("promoteChatMember",ban,200)
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"demoted"}`,peer),403)
 bot("banChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,owner),403)
 bot("banChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d,"until_date":1234567890}`,id,peer),400)
 bot("setChatPermissions",fmt.Sprintf(`{"chat_id":%d,"permissions":{"can_send_photos":true}}`,id),400)
}

func TestSharedModerationRollback(t *testing.T){
 db:=filepath.Join(t.TempDir(),"moderation.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,token:=addBot(t,h,"Second","moderation_bot")
 owner:=createAccount(t,h,"Owner")
 peer:=createAccount(t,h,"Peer")
 id:=createGroupFixture(t,h,owner,"supergroup")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d",child)
 for _,uid:=range []int64{owner,peer}{sharedGroupPost(t,h,fmt.Sprintf("%s/users/%d/attach",scoped,uid),`{"source_bot_id":123456}`,200)}
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member"}`,peer),200)
 sharedGroupPost(t,h,path+"/attach",fmt.Sprintf(`{"bot_id":%d}`,child),200)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_restrict_members":true}}`,child),200)
 body:=fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,peer)
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_moderation BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST","/bot"+token+"/banChatMember",body,"");code!=503{t.Fatal(code)}
 if h.groups[id].Members[peer].Status!="member"||h.registry.bots[child].groups[id].Members[peer].Status!="member"{t.Fatal("partial ban")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_moderation");err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST","/bot"+token+"/banChatMember",body,"");code!=200{t.Fatal(code)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 if h.groups[id].Members[peer].Status!="kicked"||h.registry.bots[child].groups[id].Members[peer].Status!="kicked"{t.Fatal("lost shared moderation")}
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"denied"}`,peer),403)
}
