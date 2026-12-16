package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func TestBusinessMessageMutations(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 cid,owner,peer:=setupBusinessChat(t,h)
 selectBody:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"enabled":true}`,cid,peer)
 text:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"text":"Hello"}`,cid,peer)
 call(t,h,"POST",businessPath+"chats",selectBody,controlKey)
 if code,_:=call(t,h,"POST",businessPath+"messages",text,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",text,"");code!=200{t.Fatal(code)}
 read:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"message_id":1}`,cid,peer)
 edit:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"message_id":2,"text":"Edited"}`,cid,peer)
 del:=fmt.Sprintf(`{"business_connection_id":%q,"message_ids":[1,2]}`,cid)
 if code,_:=call(t,h,"POST",botPath+"readBusinessMessage",read,"");code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"deleteBusinessMessages",del,"");code!=403{t.Fatal(code)}
 rights:=fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{"can_reply":true,"can_read_messages":true,"can_delete_sent_messages":true}}`,owner)
 if code,_:=call(t,h,"POST",businessPath+"connections",rights,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"readBusinessMessage",read,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"deleteBusinessMessages",del,"");code!=403{t.Fatal(code)}
 call(t,h,"POST",botPath+"getUpdates",`{"offset":100,"allowed_updates":["edited_business_message","deleted_business_messages"]}`,"")
 if code,res:=call(t,h,"POST",botPath+"editMessageText",edit,"");code!=200||res["result"].(map[string]any)["text"]!="Edited"{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",botPath+"editMessageText",edit,"");code!=400{t.Fatal(code)}
 peerEdit:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"message_id":1,"text":"Corrected"}`,cid,peer)
 if code,_:=call(t,h,"POST",botPath+"editMessageText",peerEdit,"");code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"edit",peerEdit,controlKey);code!=200{t.Fatal(code)}
 _,res:=call(t,h,"GET",businessPath+"reads?business_connection_id="+cid,"",controlKey)
 if len(res["result"].([]any))!=1||res["result"].([]any)[0]!=float64(1){t.Fatal(res)}
 if code,_:=call(t,h,"POST",botPath+"deleteBusinessMessages",fmt.Sprintf(`{"business_connection_id":%q,"message_ids":[2]}`,cid),"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"delete",fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"message_ids":[1]}`,cid,peer),controlKey);code!=200{t.Fatal(code)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 u:=res["result"].([]any)
 if len(u)!=2||u[0].(map[string]any)["edited_business_message"].(map[string]any)["text"]!="Corrected"||u[1].(map[string]any)["deleted_business_messages"].(map[string]any)["message_ids"].([]any)[0]!=float64(1){t.Fatal(res)}
 _,res=call(t,h,"GET",businessPath+"messages?business_connection_id="+cid,"",controlKey)
 if len(res["result"].([]any))!=0{t.Fatal(res)}
}
func TestBusinessMutationPersistenceAndLimits(t *testing.T){
 path:=filepath.Join(t.TempDir(),"mutations.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 cid,owner,peer:=setupBusinessChat(t,h)
 call(t,h,"POST",businessPath+"chats",fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"enabled":true}`,cid,peer),controlKey)
 rights:=fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{"can_reply":true,"can_read_messages":true,"can_delete_all_messages":true}}`,owner)
 if code,_:=call(t,h,"POST",businessPath+"connections",rights,controlKey);code!=200{t.Fatal(code)}
 msg:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"text":"Incoming"}`,cid,peer)
 call(t,h,"POST",businessPath+"messages",msg,controlKey)
 read:=fmt.Sprintf(`{"business_connection_id":%q,"chat_id":%d,"message_id":1}`,cid,peer)
 if code,_:=call(t,h,"POST",botPath+"readBusinessMessage",read,"");code!=200{t.Fatal(code)}
 call(t,h,"POST",businessPath+"clock",`{"advance_seconds":86400}`,controlKey)
 if code,_:=call(t,h,"POST",botPath+"readBusinessMessage",read,"");code!=403{t.Fatal(code)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,res:=call(t,h,"GET",businessPath+"reads?business_connection_id="+cid,"",controlKey)
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 del:=fmt.Sprintf(`{"business_connection_id":%q,"message_ids":[1]}`,cid)
 call(t,h,"POST",businessPath+"clock",`{"advance_seconds":86400}`,controlKey)
 if code,_:=call(t,h,"POST",botPath+"deleteBusinessMessages",del,"");code!=400{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"deleteBusinessMessages",fmt.Sprintf(`{"business_connection_id":%q,"message_ids":[1,1]}`,cid),"");code!=400{t.Fatal(code)}
}
