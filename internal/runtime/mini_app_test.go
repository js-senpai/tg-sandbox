package runtime

import (
 "fmt"
 "net/url"
 "strings"
 "testing"
)

const miniInitPath="/sandbox/v1/mini-app/init-data"
func TestMiniAppInitDataVector(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 body:=`{"user_id":100001,"auth_date":1700000000,"start_param":"local_test"}`
 if code,_:=call(t,h,"POST",miniInitPath,body,"");code!=401{t.Fatal(code)}
 code,res:=call(t,h,"POST",miniInitPath,body,controlKey)
 if code!=200{t.Fatal(code,res)}
 result:=res["result"].(map[string]any)
 raw:=result["init_data"].(string)
 values,err:=url.ParseQuery(raw)
 if err!=nil{t.Fatal(err)}
 if values.Get("hash")!="a77be458d67086f97fdd2a41c885a0a899337162b0254a78a63031fe8fb76684"||values.Get("user")!=`{"id":100001,"first_name":"Test User"}`||values.Get("auth_date")!="1700000000"||values.Get("start_param")!="local_test"||len(values)!=4{t.Fatal(values)}
 if strings.Contains(raw,"local_test&hash")||strings.Contains(raw,h.token){t.Fatal("token exposed")}
 if len(h.messages)!=0||len(h.updates)!=0{t.Fatal("init data must not mutate history")}
 for _,bad:=range []string{`{"user_id":999999}`,`{"user_id":100001,"auth_date":-1}`,`{"user_id":100001,"auth_date":0}`,`{"user_id":100001,"start_param":"a&b"}`,`{"user_id":100001,"token":"real"}`,`{"user_id":100001,"auth_date":253402300800}`}{
  if code,_:=call(t,h,"POST",miniInitPath,bad,controlKey);code!=400{t.Fatal(bad,code)}
 }
}
func TestMiniAppBotScope(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 uid:=createAccount(t,h,"Mini App User")
 child,_:=addBot(t,h,"Mini App Bot","mini_fixture_bot")
 path:=fmt.Sprintf("/sandbox/v1/bots/%d/mini-app/init-data",child)
 body:=fmt.Sprintf(`{"user_id":%d,"auth_date":1700000000}`,uid)
 if code,_:=call(t,h,"POST",path,body,controlKey);code!=400{t.Fatal(code)}
 sharedGroupPost(t,h,fmt.Sprintf("/sandbox/v1/bots/%d/users/%d/attach",child,uid),`{"source_bot_id":123456}`,200)
 code,res:=call(t,h,"POST",miniInitPath,body,controlKey)
 if code!=200{t.Fatal(code,res)}
 root,_:=url.ParseQuery(res["result"].(map[string]any)["init_data"].(string))
 code,res=call(t,h,"POST",path,body,controlKey)
 if code!=200{t.Fatal(code,res)}
 scoped,_:=url.ParseQuery(res["result"].(map[string]any)["init_data"].(string))
 if root.Get("user")!=scoped.Get("user")||root.Get("hash")==scoped.Get("hash"){t.Fatal("bot signing scope mismatch")}
 if h.accounts[uid].Started||h.registry.bots[child].accounts[uid].Started{t.Fatal("launch fixture started a private chat")}
}
