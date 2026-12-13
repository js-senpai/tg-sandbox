package runtime

import (
 "fmt"
 "net/url"
 "path/filepath"
 "strings"
 "testing"
)

const miniAllowPath="/sandbox/v1/mini-app/allow"
const miniLaunchPath="/sandbox/v1/mini-app/launch"
func TestMiniAppLaunchManifest(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 body:=`{"user_id":100001,"url":"http://127.0.0.1:3000/app","auth_date":1700000000,"start_param":"fixture","platform":"ios","color_scheme":"dark","viewport_height":640,"viewport_width":390}`
 if code,_:=call(t,h,"POST",miniLaunchPath,body,controlKey);code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",miniAllowPath,`{"url":"http://127.0.0.1:3000/app"}`,"");code!=401{t.Fatal(code)}
 for _,bad:=range []string{"https://127.0.0.1:3000/app","http://localhost:3000/app","http://127.0.0.1:3000/../app","http://127.0.0.1:3000/%61pp","http://127.0.0.1:3000/app?x=1","http://127.0.0.1:3000/app#","http://user@127.0.0.1:3000/app"}{
  if code,_:=call(t,h,"POST",miniAllowPath,fmt.Sprintf(`{"url":%q}`,bad),controlKey);code!=400{t.Fatal(bad,code)}
 }
 sharedGroupPost(t,h,miniAllowPath,`{"url":"http://127.0.0.1:3000/app"}`,200)
 res:=sharedGroupPost(t,h,miniLaunchPath,body,200)["result"].(map[string]any)
 if res["url"]!="http://127.0.0.1:3000/app"||res["platform"]!="ios"||res["color_scheme"]!="dark"||res["viewport_height"]!=float64(640)||res["viewport_width"]!=float64(390){t.Fatal(res)}
 if res["theme_params"].(map[string]any)["bg_color"]!="#17212b"{t.Fatal(res)}
 init,_:=url.ParseQuery(res["init_data"].(string))
 if init.Get("start_param")!="fixture"||init.Get("auth_date")!="1700000000"||init.Get("hash")==""{t.Fatal(init)}
 for _,bad:=range []string{strings.Replace(body,"/app","/other",1),strings.Replace(body,`"ios"`,`"unknown"`,1),strings.Replace(body,"640","0",1),strings.Replace(body,"390","10000",1),strings.Replace(body,`"dark"`,`"other"`,1)}{
  if code,_:=call(t,h,"POST",miniLaunchPath,bad,controlKey);code==200{t.Fatal(bad)}
 }
 child,_:=addBot(t,h,"Mini App","launch_fixture_bot")
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d/mini-app/launch",child)
 if code,_:=call(t,h,"POST",scoped,body,controlKey);code!=403{t.Fatal(code)}
 sharedGroupPost(t,h,miniAllowPath,`{"url":""}`,200)
 if code,_:=call(t,h,"POST",miniLaunchPath,body,controlKey);code!=403{t.Fatal(code)}
}
func TestMiniAppLaunchAuthorizationIsEphemeral(t *testing.T){
 db:=filepath.Join(t.TempDir(),"mini-launch.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 sharedGroupPost(t,h,miniAllowPath,`{"url":"http://127.0.0.1:3000/"}`,200)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 code,res:=call(t,h,"GET",miniAllowPath,"",controlKey)
 if code!=200||res["result"].(map[string]any)["url"]!=""{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",miniLaunchPath,`{"url":"http://127.0.0.1:3000/","user_id":100001}`,controlKey);code!=403{t.Fatal(code)}
}
