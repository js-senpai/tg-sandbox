package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

const businessPath="/sandbox/v1/business/"
func TestBusinessConnectionLifecycle(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 id:=createAccount(t,h,"Business Owner")
 account:=fmt.Sprintf(`{"user_id":%d,"enabled":true}`,id)
 connect:=fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{"can_reply":true}}`,id)
 if code,_:=call(t,h,"POST",businessPath+"eligibility",`{"enabled":true}`,"");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"connections",connect,controlKey);code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"eligibility",`{"enabled":true}`,controlKey);code!=200{t.Fatal(code)}
 if code,res:=call(t,h,"GET",botPath+"getMe","","");code!=200||res["result"].(map[string]any)["can_connect_to_business"]!=true{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",businessPath+"connections",connect,controlKey);code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"accounts",account,controlKey);code!=200{t.Fatal(code)}
 code,res:=call(t,h,"POST",businessPath+"connections",connect,controlKey)
 if code!=200{t.Fatal(code,res)}
 c:=res["result"].(map[string]any);cid:=c["id"].(string)
 if c["user_chat_id"]!=float64(id)||c["is_enabled"]!=true||c["rights"].(map[string]any)["can_reply"]!=true{t.Fatal(c)}
 body:=fmt.Sprintf(`{"business_connection_id":%q}`,cid)
 if code,res=call(t,h,"POST",botPath+"getBusinessConnection",body,"");code!=200||res["result"].(map[string]any)["id"]!=cid{t.Fatal(code,res)}
 _,token:=addBot(t,h,"Other","other_business_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/getBusinessConnection",body,"");code!=400{t.Fatal(code)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 u:=res["result"].([]any)
 if len(u)!=1||u[0].(map[string]any)["business_connection"].(map[string]any)["is_enabled"]!=true{t.Fatal(res)}
 if code,_:=call(t,h,"POST",businessPath+"connections",connect,controlKey);code!=200{t.Fatal(code)}
 _,res=call(t,h,"POST",botPath+"getUpdates",`{"offset":2,"allowed_updates":["business_connection"]}`,"")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 if code,_:=call(t,h,"POST",businessPath+"connections",fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{"can_reply":false,"can_read_messages":true}}`,id),controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",businessPath+"eligibility",`{"enabled":false}`,controlKey);code!=200{t.Fatal(code)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 u=res["result"].([]any)
 if len(u)!=2||u[0].(map[string]any)["business_connection"].(map[string]any)["rights"].(map[string]any)["can_read_messages"]!=true||u[1].(map[string]any)["business_connection"].(map[string]any)["is_enabled"]!=false{t.Fatal(res)}
 if code,res=call(t,h,"POST",botPath+"getBusinessConnection",body,"");code!=200||res["result"].(map[string]any)["is_enabled"]!=false{t.Fatal(code,res)}
}
func TestBusinessConnectionPersistenceAndFilters(t *testing.T){
 path:=filepath.Join(t.TempDir(),"business.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 id:=createAccount(t,h,"Owner")
 call(t,h,"POST",businessPath+"eligibility",`{"enabled":true}`,controlKey)
 call(t,h,"POST",businessPath+"accounts",fmt.Sprintf(`{"user_id":%d,"enabled":true}`,id),controlKey)
 call(t,h,"POST",botPath+"getUpdates",`{"allowed_updates":["message"]}`,"")
 code,res:=call(t,h,"POST",businessPath+"connections",fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{}}`,id),controlKey)
 if code!=200{t.Fatal(code,res)}
 cid:=res["result"].(map[string]any)["id"].(string)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 body:=fmt.Sprintf(`{"business_connection_id":%q}`,cid)
 if code,res=call(t,h,"POST",botPath+"getBusinessConnection",body,"");code!=200||res["result"].(map[string]any)["is_enabled"]!=true{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",businessPath+"accounts",fmt.Sprintf(`{"user_id":%d,"enabled":false}`,id),controlKey);code!=200{t.Fatal(code)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 if code,_:=call(t,h,"POST",businessPath+"connections",fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{"unsupported":true}}`,id),controlKey);code!=400{t.Fatal(code)}
 if code,res=call(t,h,"POST",botPath+"getBusinessConnection",body,"");code!=200||res["result"].(map[string]any)["is_enabled"]!=false{t.Fatal(code,res)}
}
