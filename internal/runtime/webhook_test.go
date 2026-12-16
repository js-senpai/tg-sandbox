package runtime

import (
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "sync/atomic"
 "testing"
 "time"
)

func waitWebhook(t *testing.T,h *server,pending int){
 t.Helper()
 deadline:=time.Now().Add(6*time.Second)
 for time.Now().Before(deadline){
  code,res:=call(t,h,"GET",botPath+"getWebhookInfo","","")
  if code==200&&res["result"].(map[string]any)["pending_update_count"]==float64(pending){return}
  time.Sleep(10*time.Millisecond)
 }
 t.Fatal("webhook pending count did not converge",pending)
}
func allowWebhook(t *testing.T,h *server,url string){
 t.Helper()
 if code,res:=call(t,h,"POST","/sandbox/v1/webhook/allow",fmt.Sprintf(`{"url":%q}`,url),controlKey);code!=200{t.Fatal(code,res)}
}
func TestWebhookDeliveryAndRetry(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server);defer h.Close()
 var attempts atomic.Int32
 received:=make(chan Update,10)
 receiver:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var u Update
  if r.Method!="POST"||r.Header.Get("X-Telegram-Bot-Api-Secret-Token")!="fixture_secret"||json.NewDecoder(r.Body).Decode(&u)!=nil{w.WriteHeader(400);return}
  received<-u
  if attempts.Add(1)==1{w.WriteHeader(503);return}
  w.WriteHeader(204)
 }))
 defer receiver.Close()
 body:=fmt.Sprintf(`{"url":%q,"secret_token":"fixture_secret","max_connections":1,"allowed_updates":["message"]}`,receiver.URL+"/hook")
 if code,_:=call(t,h,"POST",botPath+"setWebhook",body,"");code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/sandbox/v1/webhook/allow",fmt.Sprintf(`{"url":%q}`,receiver.URL+"/hook"),"");code!=401{t.Fatal(code)}
 allowWebhook(t,h,receiver.URL+"/hook")
 if code,res:=call(t,h,"POST",botPath+"setWebhook",body,"");code!=200{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",botPath+"getUpdates","{}","");code!=409{t.Fatal(code)}
 if code,_:=call(t,h,"POST",controlPath,`{"text":"one"}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",controlPath,`{"text":"two"}`,controlKey);code!=200{t.Fatal(code)}
 waitWebhook(t,h,0)
 first,second,third:=<-received,<-received,<-received
 if first.ID!=second.ID||third.ID<=second.ID||first.Message.Text!="one"||third.Message.Text!="two"{t.Fatal(first,second,third)}
 _,res:=call(t,h,"GET",botPath+"getWebhookInfo","","")
 info:=res["result"].(map[string]any)
 if info["url"]!=receiver.URL+"/hook"||info["max_connections"]!=float64(1)||info["secret_token"]!=nil{t.Fatal(info)}
 if code,_:=call(t,h,"POST",botPath+"deleteWebhook","{}","");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"getUpdates","{}","");code!=200{t.Fatal(code)}
}
func TestWebhookLocalAllowlistAndRedirect(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server);defer h.Close()
 for _,url:=range []string{"https://127.0.0.1:443/hook","http://localhost:80/hook","http://127.0.0.2:80/hook","http://169.254.169.254:80/hook","http://127.0.0.1:80@evil.test/hook","http://127.0.0.1:80/hook?x=1","http://127.0.0.1:80/hook#x"}{
  if code,_:=call(t,h,"POST","/sandbox/v1/webhook/allow",fmt.Sprintf(`{"url":%q}`,url),controlKey);code!=400{t.Fatal(url,code)}
 }
 var redirected atomic.Int32
 target:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){redirected.Add(1);w.WriteHeader(204)}));defer target.Close()
 seen:=make(chan struct{},10)
 source:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){select{case seen<-struct{}{}:default:};http.Redirect(w,r,target.URL,307)}));defer source.Close()
 allowWebhook(t,h,source.URL+"/hook")
 if code,_:=call(t,h,"POST",botPath+"setWebhook",fmt.Sprintf(`{"url":%q}`,source.URL+"/other"),"");code!=403{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"setWebhook",fmt.Sprintf(`{"url":%q}`,source.URL+"/hook"),"");code!=200{t.Fatal(code)}
 call(t,h,"POST",controlPath,`{"text":"redirect"}`,controlKey)
 select{case <-seen:case <-time.After(3*time.Second):t.Fatal("no webhook attempt")}
 deadline:=time.Now().Add(3*time.Second)
 for {
  _,res:=call(t,h,"GET",botPath+"getWebhookInfo","","")
  if res["result"].(map[string]any)["last_error_message"]!=nil{break}
  if time.Now().After(deadline){t.Fatal("missing delivery error")}
  time.Sleep(10*time.Millisecond)
 }
 if redirected.Load()!=0{t.Fatal("followed redirect")}
 if code,_:=call(t,h,"POST",botPath+"deleteWebhook",`{"drop_pending_updates":true}`,"");code!=200{t.Fatal(code)}
 waitWebhook(t,h,0)
}
func TestWebhookRestartRequiresAuthorization(t *testing.T){
 path:=filepath.Join(t.TempDir(),"webhook.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 receiver:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(503)}));defer receiver.Close()
 allowWebhook(t,h,receiver.URL+"/hook")
 body:=fmt.Sprintf(`{"url":%q,"secret_token":"fixture_secret"}`,receiver.URL+"/hook")
 if code,_:=call(t,h,"POST",botPath+"setWebhook",body,"");code!=200{t.Fatal(code)}
 call(t,h,"POST",controlPath,`{"text":"pending"}`,controlKey)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,res:=call(t,h,"GET",botPath+"getWebhookInfo","","")
 info:=res["result"].(map[string]any)
 if info["url"]!=""||info["pending_update_count"]!=float64(1){t.Fatal(info)}
 if code,_:=call(t,h,"POST",botPath+"setWebhook",body,"");code!=403{t.Fatal(code)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=1{t.Fatal(res)}
}
