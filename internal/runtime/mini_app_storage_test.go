package runtime

import (
 "fmt"
 "path/filepath"
 "strings"
 "testing"
)

func TestMiniAppCloudStorage(t *testing.T){
 db:=filepath.Join(t.TempDir(),"cloud-storage.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,_:=addBot(t,h,"Storage","storage_fixture_bot")
 uid:=createAccount(t,h,"Storage User")
 other:=createAccount(t,h,"Other User")
 path:="/sandbox/v1/mini-app/storage"
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d/mini-app/storage",child)
 dest:="http://127.0.0.1:3000/app"
 op:=func(route string,user int64,fields string,want int)any{
  t.Helper()
  code,res:=call(t,h,"POST",route,fmt.Sprintf(`{"user_id":%d,"url":%q,%s}`,user,dest,fields),controlKey)
  if code!=want{t.Fatal(code,res,want)}
  return res["result"]
 }
 if code,_:=call(t,h,"POST",path,`{}`,"");code!=401{t.Fatal(code)}
 op(path,uid,`"operation":"get_keys"`,403)
 sharedGroupPost(t,h,miniAllowPath,`{"url":"http://127.0.0.1:3000/app"}`,200)
 op(path,uid,`"operation":"set","key":"answer","value":"42"`,200)
 op(path,uid,`"operation":"set","key":"empty","value":""`,200)
 if got:=op(path,uid,`"operation":"get","keys":["answer","empty","absent"]`,200).(map[string]any);got["answer"]!="42"||got["empty"]!=""||got["absent"]!=""{t.Fatal(got)}
 if got:=op(path,other,`"operation":"get_keys"`,200).([]any);len(got)!=0{t.Fatal(got)}
 for _,bad:=range []string{`"operation":"set","key":"a/b","value":"x"`,`"operation":"get","keys":["answer","answer"]`,`"operation":"set","key":"a"`,`"operation":"get_keys","key":"a"`,fmt.Sprintf(`"operation":"set","key":"a","value":%q`,strings.Repeat("x",4097))}{op(path,uid,bad,400)}
 sharedGroupPost(t,h,fmt.Sprintf("/sandbox/v1/bots/%d/users/%d/attach",child,uid),`{"source_bot_id":123456}`,200)
 op(scoped,uid,`"operation":"get_keys"`,403)
 sharedGroupPost(t,h,fmt.Sprintf("/sandbox/v1/bots/%d/mini-app/allow",child),`{"url":"http://127.0.0.1:3000/app"}`,200)
 if got:=op(scoped,uid,`"operation":"get_keys"`,200).([]any);len(got)!=0{t.Fatal(got)}
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_cloud BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 op(path,uid,`"operation":"remove","keys":["answer","empty"]`,503)
 if got:=op(path,uid,`"operation":"get_keys"`,200).([]any);len(got)!=2{t.Fatal(got)}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_cloud");err!=nil{t.Fatal(err)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 op(path,uid,`"operation":"get_keys"`,403)
 sharedGroupPost(t,h,miniAllowPath,`{"url":"http://127.0.0.1:3000/app"}`,200)
 if got:=op(path,uid,`"operation":"get","keys":["answer"]`,200).(map[string]any);got["answer"]!="42"{t.Fatal(got)}
 op(path,uid,`"operation":"remove","keys":["answer","empty"]`,200)
 if got:=op(path,uid,`"operation":"get_keys"`,200).([]any);len(got)!=0{t.Fatal(got)}
 if h.accounts[uid].Started||len(h.messages)!=0||len(h.updates)!=0{t.Fatal("storage must not create chat contact")}
}
