package sandbox

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "sync"
)

const botToken = "1:tg_sandbox_test_fixture"
const controlToken = "control-test-fixture-not-a-real-secret"

type response struct { OK bool `json:"ok"`; Result json.RawMessage `json:"result"`; ErrorCode int `json:"error_code"` }
func call(t *testing.T,s http.Handler,method,path,body,auth string,want int) response {
 t.Helper()
 r:=httptest.NewRequest(method,"http://127.0.0.1"+path,strings.NewReader(body))
 if body!="" {r.Header.Set("Content-Type","application/json")}
 if auth!="" {r.Header.Set("Authorization","Bearer "+auth)}
 w:=httptest.NewRecorder();s.ServeHTTP(w,r)
 if w.Code!=want {t.Fatalf("%s: got %d want %d: %s",path,w.Code,want,w.Body.String())}
 var res response;if err:=json.Unmarshal(w.Body.Bytes(),&res);err!=nil {t.Fatal(err)}
 if res.OK!=(want<400) {t.Fatalf("invalid envelope: %s",w.Body.String())}
 if want>=400&&res.ErrorCode!=want {t.Fatalf("invalid error code: %+v",res)}
 return res
}
func newServer(t *testing.T) *Server {t.Helper();s,err:=New(botToken,controlToken);if err!=nil{t.Fatal(err)};return s}
func TestHealthAndIdentity(t *testing.T){
 s:=newServer(t)
 call(t,s,"GET","/health","","",200)
 r:=call(t,s,"POST","/bot"+botToken+"/getMe","{}","",200)
 var u struct{ID int64 `json:"id"`; IsBot bool `json:"is_bot"`; Username string `json:"username"`}
 if err:=json.Unmarshal(r.Result,&u);err!=nil||u.ID!=1||!u.IsBot||u.Username==""{t.Fatalf("invalid bot: %s",r.Result)}
 call(t,s,"GET","/bot1:unknown/getMe","","",401)
 call(t,s,"POST","/bot"+botToken+"/deleteMessage","{}","",404)
}
func TestRoundTripAndOffsets(t *testing.T){
 s:=newServer(t)
 bot:="/bot"+botToken
 call(t,s,"POST","/sandbox/v1/messages",`{"text":"/start"}`,controlToken,200)
 r:=call(t,s,"POST",bot+"/getUpdates",`{"offset":0}`,"",200)
 var updates []struct{ID int64 `json:"update_id"`; Message struct{Text string `json:"text"`} `json:"message"`}
 if err:=json.Unmarshal(r.Result,&updates);err!=nil||len(updates)!=1||updates[0].Message.Text!="/start"{t.Fatalf("invalid update: %s",r.Result)}
 r=call(t,s,"GET",bot+"/getUpdates","","",200);if string(r.Result)=="[]"{t.Fatal("unacknowledged update disappeared")}
 r=call(t,s,"POST",bot+"/getUpdates",`{"offset":2}`,"",200);if string(r.Result)!="[]"{t.Fatalf("ack failed: %s",r.Result)}
 call(t,s,"POST",bot+"/sendMessage",`{"chat_id":100,"text":"Welcome!"}`,"",200)
 r=call(t,s,"GET","/sandbox/v1/history","",controlToken,200)
 var messages []struct{Text string `json:"text"`}
 if err:=json.Unmarshal(r.Result,&messages);err!=nil||len(messages)!=2||messages[1].Text!="Welcome!"{t.Fatalf("invalid history: %s",r.Result)}
 r=call(t,s,"GET",bot+"/getUpdates","","",200);if string(r.Result)!="[]"{t.Fatal("bot reply became incoming update")}
}
func TestValidationAndIsolation(t *testing.T){
 s:=newServer(t);other:=newServer(t);bot:="/bot"+botToken
 call(t,s,"POST","/sandbox/v1/messages",`{"text":"test"}`,"wrong",401)
 call(t,s,"POST",bot+"/sendMessage",`{"chat_id":999,"text":"x"}`,"",400)
 call(t,s,"POST",bot+"/sendMessage",`{"chat_id":100,"text":"x","parse_mode":"HTML"}`,"",400)
 call(t,s,"POST",bot+"/getUpdates",`{"timeout":2}`,"",400)
 call(t,s,"POST",bot+"/sendMessage",`{"chat_id":100,"text":""}`,"",400)
 call(t,s,"POST",bot+"/getMe",`{}{}`,"",400)
 call(t,s,"POST","/sandbox/v1/messages",`{"text":"isolated"}`,controlToken,200)
 r:=call(t,other,"GET","/sandbox/v1/history","",controlToken,200);if string(r.Result)!="[]"{t.Fatal("state leaked")}
}
func TestBrowserAndHostRejected(t *testing.T){
 s:=newServer(t)
 for _,host:=range []string{"evil.example","127.0.0.1"}{
 r:=httptest.NewRequest("GET","http://"+host+"/health",nil);if host=="127.0.0.1"{r.Header.Set("Origin","https://evil.example")}
 w:=httptest.NewRecorder();s.ServeHTTP(w,r);if w.Code!=403{t.Fatalf("unsafe request accepted: %d",w.Code)}
 }
}

