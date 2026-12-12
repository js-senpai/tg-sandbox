package runtime

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func call(t *testing.T, h http.Handler, method, path, body, key string) (int, map[string]any) {
 t.Helper()
 r := httptest.NewRequest(method,path,strings.NewReader(body))
 r.Header.Set("Content-Type","application/json")
 if key!="" { r.Header.Set("Authorization","Bearer "+key) }
 w:=httptest.NewRecorder()
 h.ServeHTTP(w,r)
 var result map[string]any
 if err:=json.Unmarshal(w.Body.Bytes(),&result);err!=nil {t.Fatalf("%s: %v: %s",path,err,w.Body.String())}
 return w.Code,result
}
func TestHealthAndAuth(t *testing.T){
 h:=New("123456:local_test","control-test")
 if code,_:=call(t,h,"GET","/health","","");code!=200{t.Fatal(code)}
 if code,res:=call(t,h,"POST","/bot123456:local_test/getMe","{}","");code!=200||res["ok"]!=true||res["result"].(map[string]any)["is_bot"]!=true{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST","/botwrong/getMe","{}","");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/sandbox/v1/messages",`{"text":"/start"}`,"");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/bot123456:local_test/sendPhoto","{}","");code!=400{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/bot123456:local_test/sendVideo","{}","");code!=404{t.Fatal(code)}
}
func TestRoundTripAndOffset(t *testing.T){
 h:=New("123456:local_test","control-test")
 if code,_:=call(t,h,"POST","/sandbox/v1/messages",`{"text":"/start"}`,"control-test");code!=200{t.Fatal(code)}
 _,res:=call(t,h,"POST","/bot123456:local_test/getUpdates","{}","")
 updates:=res["result"].([]any);if len(updates)!=1{t.Fatal(res)}
 u:=updates[0].(map[string]any);if u["update_id"]!=float64(1)||u["message"].(map[string]any)["text"]!="/start"{t.Fatal(u)}
 _,res=call(t,h,"POST","/bot123456:local_test/getUpdates",`{"offset":2}`,"")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 if code,_:=call(t,h,"POST","/bot123456:local_test/sendMessage",`{"chat_id":100001,"text":"Hello!"}`,"");code!=200{t.Fatal(code)}
 _,res=call(t,h,"GET","/sandbox/v1/messages","","control-test")
 msgs:=res["result"].([]any);if len(msgs)!=2||msgs[1].(map[string]any)["text"]!="Hello!"{t.Fatal(res)}
 if code,_:=call(t,h,"POST","/bot123456:local_test/sendMessage",`{"chat_id":999,"text":"no"}`,"");code!=400{t.Fatal(code)}
 h2:=New("123456:local_test","control-test")
 _,res=call(t,h2,"GET","/sandbox/v1/messages","","control-test")
 if len(res["result"].([]any))!=0{t.Fatal("instance leaked",res)}
}
func TestInputAndStudio(t *testing.T){
 h:=New("123456:local_test","control-test")
 for _,b:=range []string{`{"text":""}`,`{"text":42}`,`{}`,`{"text":"ok"}{}`}{if code,_:=call(t,h,"POST","/sandbox/v1/messages",b,"control-test");code!=400{t.Fatal(code,b)}}
 r:=httptest.NewRequest("POST","/sandbox/v1/messages",strings.NewReader(`{"text":"hello"}`));r.Header.Set("Authorization","Bearer control-test");r.Header.Set("Content-Type","application/json");r.Header.Set("Origin","https://example.com");w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=403{t.Fatal(w.Code)}
 w=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/studio/",nil));if w.Code!=200||!strings.Contains(w.Body.String(),"TG Sandbox Studio"){t.Fatal(w.Code,w.Body.String())}
}
