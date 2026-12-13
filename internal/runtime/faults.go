package runtime

import (
 "encoding/json"
 "strconv"
 "net/http"
 "sort"
 "time"
)

// One finite rule per implemented method, consumed before dispatch.
type faultRule struct{
 Method string `json:"method"`
 Kind string `json:"kind"`
 Count int `json:"count"`
 Status int `json:"status,omitempty"`
 DelayMS int `json:"delay_ms,omitempty"`
 RetryAfter int `json:"retry_after,omitempty"`
}
func faultMethod(method string)bool{
 switch method{
 case "getMe","getUpdates","getWebhookInfo","setWebhook","deleteWebhook",
 "sendMessage","editMessageText","editMessageReplyMarkup","deleteMessage","deleteMessages","answerCallbackQuery",
 "sendDocument","sendPhoto","sendMediaGroup","editMessageCaption","getFile",
 "getChat","getChatMember","getChatMemberCount","getChatAdministrators","banChatMember","unbanChatMember","restrictChatMember","promoteChatMember","setChatPermissions","setChatTitle","setChatDescription","leaveChat",
 "getBusinessConnection","readBusinessMessage","deleteBusinessMessages",
 "setMyName","getMyName","setMyDescription","getMyDescription","setMyShortDescription","getMyShortDescription","setMyCommands","getMyCommands","deleteMyCommands",
 "createInvoiceLink","sendInvoice","answerPreCheckoutQuery","getMyStarBalance","refundStarPayment","getStarTransactions","editUserStarSubscription":
  return true
 }
 return false
}
func(s *server)controlFaults(w http.ResponseWriter,r *http.Request){
 if r.Method=="GET"{
  s.mu.Lock();defer s.mu.Unlock()
  list:=make([]faultRule,0,len(s.faults))
  for _,rule:=range s.faults{list=append(list,rule)}
  sort.Slice(list,func(i,j int)bool{return list[i].Method<list[j].Method})
  send(w,200,list,"");return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{
  Method string `json:"method"`
  Kind string `json:"kind"`
  Count *int `json:"count"`
  Status *int `json:"status"`
  DelayMS *int `json:"delay_ms"`
  RetryAfter *int `json:"retry_after"`
  Clear *bool `json:"clear"`
 }
 if !strictJSON(w,r,&p){fail(w,400,"Bad Request: invalid fault rule");return}
 if p.Clear!=nil{
  if !*p.Clear||p.Method!=""||p.Kind!=""||p.Count!=nil||p.Status!=nil||p.DelayMS!=nil||p.RetryAfter!=nil{fail(w,400,"Bad Request: invalid fault clear");return}
  s.mu.Lock();s.faults=nil;s.mu.Unlock();send(w,200,true,"");return
 }
 if !faultMethod(p.Method)||p.Count==nil||*p.Count<1||*p.Count>100{fail(w,400,"Bad Request: invalid fault method or count");return}
 rule:=faultRule{Method:p.Method,Kind:p.Kind,Count:*p.Count}
 switch p.Kind{
 case "error":
  if p.Status==nil||(*p.Status!=500&&*p.Status!=503)||p.DelayMS!=nil||p.RetryAfter!=nil{fail(w,400,"Bad Request: invalid fault status");return}
  rule.Status=*p.Status
 case "delay":
  if p.DelayMS==nil||*p.DelayMS<1||*p.DelayMS>2000||p.Status!=nil||p.RetryAfter!=nil{fail(w,400,"Bad Request: invalid fault delay");return}
  rule.DelayMS=*p.DelayMS
 case "rate_limit":
  if p.RetryAfter==nil||*p.RetryAfter<1||*p.RetryAfter>60||p.Status!=nil||p.DelayMS!=nil{fail(w,400,"Bad Request: invalid retry_after");return}
  rule.RetryAfter=*p.RetryAfter
 default:fail(w,400,"Bad Request: invalid fault kind");return
 }
 s.mu.Lock();defer s.mu.Unlock()
 if _,exists:=s.faults[rule.Method];exists{fail(w,409,"Conflict: fault rule already exists");return}
 if s.faults==nil{s.faults=map[string]faultRule{}}
 s.faults[rule.Method]=rule
 send(w,200,rule,"")
}
func(s *server)takeFault(method string)(faultRule,bool){
 s.mu.Lock();defer s.mu.Unlock()
 rule,ok:=s.faults[method];if !ok{return rule,false}
 if rule.Count==1{delete(s.faults,method)}else{next:=rule;next.Count--;s.faults[method]=next}
 if rule.Kind=="delay"{s.activeFaultDelays++}
 return rule,true
}
func(s *server)finishFaultDelay(){s.mu.Lock();s.activeFaultDelays--;s.mu.Unlock()}
func applyFault(w http.ResponseWriter,r *http.Request,rule faultRule)bool{
 if rule.Kind=="error"{fail(w,rule.Status,"Sandbox injected temporary Bot API failure");return false}
 if rule.Kind=="rate_limit"{
  w.Header().Set("Content-Type","application/json")
  w.Header().Set("Retry-After",strconv.Itoa(rule.RetryAfter))
  w.WriteHeader(http.StatusTooManyRequests)
  _=json.NewEncoder(w).Encode(map[string]any{"ok":false,"error_code":429,"description":"Too Many Requests: retry after "+strconv.Itoa(rule.RetryAfter),"parameters":map[string]int{"retry_after":rule.RetryAfter}})
  return false
 }
 timer:=time.NewTimer(time.Duration(rule.DelayMS)*time.Millisecond);defer timer.Stop()
 select{case <-r.Context().Done():return false;case <-timer.C:}
 return r.Context().Err()==nil
}
