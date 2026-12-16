package runtime

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
const faultPath="/sandbox/v1/faults"
func TestFaultRulesScopeAndConsumption(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 ctrl:=func(body string,want int){t.Helper();sharedGroupPost(t,h,faultPath,body,want)}
 if code,_:=call(t,h,"POST",faultPath,`{"method":"sendMessage","kind":"error","count":2,"status":503}`,"");code!=401{t.Fatal(code)}
 for _,body:=range []string{
 `{"method":"sendMessage","kind":"error","count":0,"status":503}`,
 `{"method":"sendMessage","kind":"error","count":1,"status":403}`,
 `{"method":"unknown","kind":"error","count":1,"status":503}`,
 `{"method":"sendMessage","kind":"delay","count":1,"delay_ms":2001}`,
 `{"method":"sendMessage","kind":"delay","count":1,"delay_ms":5,"status":500}`,
 }{ctrl(body,400)}
 ctrl(`{"method":"sendMessage","kind":"error","count":2,"status":503}`,200)
 ctrl(`{"method":"sendMessage","kind":"error","count":1,"status":500}`,409)
 child,token:=addBot(t,h,"Other","fault_other_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/sendMessage",`{"chat_id":100001,"text":"child"}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/botwrong/sendMessage",`{}`,"");code!=401{t.Fatal(code)}
 for i:=0;i<2;i++{if code,_:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"failed"}`,"");code!=503{t.Fatal(code)}}
 if len(h.messages)!=0{t.Fatal("failed call mutated history")}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"success"}`,"");code!=200{t.Fatal(code)}
 _,res:=call(t,h,"GET",faultPath,"",controlKey);if len(res["result"].([]any))!=0{t.Fatal(res)}
 ctrl(`{"method":"getUpdates","kind":"error","count":1,"status":500}`,200)
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d/faults",child)
 sharedGroupPost(t,h,scoped,`{"method":"getMe","kind":"error","count":1,"status":500}`,200)
 if code,_:=call(t,h,"POST","/bot"+token+"/getMe",`{}`,"");code!=500{t.Fatal(code)}
 ctrl(`{"clear":true}`,200)
 if code,_:=call(t,h,"POST",botPath+"getUpdates",`{}`,"");code!=200{t.Fatal(code)}
}
func TestFaultDelayCancellation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 sharedGroupPost(t,h,faultPath,`{"method":"sendMessage","kind":"delay","count":1,"delay_ms":1000}`,200)
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 r:=httptest.NewRequest("POST",botPath+"sendMessage",strings.NewReader(`{"chat_id":100001,"text":"cancelled"}`)).WithContext(ctx)
 w:=httptest.NewRecorder();h.ServeHTTP(w,r)
 if len(h.messages)!=0{t.Fatal("cancelled delayed request executed")}
 sharedGroupPost(t,h,faultPath,`{"method":"getMe","kind":"delay","count":1,"delay_ms":25}`,200)
 start:=time.Now()
 if code,_:=call(t,h,"POST",botPath+"getMe",`{}`,"");code!=200||time.Since(start)<25*time.Millisecond{t.Fatal(code)}
}

func TestRateLimitConcurrentConsumption(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 for _,body:=range []string{
  `{"method":"sendMessage","kind":"rate_limit","count":1,"retry_after":0}`,
  `{"method":"sendMessage","kind":"rate_limit","count":1,"retry_after":61}`,
  `{"method":"sendMessage","kind":"rate_limit","count":1,"retry_after":1,"status":429}`,
  `{"method":"getMe","kind":"error","count":1,"status":500,"retry_after":1}`,
 }{sharedGroupPost(t,h,faultPath,body,400)}
 sharedGroupPost(t,h,faultPath,`{"method":"sendMessage","kind":"rate_limit","count":5,"retry_after":2}`,200)
 type outcome struct{code int;retry string;body string}
 results:=make(chan outcome,20)
 for i:=0;i<20;i++{go func(){
  r:=httptest.NewRequest("POST",botPath+"sendMessage",strings.NewReader(`{"chat_id":100001,"text":"concurrent"}`))
  r.Header.Set("Content-Type","application/json")
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  results<-outcome{w.Code,w.Header().Get("Retry-After"),w.Body.String()}
 }()}
 limited,success:=0,0
 for i:=0;i<20;i++{
  v:=<-results
  switch v.code{
  case 429:
   limited++
   var body struct{OK bool;ErrorCode int `json:"error_code"`;Parameters struct{RetryAfter int `json:"retry_after"`} `json:"parameters"`}
   if json.Unmarshal([]byte(v.body),&body)!=nil||body.OK||body.ErrorCode!=429||body.Parameters.RetryAfter!=2||v.retry!="2"{t.Fatal(v)}
  case 200:success++
  default:t.Fatal(v)
  }
 }
 if limited!=5||success!=15||len(h.messages)!=15||len(h.faults)!=0{t.Fatal(limited,success,len(h.messages))}
}
