package runtime

import (
 "fmt"
 "net/http/httptest"
 "time"
 "path/filepath"
 "strings"
 "testing"
)

func addBot(t *testing.T,h *server,name,username string)(int64,string){
 t.Helper()
 code,res:=call(t,h,"POST","/sandbox/v1/bots",fmt.Sprintf(`{"first_name":%q,"username":%q}`,name,username),controlKey)
 if code!=200{t.Fatal(code,res)}
 b:=res["result"].(map[string]any)
 return int64(b["bot"].(map[string]any)["id"].(float64)),b["bot_token"].(string)
}
func TestMultiBotIsolation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 id,token:=addBot(t,h,"Support","support_test_bot")
 path:=fmt.Sprintf("/sandbox/v1/bots/%d",id)
 secondary:="/bot"+token+"/"
 if code,_:=call(t,h,"GET","/sandbox/v1/bots","","");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"GET",path,"","");code!=401{t.Fatal(code)}
 if code,res:=call(t,h,"POST",secondary+"getMe","{}","");code!=200||res["result"].(map[string]any)["username"]!="support_test_bot"{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",secondary+"getMe","{}","");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",fmt.Sprintf("/bot%d:wrong/getMe",id),"{}","");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"POST",path+"/messages",`{"text":"secondary"}`,controlKey);code!=200{t.Fatal(code)}
 call(t,h,"POST",controlPath,`{"text":"primary"}`,controlKey)
 _,a:=call(t,h,"POST",botPath+"getUpdates","{}","")
 _,b:=call(t,h,"POST",secondary+"getUpdates","{}","")
 if len(a["result"].([]any))!=1||len(b["result"].([]any))!=1{t.Fatal(a,b)}
 if a["result"].([]any)[0].(map[string]any)["message"].(map[string]any)["text"]!="primary"||b["result"].([]any)[0].(map[string]any)["message"].(map[string]any)["text"]!="secondary"{t.Fatal(a,b)}
 call(t,h,"POST",botPath+"getUpdates",`{"offset":2}`,"")
 _,b=call(t,h,"POST",secondary+"getUpdates","{}","")
 if len(b["result"].([]any))!=1{t.Fatal(b)}
 code,res:=call(t,h,"POST",secondary+"sendMessage",`{"chat_id":100001,"text":"Choose","reply_markup":{"inline_keyboard":[[{"text":"OK","callback_data":"ok"}]]}}`,"")
 if code!=200{t.Fatal(code,res)}
 if code,_=call(t,h,"POST",clickPath,`{"message_id":2,"row":0,"column":0}`,controlKey);code!=400{t.Fatal(code)}
 if code,_=call(t,h,"POST",path+"/callbacks",`{"message_id":2,"row":0,"column":0}`,controlKey);code!=200{t.Fatal(code)}
 _,a=call(t,h,"GET",controlPath,"",controlKey)
 if len(a["result"].([]any))!=1{t.Fatal(a)}
 if code,_=call(t,h,"POST","/sandbox/v1/bots",`{"first_name":"Duplicate","username":"SUPPORT_TEST_BOT"}`,controlKey);code!=400{t.Fatal(code)}
 _,res=call(t,h,"GET","/sandbox/v1/bots","",controlKey)
 if len(res["result"].([]any))!=2||strings.Contains(fmt.Sprint(res),token){t.Fatal("list leaked credential or missing bot")}
}
func TestMultiBotRestart(t *testing.T){
 path:=filepath.Join(t.TempDir(),"state.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 id,token:=addBot(t,h,"Shop","shop_test_bot")
 control:=fmt.Sprintf("/sandbox/v1/bots/%d",id)
 call(t,h,"POST",control+"/messages",`{"text":"saved"}`,controlKey)
 call(t,h,"POST",controlPath,`{"text":"default"}`,controlKey)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:rotated",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 code,res:=call(t,h,"GET",control,"",controlKey)
 if code!=200{t.Fatal(code,res)}
 fresh:=res["result"].(map[string]any)["bot_token"].(string)
 if fresh==token{t.Fatal("token not rotated")}
 if code,_=call(t,h,"POST","/bot"+token+"/getMe","{}","");code!=401{t.Fatal(code)}
 _,res=call(t,h,"POST","/bot"+fresh+"/getUpdates","{}","")
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["message"].(map[string]any)["text"]!="saved"{t.Fatal(res)}
 _,res=call(t,h,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["text"]!="default"{t.Fatal(res)}
}

func TestConcurrentBotPolling(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 id,token:=addBot(t,h,"Support","support_test_bot")
 child:=h.registry.byToken(token)
 doneA:=make(chan *httptest.ResponseRecorder,1);doneB:=make(chan *httptest.ResponseRecorder,1)
 poll:=func(path string,done chan *httptest.ResponseRecorder){
  req:=httptest.NewRequest("POST",path+"getUpdates",strings.NewReader(`{"timeout":2}`))
  w:=httptest.NewRecorder();h.ServeHTTP(w,req);done<-w
 }
 go poll(botPath,doneA);go poll("/bot"+token+"/",doneB)
 deadline:=time.Now().Add(time.Second)
 for{
  h.mu.Lock();a:=h.polling;h.mu.Unlock()
  child.mu.Lock();b:=child.polling;child.mu.Unlock()
  if a&&b{break};if time.Now().After(deadline){t.Fatal("both bots did not enter polling")};time.Sleep(time.Millisecond)
 }
 if code,_:=call(t,h,"POST",fmt.Sprintf("/sandbox/v1/bots/%d/messages",id),`{"text":"child only"}`,controlKey);code!=200{t.Fatal(code)}
 select{case w:=<-doneB:if w.Code!=200||!strings.Contains(w.Body.String(),"child only"){t.Fatal(w.Code,w.Body.String())};case <-time.After(time.Second):t.Fatal("child poll did not wake")}
 select{case w:=<-doneA:t.Fatal("primary woke from child event",w.Body.String());default:}
 call(t,h,"POST",controlPath,`{"text":"primary only"}`,controlKey)
 select{case w:=<-doneA:if w.Code!=200||!strings.Contains(w.Body.String(),"primary only"){t.Fatal(w.Code,w.Body.String())};case <-time.After(time.Second):t.Fatal("primary poll did not wake")}
}
func TestBotRegistryStaleWrite(t *testing.T){
 path:=filepath.Join(t.TempDir(),"state.sqlite")
 a,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer a.Close()
 b,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer b.Close()
 addBot(t,a,"First","first_test_bot")
 if code,_:=call(t,b,"POST","/sandbox/v1/bots",`{"first_name":"Stale","username":"stale_test_bot"}`,controlKey);code!=503{t.Fatal(code)}
 _,res:=call(t,b,"GET","/sandbox/v1/bots","",controlKey)
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 c,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer c.Close()
 _,res=call(t,c,"GET","/sandbox/v1/bots","",controlKey)
 if len(res["result"].([]any))!=2{t.Fatal(res)}
}
