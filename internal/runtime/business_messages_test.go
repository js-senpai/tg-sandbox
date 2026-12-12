package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func setupBusinessChat(t *testing.T,h *server)(string,int64,int64){
 t.Helper()
 owner:=createAccount(t,h,"Owner")
 peer:=createAccount(t,h,"Customer")
 call(t,h,"POST",businessPath+"eligibility",`{"enabled":true}`,controlKey)
 call(t,h,"POST",businessPath+"accounts",fmt.Sprintf(`{"user_id":%d,"enabled":true}`,owner),controlKey)
 code,res:=call(t,h,"POST",businessPath+"connections",fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{"can_reply":true}}`,owner),controlKey)
 if code!=200{t.Fatal(code,res)}
 return res["result"].(map[string]any)["id"].(string),owner,peer
}
func TestBusinessMessagingWindow(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 cid,owner,peer:=setupBusinessChat(t,h)
 selectChat:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"enabled":true}`,cid,peer)
 inbound:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"text":"Hello"}`,cid,peer)
 reply:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"text":"Welcome"}`,cid,peer)
 if code,_:=call(t,h,"POST",businessPath+"messages",inbound,controlKey);code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"chats",selectChat,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",reply,"");code!=403{t.Fatal(code)}
 call(t,h,"POST",botPath+"getUpdates",`{"offset":2,"allowed_updates":["business_message"]}`,"")
 if code,res:=call(t,h,"POST",businessPath+"messages",inbound,controlKey);code!=200||res["result"].(map[string]any)["business_connection_id"]!=cid{t.Fatal(code,res)}
 _,res:=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates:=res["result"].([]any)
 if len(updates)!=1||updates[0].(map[string]any)["business_message"].(map[string]any)["text"]!="Hello"{t.Fatal(res)}
 code,res:=call(t,h,"POST",botPath+"sendMessage",reply,"")
 if code!=200{t.Fatal(code,res)}
 m:=res["result"].(map[string]any)
 if m["from"].(map[string]any)["id"]!=float64(owner)||m["sender_business_bot"].(map[string]any)["id"]!=float64(123456){t.Fatal(m)}
 _,res=call(t,h,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=0{t.Fatal("ordinary history leaked",res)}
 _,res=call(t,h,"GET",businessPath+"messages?business_connection_id="+cid,"",controlKey)
 if len(res["result"].([]any))!=2{t.Fatal(res)}
 if code,_:=call(t,h,"POST",businessPath+"clock",`{"advance_seconds":86399}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",reply,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"clock",`{"advance_seconds":1}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",reply,"");code!=403{t.Fatal(code)}
 call(t,h,"POST",businessPath+"messages",inbound,controlKey)
 if code,_:=call(t,h,"POST",botPath+"sendMessage",reply,"");code!=200{t.Fatal(code)}
 call(t,h,"POST",businessPath+"connections",fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{}}`,owner),controlKey)
 if code,_:=call(t,h,"POST",botPath+"sendMessage",reply,"");code!=403{t.Fatal(code)}
}
func TestBusinessMessagingRestartIsolation(t *testing.T){
 path:=filepath.Join(t.TempDir(),"business.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 cid,owner,peer:=setupBusinessChat(t,h)
 selection:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"enabled":true}`,cid,peer)
 msg:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"text":"Customer"}`,cid,peer)
 if code,_:=call(t,h,"POST",businessPath+"chats",selection,controlKey);code!=200{t.Fatal(code)}
 call(t,h,"POST",botPath+"getUpdates",`{"offset":2,"allowed_updates":["message"]}`,"")
 if code,_:=call(t,h,"POST",businessPath+"messages",msg,controlKey);code!=200{t.Fatal(code)}
 call(t,h,"POST",businessPath+"clock",`{"advance_seconds":86400}`,controlKey)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 if code,_:=call(t,h,"POST",botPath+"sendMessage",msg,"");code!=403{t.Fatal(code)}
 _,res:=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 _,res=call(t,h,"GET",businessPath+"messages?business_connection_id="+cid,"",controlKey)
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 _,token:=addBot(t,h,"Other","other_msg_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/sendMessage",msg,"");code!=400{t.Fatal(code)}
 call(t,h,"POST",businessPath+"accounts",fmt.Sprintf(`{"user_id":%d,"enabled":false}`,owner),controlKey)
 if code,_:=call(t,h,"POST",businessPath+"messages",msg,controlKey);code!=403{t.Fatal(code)}
}
