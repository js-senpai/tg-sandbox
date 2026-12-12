package runtime

import (
 "context"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

const botPath = "/bot123456:local_test/"
const controlPath = "/sandbox/v1/messages"
const controlKey = "control-test"

func TestPollingBootstrap(t *testing.T) {
 h := New("123456:local_test",controlKey)
 if code,res:=call(t,h,"POST",botPath+"getWebhookInfo","{}","");code!=200 || res["result"].(map[string]any)["url"]!="" {t.Fatal(code,res)}
 call(t,h,"POST",controlPath,`{"text":"first"}`,controlKey)
 if code,res:=call(t,h,"POST",botPath+"getWebhookInfo","{}","");code!=200 || res["result"].(map[string]any)["pending_update_count"]!=float64(1){t.Fatal(code,res)}
 if code,res:=call(t,h,"POST",botPath+"deleteWebhook",`{"drop_pending_updates":true}`,"");code!=200||res["result"]!=true{t.Fatal(code,res)}
 if code,res:=call(t,h,"POST",botPath+"getUpdates","{}","");code!=200||len(res["result"].([]any))!=0{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",botPath+"setWebhook",`{"url":"https://example.com"}`,"");code!=404{t.Fatal(code)}
}
func TestNegativeOffsetAndFilter(t *testing.T){
 h:=New("123456:local_test",controlKey)
 for _,m:=range []string{"one","two","three"} {call(t,h,"POST",controlPath,`{"text":"`+m+`"}`,controlKey)}
 code,res:=call(t,h,"POST",botPath+"getUpdates",`{"offset":-2,"limit":1}`,"")
 if code!=200 {t.Fatal(code,res)}
 u:=res["result"].([]any);if len(u)!=1||u[0].(map[string]any)["update_id"]!=float64(2){t.Fatal(res)}
 _,res=call(t,h,"POST",botPath+"getUpdates",`{"offset":4,"allowed_updates":["callback_query"]}`,"")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 call(t,h,"POST",controlPath,`{"text":"filtered"}`,controlKey)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 call(t,h,"POST",botPath+"getUpdates",`{"allowed_updates":[]}`,"")
 call(t,h,"POST",controlPath,`{"text":"visible"}`,controlKey)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=1{t.Fatal(res)}
}
func TestLongPollingWakeAndCancel(t *testing.T){
 h:=New("123456:local_test",controlKey)
 done:=make(chan *httptest.ResponseRecorder,1)
 req:=httptest.NewRequest("POST",botPath+"getUpdates",strings.NewReader(`{"timeout":2}`))
 go func(){w:=httptest.NewRecorder();h.ServeHTTP(w,req);done<-w}()
 select{case w:=<-done:t.Fatalf("returned early: %d %s",w.Code,w.Body.String());case <-time.After(100*time.Millisecond):}
 call(t,h,"POST",controlPath,`{"text":"wake"}`,controlKey)
 select{case w:=<-done:if w.Code!=200||!strings.Contains(w.Body.String(),"wake"){t.Fatal(w.Code,w.Body.String())};case <-time.After(time.Second):t.Fatal("poll did not wake")}
 ctx,cancel:=context.WithCancel(context.Background())
 req=httptest.NewRequest("POST",botPath+"getUpdates",strings.NewReader(`{"offset":2,"timeout":30}`)).WithContext(ctx)
 go func(){w:=httptest.NewRecorder();h.ServeHTTP(w,req);done<-w}()
 select{case w:=<-done:t.Fatalf("returned early: %d",w.Code);case <-time.After(100*time.Millisecond):}
 cancel()
 select{case <-done:case <-time.After(time.Second):t.Fatal("cancellation did not stop poll")}
}
func TestCommandEntityAndForm(t *testing.T){
 h:=New("123456:local_test",controlKey)
 call(t,h,"POST",controlPath,`{"text":"/start@fixture_bot payload 🚀"}`,controlKey)
 _,res:=call(t,h,"POST",botPath+"getUpdates","{}","")
 msg:=res["result"].([]any)[0].(map[string]any)["message"].(map[string]any)
 entities,ok:=msg["entities"].([]any);if !ok||len(entities)!=1{t.Fatal(msg)}
 e:=entities[0].(map[string]any);if e["type"]!="bot_command"||e["offset"]!=float64(0)||e["length"]!=float64(18){t.Fatal(e)}
 r:=httptest.NewRequest("POST",botPath+"sendMessage",strings.NewReader("chat_id=100001&text=reply"))
 r.Header.Set("Content-Type","application/x-www-form-urlencoded");w:=httptest.NewRecorder();h.ServeHTTP(w,r)
 if w.Code!=http.StatusOK{t.Fatal(w.Code,w.Body.String())}
}

