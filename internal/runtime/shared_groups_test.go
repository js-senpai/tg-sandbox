package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)
func sharedGroupPost(t *testing.T,h *server,path,body string,want int)map[string]any{
 t.Helper()
 code,res:=call(t,h,"POST",path,body,controlKey)
 if code!=want{t.Fatal(path,code,res,want)}
 return res
}
func TestSharedGroupHistoryAndDelivery(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 child,token:=addBot(t,h,"Second","second_group_bot")
 owner:=createAccount(t,h,"Owner")
 peer:=createAccount(t,h,"Peer")
 id:=createGroupFixture(t,h,owner,"supergroup")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d",child)
 attach:=fmt.Sprintf(`{"bot_id":%d}`,child)
 sharedGroupPost(t,h,path+"/attach",attach,409)
 for _,uid:=range []int64{owner,peer}{
  sharedGroupPost(t,h,fmt.Sprintf("%s/users/%d/attach",scoped,uid),`{"source_bot_id":123456}`,200)
 }
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member"}`,peer),200)
 first:=sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"Before attach"}`,peer),200)
 sharedGroupPost(t,h,path+"/attach",attach,200)
 sharedGroupPost(t,h,path+"/attach",attach,200)
 childPath:=fmt.Sprintf("%s/groups/%d",scoped,id)
 _,res:=call(t,h,"GET",fmt.Sprintf("%s/messages?chat_id=%d",scoped,id),"",controlKey)
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["message_id"]!=first["result"].(map[string]any)["message_id"]{t.Fatal(res)}
 _,res=call(t,h,"POST","/bot"+token+"/getUpdates",`{}`,"")
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["my_chat_member"]==nil{t.Fatal("unexpected replay",res)}
 // Acknowledge preexisting queues and use a different privacy filter per bot.
 call(t,h,"POST",botPath+"getUpdates",`{"offset":999}`,"")
 call(t,h,"POST","/bot"+token+"/getUpdates",`{"offset":999}`,"")
 sharedGroupPost(t,h,scoped+"/groups/privacy",`{"enabled":true}`,200)
 sharedGroupPost(t,h,childPath+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"Ordinary text"}`,peer),200)
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"/start@second_group_bot"}`,peer),200)
 _,res=call(t,h,"POST",botPath+"getUpdates",`{}`,"")
 if len(res["result"].([]any))!=2{t.Fatal(res)}
 _,res=call(t,h,"POST","/bot"+token+"/getUpdates",`{}`,"")
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 code,res:=call(t,h,"POST","/bot"+token+"/sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"Bot response"}`,id),"")
 if code!=200{t.Fatal(code,res)}
 _,res=call(t,h,"POST",botPath+"getUpdates",`{}`,"")
 if len(res["result"].([]any))!=2{t.Fatal("bot-to-bot echo",res)}
 _,res=call(t,h,"POST",botPath+"getChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,child),"")
 if res["result"].(map[string]any)["user"].(map[string]any)["is_bot"]!=true{t.Fatal(res)}
 _,res=call(t,h,"GET",fmt.Sprintf("/sandbox/v1/messages?chat_id=%d",id),"",controlKey)
 _,other:=call(t,h,"GET",fmt.Sprintf("%s/messages?chat_id=%d",scoped,id),"",controlKey)
 if fmt.Sprint(res)!=fmt.Sprint(other)||len(res["result"].([]any))!=4{t.Fatal(res,other)}
 sharedGroupPost(t,h,childPath+"/members",fmt.Sprintf(`{"user_id":%d,"status":"left"}`,peer),200)
 sharedGroupPost(t,h,path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"denied"}`,peer),403)
 sharedGroupPost(t,h,path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"left"}`,child),200)
 if code,_:=call(t,h,"POST","/bot"+token+"/sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"denied"}`,id),"");code!=403{t.Fatal(code)}
}
func TestSharedGroupAtomicRestart(t *testing.T){
 db:=filepath.Join(t.TempDir(),"shared-groups.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,_:=addBot(t,h,"Second","persist_group_bot")
 owner:=createAccount(t,h,"Owner")
 id:=createGroupFixture(t,h,owner,"group")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d",child)
 sharedGroupPost(t,h,fmt.Sprintf("%s/users/%d/attach",scoped,owner),`{"source_bot_id":123456}`,200)
 sharedGroupPost(t,h,path+"/attach",fmt.Sprintf(`{"bot_id":%d}`,child),200)
 b:=h.registry.bots[child]
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_shared_group BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 body:=fmt.Sprintf(`{"user_id":%d,"text":"shared"}`,owner)
 sharedGroupPost(t,h,path+"/messages",body,503)
 if len(h.messages)!=0||len(b.messages)!=0||len(h.updates)!=0||h.nextMessage!=0||b.nextMessage!=0{t.Fatal("partial mutation")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_shared_group");err!=nil{t.Fatal(err)}
 sharedGroupPost(t,h,path+"/messages",body,200)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 b=h.registry.bots[child]
 if len(h.messages)!=1||len(b.messages)!=1||h.messages[0].ID!=b.messages[0].ID{t.Fatal("history lost")}
 if _,ok:=b.groups[id];!ok{t.Fatal("group lost")}
 sharedGroupPost(t,h,fmt.Sprintf("%s/groups/%d/messages",scoped,id),body,200)
 if len(h.messages)!=2||len(b.messages)!=2||h.messages[1].ID!=b.messages[1].ID{t.Fatal("history diverged")}
}