func TestQueryFormAndStrictParameters(t *testing.T){
 s:=newServer(t);bot:="/bot"+botToken
 call(t,s,"GET",bot+"/getMe","","",200)
 call(t,s,"GET",bot+"/sendMessage?chat_id=100&text=hello","","",200)
 r:=httptest.NewRequest("POST","http://127.0.0.1"+bot+"/sendMessage",strings.NewReader("chat_id=100&text=form+reply"))
 r.Header.Set("Content-Type","application/x-www-form-urlencoded")
 w:=httptest.NewRecorder();s.ServeHTTP(w,r);if w.Code!=200{t.Fatalf("form: %s",w.Body.String())}
 call(t,s,"POST",bot+"/sendMessage",`{"chat_id":100,"text":"a","text":"b"}`,"",400)
 call(t,s,"POST",bot+"/sendMessage?chat_id=100",`{"chat_id":100,"text":"a"}`,"",400)
 call(t,s,"POST",bot+"/getUpdates",`{"allowed_updates":["callback_query"]}`,"",400)
 call(t,s,"POST",bot+"/getUpdates",`{"allowed_updates":["message"],"limit":1}`,"",200)
 call(t,s,"POST",bot+"/getUpdates",`{"offset":-1}`,"",400)
 call(t,s,"POST",bot+"/sendMessage",`{"chat_id":100,"text":"`+strings.Repeat("a",4097)+`"}`,"",400)
 call(t,s,"POST",bot+"/sendMessage",`{"chat_id":100,"text":"`+strings.Repeat("a",65536)+`"}`,"",400)
}
func TestCapacityAndConcurrentIsolation(t *testing.T){
 s:=newServer(t)
 var wg sync.WaitGroup
 for i:=0;i<10;i++{wg.Add(1);go func(){defer wg.Done();for j:=0;j<100;j++{r:=httptest.NewRequest("POST","http://127.0.0.1/sandbox/v1/messages",strings.NewReader(`{"text":"fixture"}`));r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+controlToken);w:=httptest.NewRecorder();s.ServeHTTP(w,r);if w.Code!=200{t.Errorf("concurrent injection: %d",w.Code);return}}}()}
 wg.Wait()
 call(t,s,"POST","/sandbox/v1/messages",`{"text":"overflow"}`,controlToken,429)
 r:=call(t,s,"GET","/sandbox/v1/history","",controlToken,200)
 var m []Message;if json.Unmarshal(r.Result,&m)!=nil||len(m)!=1000{t.Fatal("history capacity")}
 for i,msg:=range m{if msg.MessageID!=int64(i+1){t.Fatal("message identity not ordered")}}
}
