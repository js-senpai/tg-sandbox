package runtime

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "time"
)

const maxScenarioSteps=32
const maxScenarioUserID int64=9007199254740991
type scenarioPlan struct{Version int `json:"version"`;Steps []scenarioStep `json:"steps"`}
type scenarioStep struct{
 Op string `json:"op"`
 UserID *int64 `json:"user_id,omitempty"`
 Text *string `json:"text,omitempty"`
 Row *int `json:"row,omitempty"`
 Column *int `json:"column,omitempty"`
 Timeout *int `json:"timeout_ms,omitempty"`
}
type scenarioReport struct{
 Index int `json:"index"`
 Op string `json:"op"`
 Passed bool `json:"passed"`
 MessageID int64 `json:"message_id,omitempty"`
 Code string `json:"code,omitempty"`
 HTTPStatus int `json:"http_status,omitempty"`
}
func validScenario(steps []scenarioStep)bool{
 if len(steps)<1||len(steps)>maxScenarioSteps{return false}
 total:=0;matched:=false
 for _,p:=range steps{
  user:=p.UserID!=nil&&*p.UserID>0&&*p.UserID<=maxScenarioUserID
  text:=p.Text!=nil&&validText(*p.Text)
  coords:=p.Row!=nil&&p.Column!=nil&&*p.Row>=0&&*p.Row<100&&*p.Column>=0&&*p.Column<8
  switch p.Op{
  case "send_message":
   if !user||!text||p.Row!=nil||p.Column!=nil||p.Timeout!=nil{return false}
  case "expect_message":
   if !user||!text||p.Row!=nil||p.Column!=nil{return false}
   if p.Timeout!=nil{if *p.Timeout<0||*p.Timeout>2000{return false};total+=*p.Timeout}
   matched=true
  case "click_inline":
   if !matched||!coords||p.UserID!=nil||p.Text!=nil||p.Timeout!=nil{return false}
  case "press_reply":
   if !user||!coords||p.Text!=nil||p.Timeout!=nil{return false}
  default:return false
  }
 }
 return total<=10000
}
// Only fixed internal control routes are dispatched. No arbitrary URL, bot
// token, response content, or executable expression is accepted in a plan.
type scenarioStatusWriter struct{header http.Header;status int}
func(w *scenarioStatusWriter)Header()http.Header{return w.header}
func(w *scenarioStatusWriter)WriteHeader(code int){if w.status==0{w.status=code}}
func(w *scenarioStatusWriter)Write(p []byte)(int,error){if w.status==0{w.status=200};return len(p),nil}
func(s *server)scenarioAction(ctx context.Context,path string,body map[string]any)int{
 data,err:=json.Marshal(body);if err!=nil{return 500}
 req,err:=http.NewRequestWithContext(ctx,"POST","http://127.0.0.1/sandbox/v1/"+path,bytes.NewReader(data));if err!=nil{return 500}
 req.Header.Set("Authorization","Bearer "+s.key)
 req.Header.Set("Content-Type","application/json")
 w:=&scenarioStatusWriter{header:make(http.Header)}
 s.ServeHTTP(w,req)
 return w.status
}
func(s *server)scenarioExpect(ctx context.Context,after,uid int64,text string,timeout int)(int64,string){
 timer:=time.NewTimer(time.Duration(timeout)*time.Millisecond);defer timer.Stop()
 ticker:=time.NewTicker(10*time.Millisecond);defer ticker.Stop()
 for{
  if ctx.Err()!=nil{return 0,"cancelled"}
  s.mu.Lock()
  _,exists:=s.accounts[uid]
  if !exists{s.mu.Unlock();return 0,"user_not_found"}
  var found int64
  for _,m:=range s.messages{if m.ID>after&&m.Chat.ID==uid&&m.Chat.Type=="private"&&m.From.ID==s.bot.ID&&m.From.IsBot&&m.Text==text&&(found==0||m.ID<found){found=m.ID}}
  s.mu.Unlock()
  if found!=0{return found,""}
  if timeout==0{return 0,"message_not_found"}
  select{case <-ctx.Done():return 0,"cancelled";case <-timer.C:return 0,"message_not_found";case <-ticker.C:}
 }
}
func readScenario(w http.ResponseWriter,r *http.Request)(scenarioPlan,bool){
 var plan scenarioPlan
 if r.Method!="POST"{fail(w,405,"Method not allowed");return plan,false}
 if !strictJSON(w,r,&plan)||plan.Version!=1||!validScenario(plan.Steps){fail(w,400,"Bad Request: invalid scenario");return plan,false}
 return plan,true
}
func(s *server)validateScenario(w http.ResponseWriter,r *http.Request){
 plan,ok:=readScenario(w,r);if !ok{return}
 send(w,200,plan,"")
}
func(s *server)runScenario(w http.ResponseWriter,r *http.Request){
 plan,ok:=readScenario(w,r);if !ok{return}
 if !s.scenarioMu.TryLock(){fail(w,409,"Conflict: scenario already running");return}
 defer s.scenarioMu.Unlock()
 s.mu.Lock();cursor:=s.nextMessage;s.mu.Unlock()
 var last int64
 reports:=make([]scenarioReport,0,len(plan.Steps))
 passed:=true
 for i,p:=range plan.Steps{
  result:=scenarioReport{Index:i,Op:p.Op}
  if r.Context().Err()!=nil{result.Code="cancelled"}else{
   switch p.Op{
   case "send_message":
    result.HTTPStatus=s.scenarioAction(r.Context(),"messages",map[string]any{"user_id":*p.UserID,"text":*p.Text})
   case "expect_message":
    timeout:=0;if p.Timeout!=nil{timeout=*p.Timeout}
    id,code:=s.scenarioExpect(r.Context(),cursor,*p.UserID,*p.Text,timeout)
    result.MessageID=id;result.Code=code
    if id!=0{cursor=id;last=id}
   case "click_inline":
    result.HTTPStatus=s.scenarioAction(r.Context(),"callbacks",map[string]any{"message_id":last,"row":*p.Row,"column":*p.Column})
   case "press_reply":
    result.HTTPStatus=s.scenarioAction(r.Context(),"keyboards",map[string]any{"chat_id":*p.UserID,"row":*p.Row,"column":*p.Column})
   }
   if p.Op!="expect_message"&&(result.HTTPStatus<200||result.HTTPStatus>=300){result.Code="action_failed"}
  }
  result.Passed=result.Code==""
  reports=append(reports,result)
  if !result.Passed{passed=false;break}
 }
 send(w,200,map[string]any{"version":1,"passed":passed,"steps":reports},"")
}
