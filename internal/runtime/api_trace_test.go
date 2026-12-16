package runtime

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http/httptest"
 "strings"
 "testing"
)

const tracePath="/sandbox/v1/api-traces"

func TestAPITracePrivacyAndScope(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 if code,_:=call(t,h,"GET",tracePath,"","");code!=401{t.Fatal(code)}
 child,token:=addBot(t,h,"Trace","trace_child_bot")
 if code,_:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"private fixture payload"}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"secret_method?secret_query=secret_value",`{}`,"");code!=404{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/botwrong/getMe",`{}`,"");code!=401{t.Fatal(code)}
 sharedGroupPost(t,h,faultPath,`{"method":"getMe","kind":"rate_limit","count":1,"retry_after":2}`,200)
 if code,_:=call(t,h,"GET",botPath+"getMe","","");code!=429{t.Fatal(code)}
 if code,_:=call(t,h,"GET","/bot"+token+"/getMe","","");code!=200{t.Fatal(code)}
 read:=func(path string)[]apiTraceEntry{t.Helper();code,res:=call(t,h,"GET",path,"",controlKey);if code!=200{t.Fatal(code)};raw,_:=json.Marshal(res["result"]);for _,secret:=range []string{"local_test",token,controlKey,"private fixture payload","secret_method","secret_query","secret_value"}{if strings.Contains(string(raw),secret){t.Fatal("trace retained secret")}};var out []apiTraceEntry;if json.Unmarshal(raw,&out)!=nil{t.Fatal("invalid trace")};return out}
 list:=read(tracePath)
 if len(list)!=3||list[0].Method!="getMe"||list[0].Status!=429||list[0].Fault!="rate_limit"||list[0].RetryAfter!=2||list[1].Method!="unknown"||list[1].Status!=404||list[2].Method!="sendMessage"||list[2].Status!=200||list[2].ResponseBytes<1||list[2].RequestBytes<1{t.Fatal(list)}
 for i,e:=range list{if e.DurationMS<0||e.StartedAtMS<=0||e.ID!=uint64(3-i)||e.HTTPMethod==""{t.Fatal(e)}}
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d/api-traces",child)
 if out:=read(scoped);len(out)!=1||out[0].Method!="getMe"||out[0].Status!=200{t.Fatal(out)}
 sharedGroupPost(t,h,tracePath,`{"clear":false}`,400)
 sharedGroupPost(t,h,tracePath,`{"clear":true}`,200)
 if len(read(tracePath))!=0||len(read(scoped))!=1{t.Fatal("clear escaped scope")}
}

func TestAPITraceCapacityAndCancelledDelay(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 for i:=0;i<maxAPITraces+5;i++{if code,_:=call(t,h,"GET",botPath+"getMe","","");code!=200{t.Fatal(code)}}
 _,res:=call(t,h,"GET",tracePath,"",controlKey)
 list:=res["result"].([]any)
 if len(list)!=maxAPITraces||list[0].(map[string]any)["id"]!=float64(maxAPITraces+5)||list[len(list)-1].(map[string]any)["id"]!=float64(6){t.Fatal("retention order")}
 sharedGroupPost(t,h,faultPath,`{"method":"sendMessage","kind":"delay","count":1,"delay_ms":1000}`,200)
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 r:=httptest.NewRequest("POST",botPath+"sendMessage",strings.NewReader(`{"chat_id":100001,"text":"cancelled"}`)).WithContext(ctx)
 h.ServeHTTP(httptest.NewRecorder(),r)
 _,res=call(t,h,"GET",tracePath,"",controlKey)
 e:=res["result"].([]any)[0].(map[string]any)
 if e["cancelled"]!=true||e["http_status"]!=float64(0)||e["fault"]!="delay"||len(h.messages)!=0{t.Fatal(e)}
}

func TestAPITraceConcurrentAndSnapshotIndependence(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 sharedGroupPost(t,h,snapshotPath,`{"action":"create","name":"baseline"}`,200)
 done:=make(chan int,32)
 for i:=0;i<32;i++{go func(){
  w:=httptest.NewRecorder()
  h.ServeHTTP(w,httptest.NewRequest("GET",botPath+"getMe",nil))
  done<-w.Code
 }()}
 for i:=0;i<32;i++{if code:=<-done;code!=200{t.Fatal(code)}}
 sharedGroupPost(t,h,snapshotPath,`{"action":"restore","name":"baseline"}`,200)
 _,res:=call(t,h,"GET",tracePath,"",controlKey)
 list:=res["result"].([]any)
 if len(list)!=32{t.Fatal("restore removed diagnostic traces",len(list))}
 for i,v:=range list{if v.(map[string]any)["id"]!=float64(32-i){t.Fatal("completion sequence",v)}}
 sharedGroupPost(t,h,tracePath,`{"clear":true}`,200)
 if code,_:=call(t,h,"GET",botPath+"getMe","","");code!=200{t.Fatal(code)}
 _,res=call(t,h,"GET",tracePath,"",controlKey)
 list=res["result"].([]any)
 if len(list)!=1||list[0].(map[string]any)["id"]!=float64(33){t.Fatal("clear reset diagnostic sequence",list)}
}
