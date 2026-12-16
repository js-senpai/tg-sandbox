package runtime

import (
 "net/http/httptest"
 "strings"
 "testing"
)

func TestSecurityAmbiguousJSON(t *testing.T){
 h:=New("123456:local_test","control-test")
 for _,item:=range []struct{path,body,key string}{
  {"/sandbox/v1/messages",`{"text":"first","text":"second"}`,"control-test"},
  {"/sandbox/v1/users",`{"first_name":"Alice","FIRST_NAME":"Bob"}`,"control-test"},
  {"/sandbox/v1/users/100001/settings",`{"blocked":false,"blocked":true}`,"control-test"},
  {"/sandbox/v1/scenarios/validate",`{"version":1,"steps":[{"op":"send_message","user_id":100001,"text":"a","text":"b"}]}`,"control-test"},
  {"/bot123456:local_test/sendMessage",`{"chat_id":100001,"text":"first","text":"second"}`,""},
  {"/bot123456:local_test/sendMessage",`{"chat_id":100001,"text":"x","reply_markup":{"inline_keyboard":[[{"text":"yes","callback_data":"a","callback_data":"b"}]]}}`,""},
  {"/sandbox/v1/messages",`{"text":"a","Text":"b"}`,"control-test"},
  {"/sandbox/v1/messages",`{"text":"a","t\u0065xt":"b"}`,"control-test"},
  {"/sandbox/v1/messages",`{"text":"a"}`+strings.Repeat(" ",65536),"control-test"},
  {"/sandbox/v1/messages",`{"text":"a","nested":`+strings.Repeat("[",33)+"0"+strings.Repeat("]",33)+"}","control-test"},
 }{
  if code,_:=call(t,h,"POST",item.path,item.body,item.key);code!=400{t.Fatalf("ambiguous request accepted on %s: %d",item.path,code)}
 }
 _,res:=call(t,h,"GET","/sandbox/v1/messages","","control-test")
 if len(res["result"].([]any))!=0{t.Fatal("rejected input changed history")}
 _,res=call(t,h,"GET","/sandbox/v1/users","","control-test")
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["blocked"]==true{t.Fatal("rejected input changed account")}
 if code,_:=call(t,h,"POST","/sandbox/v1/messages",`{"text":"valid"}`,"control-test");code!=200{t.Fatal(code)}
}

func TestSecurityAmbiguousHeaders(t *testing.T){
 h:=New("123456:local_test","control-test")
 for _,origins:=range [][]string{{"http://example.com","https://other.invalid"},{"http://example.com","http://example.com"},{""},{"null"}}{
  r:=httptest.NewRequest("POST","http://example.com/sandbox/v1/messages",strings.NewReader(`{"text":"no"}`))
  r.Header.Set("Authorization","Bearer control-test")
  for _,origin:=range origins{r.Header.Add("Origin",origin)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=403{t.Fatalf("ambiguous origin accepted: %d",w.Code)}
 }
 r:=httptest.NewRequest("POST","/sandbox/v1/messages",strings.NewReader(`{"text":"no"}`))
 r.Header.Add("Authorization","Bearer control-test");r.Header.Add("Authorization","Bearer other")
 w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=401{t.Fatal(w.Code)}
 r=httptest.NewRequest("POST","http://example.com/sandbox/v1/messages",strings.NewReader(`{"text":"yes"}`))
 r.Header.Set("Origin","http://example.com");r.Header.Set("Authorization","Bearer control-test")
 w=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatal(w.Code)}
}
