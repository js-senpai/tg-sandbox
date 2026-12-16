package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)
func TestGroupMessageLifecycle(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 owner:=createAccount(t,h,"Owner")
 id:=createGroupFixture(t,h,owner,"supergroup")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 inject:=func(text string)int64{res:=sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":%q}`,owner,text),200);return int64(res["result"].(map[string]any)["message_id"].(float64))}
 incoming:=inject("old")
 body:=fmt.Sprintf(`{"chat_id":%d,"message_id":%d}`,id,incoming)
 bot("deleteMessage",body,403)
 bot("editMessageText",fmt.Sprintf(`{"chat_id":%d,"message_id":%d,"text":"wrong"}`,id,incoming),403)
 sharedGroupPost(t,h,path+"/edit",fmt.Sprintf(`{"user_id":%d,"message_id":%d,"text":"/start"}`,owner,incoming),200)
 updates:=bot("getUpdates",`{}`,200)["result"].([]any)
 if len(updates)!=2||updates[0].(map[string]any)["message"].(map[string]any)["text"]!="old"||updates[1].(map[string]any)["edited_message"].(map[string]any)["text"]!="/start"{t.Fatal(updates)}
 bot("getUpdates",`{"offset":999,"allowed_updates":["message"]}`,200)
 sharedGroupPost(t,h,path+"/edit",fmt.Sprintf(`{"user_id":%d,"message_id":%d,"text":"filtered"}`,owner,incoming),200)
 if len(bot("getUpdates",`{}`,200)["result"].([]any))!=0{t.Fatal("edit filter ignored")}
 own:=bot("sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"reply"}`,id),200)["result"].(map[string]any)["message_id"].(float64)
 edit:=fmt.Sprintf(`{"chat_id":%d,"message_id":%d,"text":"changed"}`,id,int64(own))
 if bot("editMessageText",edit,200)["result"].(map[string]any)["text"]!="changed"{t.Fatal("edit lost")}
 bot("editMessageText",edit,400)
 bot("deleteMessage",fmt.Sprintf(`{"chat_id":%d,"message_id":%d}`,id,int64(own)),200)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator","rights":{"can_delete_messages":true}}`,h.bot.ID),200)
 other:=inject("second")
 bot("deleteMessages",fmt.Sprintf(`{"chat_id":%d,"message_ids":[%d,99999]}`,id,incoming),400)
 if len(groupHistory(h,id))!=2{t.Fatal("partial batch")}
 bot("deleteMessages",fmt.Sprintf(`{"chat_id":%d,"message_ids":[%d,%d]}`,id,incoming,other),200)
 if len(groupHistory(h,id))!=0{t.Fatal("history not removed")}
}
func TestSharedGroupMessageMutationRollback(t *testing.T){
 db:=filepath.Join(t.TempDir(),"group-edit.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 owner:=createAccount(t,h,"Owner")
 child,token:=addBot(t,h,"Second","second_edit_bot")
 id:=createGroupFixture(t,h,owner,"group")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 sharedGroupPost(t,h,fmt.Sprintf("/sandbox/v1/bots/%d/users/%d/attach",child,owner),`{"source_bot_id":123456}`,200)
 sharedGroupPost(t,h,path+"/attach",fmt.Sprintf(`{"bot_id":%d}`,child),200)
 code,res:=call(t,h,"POST","/bot"+token+"/sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"original"}`,id),"")
 if code!=200{t.Fatal(code,res)}
 mid:=int64(res["result"].(map[string]any)["message_id"].(float64))
 edit:=fmt.Sprintf(`{"chat_id":%d,"message_id":%d,"text":"edited"}`,id,mid)
 if code,_:=call(t,h,"POST",botPath+"editMessageText",edit,"");code!=403{t.Fatal(code)}
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_shared_edit BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST","/bot"+token+"/editMessageText",edit,"");code!=503{t.Fatal(code)}
 if groupHistory(h,id)[0].Text!="original"||groupHistory(h.registry.bots[child],id)[0].Text!="original"{t.Fatal("partial edit")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_shared_edit");err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST","/bot"+token+"/editMessageText",edit,"");code!=200{t.Fatal(code)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 if groupHistory(h,id)[0].Text!="edited"||groupHistory(h.registry.bots[child],id)[0].Text!="edited"{t.Fatal("edit lost")}
}
