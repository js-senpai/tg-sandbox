package runtime

import (
 "fmt"
 "path/filepath"
 "strings"
 "testing"
)

func TestMiniAppDataServiceMessage(t *testing.T){
 db:=filepath.Join(t.TempDir(),"webapp.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 uid:=createAccount(t,h,"App User")
 path:="/sandbox/v1/mini-app/data"
 body:=fmt.Sprintf(`{"user_id":%d,"data":"hello","button_text":"Open app"}`,uid)
 if code,_:=call(t,h,"POST",path,body,"");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path,body,controlKey);code!=403{t.Fatal(code)}
 sharedGroupPost(t,h,miniAllowPath,`{"url":"http://127.0.0.1:3000/app"}`,200)
 body=fmt.Sprintf(`{"user_id":%d,"url":"http://127.0.0.1:3000/app","data":"hello","button_text":"Open app"}`,uid)
 for _,bad:=range []string{strings.Replace(body,"hello","",1),strings.Replace(body,"hello",strings.Repeat("🚀",1025),1),strings.Replace(body,"/app","/other",1)}{
  if code,_:=call(t,h,"POST",path,bad,controlKey);code==200{t.Fatal("accepted invalid data")}
 }
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_app_data BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 sharedGroupPost(t,h,path,body,503)
 if h.accounts[uid].Started||len(h.messages)!=0||len(h.updates)!=0{t.Fatal("partial data delivery")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_app_data");err!=nil{t.Fatal(err)}
 res:=sharedGroupPost(t,h,path,body,200)["result"].(map[string]any)
 if res["text"]!=nil||res["web_app_data"].(map[string]any)["data"]!="hello"{t.Fatal(res)}
 if !h.accounts[uid].Started{t.Fatal("missing private contact")}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,result:=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates:=result["result"].([]any)
 if len(updates)!=1||updates[0].(map[string]any)["message"].(map[string]any)["web_app_data"].(map[string]any)["button_text"]!="Open app"{t.Fatal(result)}
}
