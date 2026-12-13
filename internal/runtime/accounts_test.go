package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func createAccount(t *testing.T,h *server,name string)int64{
 t.Helper()
 code,res:=call(t,h,"POST","/sandbox/v1/users",fmt.Sprintf(`{"first_name":%q,"is_premium":true,"language_code":"en"}`,name),controlKey)
 if code!=200{t.Fatal(code,res)}
 return int64(res["result"].(map[string]any)["user"].(map[string]any)["id"].(float64))
}
func TestVirtualAccountsPrivateChats(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 alice:=createAccount(t,h,"Alice");bob:=createAccount(t,h,"Bob")
 if alice==bob||alice==100001||bob==100001{t.Fatal(alice,bob)}
 if code,_:=call(t,h,"GET","/sandbox/v1/users","","");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"premature"}`,alice),"");code!=403{t.Fatal(code)}
 for _,id:=range []int64{alice,bob}{
  code,res:=call(t,h,"POST",controlPath,fmt.Sprintf(`{"user_id":%d,"text":"/start"}`,id),controlKey)
  if code!=200{t.Fatal(code,res)}
  m:=res["result"].(map[string]any)
  if m["chat"].(map[string]any)["id"]!=float64(id)||m["from"].(map[string]any)["is_premium"]!=true{t.Fatal(m)}
 }
 _,res:=call(t,h,"POST",botPath+"getUpdates","{}","")
 u:=res["result"].([]any);if len(u)!=2{t.Fatal(res)}
 for _,id:=range []int64{alice,bob}{
  code,res:=call(t,h,"POST",botPath+"sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"Choose","reply_markup":{"inline_keyboard":[[{"text":"OK","callback_data":"ok"}]]}}`,id),"")
  if code!=200{t.Fatal(code,res)}
  mid:=int64(res["result"].(map[string]any)["message_id"].(float64))
  code,res=call(t,h,"POST",clickPath,fmt.Sprintf(`{"message_id":%d,"row":0,"column":0}`,mid),controlKey)
  if code!=200||res["result"].(map[string]any)["from"].(map[string]any)["id"]!=float64(id){t.Fatal(code,res)}
  _,res=call(t,h,"GET",fmt.Sprintf("%s?chat_id=%d",controlPath,id),"",controlKey)
  if len(res["result"].([]any))!=2{t.Fatal(res)}
 }
}
func TestAccountSettingsAndRestart(t *testing.T){
 path:=filepath.Join(t.TempDir(),"accounts.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 id:=createAccount(t,h,"Alice")
 call(t,h,"POST",controlPath,fmt.Sprintf(`{"user_id":%d,"text":"hello"}`,id),controlKey)
 settings:=fmt.Sprintf("/sandbox/v1/users/%d/settings",id)
 code,res:=call(t,h,"POST",settings,`{"blocked":true,"is_premium":false}`,controlKey)
 if code!=200{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",fmt.Sprintf(`{"chat_id":%d,"text":"blocked"}`,id),"");code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",controlPath,fmt.Sprintf(`{"user_id":%d,"text":"blocked"}`,id),controlKey);code!=403{t.Fatal(code)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,res=call(t,h,"GET","/sandbox/v1/users","",controlKey)
 list:=res["result"].([]any);if len(list)!=2||list[1].(map[string]any)["blocked"]!=true{t.Fatal(res)}
 if code,_:=call(t,h,"POST",settings,`{"blocked":false}`,controlKey);code!=200{t.Fatal(code)}
 code,res=call(t,h,"POST",controlPath,fmt.Sprintf(`{"user_id":%d,"text":"back"}`,id),controlKey)
 if code!=200{t.Fatal(code,res)}
 if res["result"].(map[string]any)["from"].(map[string]any)["is_premium"]==true{t.Fatal(res)}
 if next:=createAccount(t,h,"Bob");next<=id{t.Fatal(next,id)}
}
