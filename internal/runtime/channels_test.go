package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func TestChannelPostingAndFilters(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 owner:=createAccount(t,h,"Publisher")
 peer:=createAccount(t,h,"Subscriber")
 id:=createGroupFixture(t,h,owner,"channel")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member"}`,peer),200)
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"not allowed"}`,peer),403)
 send:=fmt.Sprintf(`{"chat_id":%d,"text":"Bot post"}`,id)
 bot("sendMessage",send,403)
 sharedGroupPost(t,h,groupsPath+"/privacy",`{"enabled":true}`,200)
 bot("getUpdates",`{"allowed_updates":["channel_post"]}`,200)
 post:=sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"Announcement"}`,owner),200)["result"].(map[string]any)
 if post["from"]!=nil||post["sender_chat"].(map[string]any)["id"]!=float64(id){t.Fatal(post)}
 mid:=int64(post["message_id"].(float64))
 updates:=bot("getUpdates",`{}`,200)["result"].([]any)
 if len(updates)!=1||updates[0].(map[string]any)["channel_post"]==nil||updates[0].(map[string]any)["message"]!=nil{t.Fatal(updates)}
 bot("getUpdates",`{"offset":999,"allowed_updates":["edited_channel_post"]}`,200)
 sharedGroupPost(t,h,path+"/edit",fmt.Sprintf(`{"user_id":%d,"message_id":%d,"text":"Updated"}`,owner,mid),200)
 updates=bot("getUpdates",`{}`,200)["result"].([]any)
 if len(updates)!=1||updates[0].(map[string]any)["edited_channel_post"].(map[string]any)["text"]!="Updated"{t.Fatal(updates)}
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_post_messages":true}}`,h.bot.ID),200)
 outgoing:=bot("sendMessage",send,200)["result"].(map[string]any)
 if outgoing["from"]!=nil||outgoing["sender_chat"]==nil{t.Fatal(outgoing)}
 edit:=fmt.Sprintf(`{"chat_id":%d,"message_id":%d,"text":"Bot edit"}`,id,mid)
 bot("editMessageText",edit,403)
 bot("deleteMessage",fmt.Sprintf(`{"chat_id":%d,"message_id":%d}`,id,mid),403)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_post_messages":true,"can_edit_messages":true,"can_delete_messages":true}}`,h.bot.ID),200)
 bot("editMessageText",edit,200)
 bot("deleteMessage",fmt.Sprintf(`{"chat_id":%d,"message_id":%d}`,id,mid),200)
 res:=bot("getChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,h.bot.ID),200)
 if res["result"].(map[string]any)["can_post_messages"]!=true||res["result"].(map[string]any)["can_edit_messages"]!=true||res["result"].(map[string]any)["can_send_welcome_messages"]!=false{t.Fatal(res)}
 if len(groupHistory(h,id))!=1{t.Fatal("channel history mismatch")}
}
func TestSharedChannelPersistence(t *testing.T){
 db:=filepath.Join(t.TempDir(),"channel.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,token:=addBot(t,h,"Channel Bot","channel_fixture_bot")
 owner:=createAccount(t,h,"Publisher")
 id:=createGroupFixture(t,h,owner,"channel")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d",child)
 sharedGroupPost(t,h,fmt.Sprintf("%s/users/%d/attach",scoped,owner),`{"source_bot_id":123456}`,200)
 sharedGroupPost(t,h,path+"/attach",fmt.Sprintf(`{"bot_id":%d}`,child),200)
 call(t,h,"POST",botPath+"getUpdates",`{"allowed_updates":["channel_post"]}`,"")
 call(t,h,"POST","/bot"+token+"/getUpdates",`{"offset":999,"allowed_updates":["message"]}`,"")
 body:=fmt.Sprintf(`{"user_id":%d,"text":"Shared post"}`,owner)
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_channel BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 sharedGroupPost(t,h,path+"/messages",body,503)
 if len(groupHistory(h,id))!=0||len(groupHistory(h.registry.bots[child],id))!=0||len(h.updates)!=0{t.Fatal("partial channel post")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_channel");err!=nil{t.Fatal(err)}
 sharedGroupPost(t,h,path+"/messages",body,200)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 b:=h.registry.bots[child]
 if len(groupHistory(h,id))!=1||len(groupHistory(b,id))!=1||len(h.updates)!=1||len(b.updates)!=0{t.Fatal("channel state lost")}
 _,res:=call(t,h,"POST",botPath+"getUpdates",`{}`,"");u:=res["result"].([]any)[0].(map[string]any)["channel_post"].(map[string]any);if u["from"]!=nil||u["sender_chat"]==nil{t.Fatal(u)}
 sharedGroupPost(t,h,fmt.Sprintf("%s/groups/%d/messages",scoped,id),body,200)
 if len(groupHistory(b,id))!=2||len(h.updates)!=2||len(b.updates)!=0{t.Fatal("channel delivery mismatch")}
}
