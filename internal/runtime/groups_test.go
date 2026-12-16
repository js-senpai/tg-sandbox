package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

const groupsPath="/sandbox/v1/groups"
func createGroupFixture(t *testing.T,h *server,owner int64,kind string)int64{
 t.Helper()
 code,res:=call(t,h,"POST",groupsPath,fmt.Sprintf(`{"title":"Test Group","type":%q,"owner_id":%d}`,kind,owner),controlKey)
 if code!=200{t.Fatal(code,res)}
 chat:=res["result"].(map[string]any)["chat"].(map[string]any)
 id:=int64(chat["id"].(float64))
 if id>=0||chat["type"]!=kind||chat["title"]!="Test Group"{t.Fatal(chat)}
 return id
}
func TestGroupMembershipAndMessages(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 owner:=createAccount(t,h,"Owner")
 peer:=createAccount(t,h,"Member")
 if code,_:=call(t,h,"POST",groupsPath,`{}`,"");code!=401{t.Fatal(code)}
 id:=createGroupFixture(t,h,owner,"supergroup")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 body:=fmt.Sprintf(`{"chat_id":%d}`,id)
 code,res:=call(t,h,"POST",botPath+"getChat",body,"")
 if code!=200||res["result"].(map[string]any)["title"]!="Test Group"{t.Fatal(code,res)}
 if code,res=call(t,h,"POST",botPath+"getChatMemberCount",body,"");code!=200||res["result"]!=float64(2){t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"hello"}`,peer),controlKey);code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"administrator"}`,peer),controlKey);code!=200{t.Fatal(code)}
 code,res=call(t,h,"POST",botPath+"getChatMember",fmt.Sprintf(`{"chat_id":%d,"user_id":%d}`,id,peer),"")
 if code!=200||res["result"].(map[string]any)["status"]!="administrator"{t.Fatal(code,res)}
 code,res=call(t,h,"POST",botPath+"getChatAdministrators",body,"")
 if code!=200||len(res["result"].([]any))!=2{t.Fatal(code,res)}
 if code,res=call(t,h,"POST",path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"/start"}`,peer),controlKey);code!=200{t.Fatal(code,res)}
 if code,res=call(t,h,"POST",botPath+"sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"Group answer","reply_parameters":{"message_id":1}}`,id),"");code!=200{t.Fatal(code,res)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates:=res["result"].([]any)
 if len(updates)!=1||updates[0].(map[string]any)["message"].(map[string]any)["chat"].(map[string]any)["id"]!=float64(id){t.Fatal(res)}
 if h.accounts[peer].Started{t.Fatal("group contact must not start private chat")}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"private"}`,peer),"");code!=403{t.Fatal(code)}
 _,res=call(t,h,"GET",fmt.Sprintf("/sandbox/v1/messages?chat_id=%d",id),"",controlKey)
 if len(res["result"].([]any))!=2{t.Fatal(res)}
 _,token:=addBot(t,h,"Other","other_group_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/getChat",body,"");code!=400{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"left"}`,h.bot.ID),controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"not joined"}`,id),"");code!=403{t.Fatal(code)}
}
func TestGroupPermissionsAndPersistence(t *testing.T){
 db:=filepath.Join(t.TempDir(),"groups.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 owner:=createAccount(t,h,"Owner")
 peer:=createAccount(t,h,"Member")
 id:=createGroupFixture(t,h,owner,"group")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 if code,_:=call(t,h,"POST",path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member","can_send_messages":false}`,peer),controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"muted"}`,peer),controlKey);code!=403{t.Fatal(code)}
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_group BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST",path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member","can_send_messages":true}`,peer),controlKey);code!=503{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"still muted"}`,peer),controlKey);code!=403{t.Fatal(code)}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_group");err!=nil{t.Fatal(err)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 if code,_:=call(t,h,"POST",path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"still muted"}`,peer),controlKey);code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"member","can_send_messages":true}`,peer),controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"allowed"}`,peer),controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/members",fmt.Sprintf(`{"user_id":%d,"status":"left"}`,owner),controlKey);code!=400{t.Fatal(code)}
}
