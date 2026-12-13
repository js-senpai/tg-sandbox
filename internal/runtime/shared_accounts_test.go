package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func scopedUserPath(bot int64)string{return fmt.Sprintf("/sandbox/v1/bots/%d/users",bot)}
func TestSharedAccountMembership(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 child,token:=addBot(t,h,"Support","support_test_bot")
 path:=scopedUserPath(child)
 alice:=createAccount(t,h,"Alice")
 code,res:=call(t,h,"POST",path,`{"first_name":"Bob"}`,controlKey)
 if code!=200{t.Fatal(code,res)}
 bob:=int64(res["result"].(map[string]any)["user"].(map[string]any)["id"].(float64))
 if alice==bob{t.Fatal("global ID collision",alice,bob)}
 attach:=fmt.Sprintf("%s/%d/attach",path,alice)
 if code,_:=call(t,h,"POST",attach,`{"source_bot_id":123456}`,"");code!=401{t.Fatal(code)}
 if code,res=call(t,h,"POST",attach,`{"source_bot_id":123456}`,controlKey);code!=200||res["result"].(map[string]any)["started"]!=false{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",attach,`{"source_bot_id":123456}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/bot"+token+"/sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"early"}`,alice),"");code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",fmt.Sprintf("/sandbox/v1/bots/%d/messages",child),fmt.Sprintf(`{"user_id":%d,"text":"child"}`,alice),controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",fmt.Sprintf("%s/%d/settings",path,alice),`{"blocked":true,"is_premium":false}`,controlKey);code!=200{t.Fatal(code)}
 _,res=call(t,h,"GET","/sandbox/v1/users","",controlKey)
 a:=res["result"].([]any)[1].(map[string]any)
 if a["blocked"]!=false||a["started"]!=false||a["user"].(map[string]any)["is_premium"]==true{t.Fatal(a)}
 if code,_:=call(t,h,"POST",controlPath,fmt.Sprintf(`{"user_id":%d,"text":"root"}`,alice),controlKey);code!=200{t.Fatal(code)}
 _,res=call(t,h,"POST","/bot"+token+"/getUpdates","{}","")
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 if code,_:=call(t,h,"POST",path,`{"first_name":"Duplicate","username":"unique_test"}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/sandbox/v1/users",`{"first_name":"Duplicate","username":"UNIQUE_TEST"}`,controlKey);code!=400{t.Fatal(code)}
}
func TestSharedAccountRestartAndStale(t *testing.T){
 path:=filepath.Join(t.TempDir(),"shared.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,_:=addBot(t,h,"Support","support_test_bot")
 alice:=createAccount(t,h,"Alice")
 attach:=fmt.Sprintf("%s/%d/attach",scopedUserPath(child),alice)
 if code,_:=call(t,h,"POST",attach,`{"source_bot_id":123456}`,controlKey);code!=200{t.Fatal(code)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 stale,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer stale.Close()
 settings:=fmt.Sprintf("%s/%d/settings",scopedUserPath(child),alice)
 if code,_:=call(t,h,"POST",settings,`{"is_premium":false}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,stale,"POST",settings,`{"is_premium":false}`,controlKey);code!=503{t.Fatal(code)}
 _,res:=call(t,stale,"GET","/sandbox/v1/users","",controlKey)
 if res["result"].([]any)[1].(map[string]any)["user"].(map[string]any)["is_premium"]!=true{t.Fatal(res)}
 fresh,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer fresh.Close()
 for _,p:=range []string{"/sandbox/v1/users",scopedUserPath(child)}{
  _,res=call(t,fresh,"GET",p,"",controlKey)
  a:=res["result"].([]any)[1].(map[string]any)
  if a["user"].(map[string]any)["is_premium"]==true||a["shared_identity"]!=true{t.Fatal(a)}
 }
}
func TestLegacyAccountCollisionNotMerged(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 child,token:=addBot(t,h,"Support","support_test_bot")
 id:=defaultUserID+1
 h.accounts[id]=Account{User:User{ID:id,FirstName:"Legacy A"}}
 h.nextUser=id
 b:=h.registry.byToken(token)
 b.accounts[id]=Account{User:User{ID:id,FirstName:"Legacy B"}}
 b.nextUser=id
 third,_:=addBot(t,h,"Third","third_test_bot")
 attach:=fmt.Sprintf("%s/%d/attach",scopedUserPath(third),id)
 if code,_:=call(t,h,"POST",attach,`{"source_bot_id":123456}`,controlKey);code!=409{t.Fatal(code)}
 if next:=createAccount(t,h,"New");next<=id{t.Fatal(next)}
 _=child
}
