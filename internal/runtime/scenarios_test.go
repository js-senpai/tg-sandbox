package runtime

import (
 "strconv"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

const scenarioPath="/sandbox/v1/scenarios/run"
func TestScenarioRunAndValidation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 run:=func(body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",scenarioPath,body,controlKey);if code!=want{t.Fatal(code,res,want)};return res}
 if code,_:=call(t,h,"POST",scenarioPath,`{"version":1,"steps":[{"op":"send_message","text":"hi","user_id":100001}]}`,"");code!=401{t.Fatal(code)}
 run(`{"version":1,"steps":[{"op":"send_message","text":"must not execute","user_id":100001},{"op":"fetch","url":"http://example.com"}]}`,400)
 run(`{"version":2,"steps":[{"op":"send_message","text":"bad","user_id":100001}]}`,400)
 run(`{"version":1,"steps":[{"op":"send_message","text":"bad","user_id":100001,"timeout_ms":1}]}`,400)
 if len(h.messages)!=0{t.Fatal("invalid scenario mutated state")}
 // Simulate an independent bot receiving the first update and answering it.
 done:=make(chan bool,1)
 go func(){
  deadline:=time.Now().Add(2*time.Second)
  for time.Now().Before(deadline){
   h.mu.Lock();ready:=len(h.updates)>0;h.mu.Unlock()
   if ready{
    r:=httptest.NewRequest("POST",botPath+"sendMessage",strings.NewReader(`{"chat_id":100001,"text":"ready","reply_markup":{"inline_keyboard":[[{"text":"OK","callback_data":"ok"}]]}}`))
    r.Header.Set("Content-Type","application/json")
    w:=httptest.NewRecorder();h.ServeHTTP(w,r);done<-w.Code==200;return
   }
   time.Sleep(5*time.Millisecond)
  }
  done<-false
 }()
 res:=run(`{"version":1,"steps":[{"op":"send_message","text":"/start","user_id":100001},{"op":"expect_message","text":"ready","user_id":100001,"timeout_ms":2000},{"op":"click_inline","row":0,"column":0}]}`,200)["result"].(map[string]any)
 if !<-done||res["passed"]!=true||len(res["steps"].([]any))!=3{t.Fatal(res)}
 if len(h.updates)!=2||h.updates[1].CallbackQuery==nil||h.updates[1].CallbackQuery.Data!="ok"{t.Fatal("callback missing")}
 failed:=run(`{"version":1,"steps":[{"op":"expect_message","text":"ready","user_id":100001},{"op":"send_message","text":"never","user_id":100001}]}`,200)["result"].(map[string]any)
 if failed["passed"]!=false||len(failed["steps"].([]any))!=1||len(h.messages)!=2{t.Fatal(failed)}
 // An old reply cannot satisfy a new run; errors stop later mutations.
 failed=run(`{"version":1,"steps":[{"op":"send_message","text":"unknown","user_id":999},{"op":"send_message","text":"never","user_id":100001}]}`,200)["result"].(map[string]any)
 if failed["passed"]!=false||len(failed["steps"].([]any))!=1{t.Fatal(failed)}
}
func TestScenarioScopeAndConcurrency(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 child,_:=addBot(t,h,"Other","scenario_other_bot")
 // Root and child are distinct; scope the run explicitly.
 body:=`{"version":1,"steps":[{"op":"send_message","text":"child only","user_id":100001}]}`
 path:="/sandbox/v1/bots/"+strconv.FormatInt(child,10)+"/scenarios/run"
 code,res:=call(t,h,"POST",path,body,controlKey);if code!=200||res["result"].(map[string]any)["passed"]!=true{t.Fatal(code,res)}
 if len(h.messages)!=0{t.Fatal("scope leaked")}
}

func TestScenarioBusyAndReplyKeyboard(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 body:=`{"version":1,"steps":[{"op":"press_reply","user_id":100001,"row":0,"column":0}]}`
 h.scenarioMu.Lock()
 code,_:=call(t,h,"POST",scenarioPath,body,controlKey)
 h.scenarioMu.Unlock()
 if code!=409{t.Fatal(code)}
 code,_=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"Pick","reply_markup":{"keyboard":[[{"text":"Yes"}]],"one_time_keyboard":true}}`,"")
 if code!=200{t.Fatal(code)}
 code,res:=call(t,h,"POST",scenarioPath,body,controlKey)
 if code!=200||res["result"].(map[string]any)["passed"]!=true{t.Fatal(code,res)}
 if len(h.updates)!=1||h.updates[0].Message.Text!="Yes"||!h.keyboards[100001].Hidden{t.Fatal("reply keyboard action")}
}

func TestScenarioPortableValidation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 path:="/sandbox/v1/scenarios/validate"
 body:=`{"steps":[{"text":"/start","user_id":100001,"op":"send_message"},{"op":"expect_message","user_id":100001,"text":"Hello","timeout_ms":0}],"version":1}`
 if code,_:=call(t,h,"POST",path,body,"");code!=401{t.Fatal(code)}
 code,res:=call(t,h,"POST",path,body,controlKey)
 if code!=200{t.Fatal(code,res)}
 plan:=res["result"].(map[string]any);steps:=plan["steps"].([]any)
 if plan["version"]!=float64(1)||len(steps)!=2||len(steps[0].(map[string]any))!=3||steps[1].(map[string]any)["timeout_ms"]!=float64(0){t.Fatal(plan)}
 for _,bad:=range []string{
  `{"version":2,"steps":[]}`,
  `{"version":1,"steps":[{"op":"send_message","user_id":9007199254740992,"text":"bad"}]}`,
  `{"version":1,"steps":[{"op":"send_message","user_id":100001,"text":"bad","url":"https://example.com"}]}`,
  `{"version":1,"steps":[{"op":"click_inline","row":0,"column":0}]}`,
  body+"{}",strings.Repeat(" ",65537)+body,
 }{if code,_:=call(t,h,"POST",path,bad,controlKey);code!=400{t.Fatal("invalid plan accepted",code)}}
 if code,_:=call(t,h,"GET",path,"",controlKey);code!=405{t.Fatal(code)}
 child,_:=addBot(t,h,"Portable","portable_scenario_bot")
 if code,_:=call(t,h,"POST","/sandbox/v1/bots/"+strconv.FormatInt(child,10)+"/scenarios/validate",body,controlKey);code!=200{t.Fatal(code)}
 if len(h.messages)!=0||len(h.updates)!=0||len(h.registry.bots[child].messages)!=0{t.Fatal("validation mutated state")}
}
