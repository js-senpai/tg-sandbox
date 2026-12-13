package runtime

import (
 "encoding/json"
 "fmt"
 "net/http"
 "strings"
 "unicode/utf8"
)

type InlineButton struct {
 Text string `json:"text"`
 CallbackData string `json:"callback_data"`
}
type InlineKeyboard struct {
 Rows [][]InlineButton `json:"inline_keyboard"`
}
type CallbackQuery struct {
 ID string `json:"id"`
 From User `json:"from"`
 Message Message `json:"message"`
 ChatInstance string `json:"chat_instance"`
 Data string `json:"data"`
}
type CallbackState struct {
 ID string `json:"id"`
 Answered bool `json:"answered"`
 Text string `json:"text,omitempty"`
 ShowAlert bool `json:"show_alert"`
}

// parseInlineKeyboard accepts only callback buttons for this slice; all other
// button types are rejected rather than silently mis-simulated.
func parseInlineKeyboard(v any)(*InlineKeyboard,bool){
 if str,ok:=v.(string);ok{if json.Unmarshal([]byte(str),&v)!=nil{return nil,false}}
 obj,ok:=v.(map[string]any);if !ok||len(obj)!=1{return nil,false}
 rows,ok:=obj["inline_keyboard"].([]any);if !ok||len(rows)==0||len(rows)>100{return nil,false}
 out:=&InlineKeyboard{Rows:make([][]InlineButton,0,len(rows))}
 count:=0
 for _,row:=range rows{
  cells,ok:=row.([]any);if !ok||len(cells)==0||len(cells)>8{return nil,false}
  buttons:=make([]InlineButton,0,len(cells))
  for _,cell:=range cells{
   b,ok:=cell.(map[string]any);if !ok||len(b)!=2{return nil,false}
   text,tok:=b["text"].(string);data,dok:=b["callback_data"].(string)
   if !tok||!dok||strings.TrimSpace(text)==""||utf8.RuneCountInString(text)>256||len(data)<1||len(data)>64{return nil,false}
   count++;if count>100{return nil,false}
   buttons=append(buttons,InlineButton{Text:text,CallbackData:data})
  }
  out.Rows=append(out.Rows,buttons)
 }
 return out,true
}
// enqueue requires s.mu. Each queued update has exactly one payload.
func(s *server)enqueue(u Update){
 s.nextUpdate++;u.ID=s.nextUpdate
 s.updates=append(s.updates,u)
 close(s.notify);s.notify=make(chan struct{})
}
func(s *server)controlCallbacks(w http.ResponseWriter,r *http.Request){
 if r.Method=="GET"{
  s.mu.Lock();states:=append([]CallbackState{},s.callbacks...);s.mu.Unlock()
  send(w,200,states,"");return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{MessageID int64 `json:"message_id"`;Row *int `json:"row"`;Column *int `json:"column"`}
 if !decode(w,r,&p)||p.MessageID<1||p.Row==nil||p.Column==nil||*p.Row<0||*p.Column<0{fail(w,400,"Bad Request: invalid button coordinates");return}
 s.mu.Lock()
 var m *Message
 for i:=range s.messages{if s.messages[i].ID==p.MessageID{m=&s.messages[i];break}}
 if m==nil||!m.From.IsBot||m.ReplyMarkup==nil||*p.Row>=len(m.ReplyMarkup.Rows)||*p.Column>=len(m.ReplyMarkup.Rows[*p.Row]){s.mu.Unlock();fail(w,400,"Bad Request: button not found");return}
 account,exists:=s.accounts[m.Chat.ID];if !exists||!account.Started||account.Blocked{s.mu.Unlock();fail(w,403,"Forbidden: virtual user cannot interact with bot");return}
 if len(s.callbacks)>=10000||(s.callbackUpdates&&len(s.updates)>=10000){s.mu.Unlock();fail(w,429,"Sandbox capacity reached");return}
 before:=s.checkpoint()
 s.nextCallback++
 id:=fmt.Sprintf("callback-%d",s.nextCallback)
 q:=CallbackQuery{ID:id,From:account.User,Message:*m,ChatInstance:fmt.Sprintf("sandbox-private-%d",m.Chat.ID),Data:m.ReplyMarkup.Rows[*p.Row][*p.Column].CallbackData}
 s.callbacks=append(s.callbacks,CallbackState{ID:id})
 if s.callbackUpdates{s.enqueue(Update{CallbackQuery:&q})}
 if !s.commitState(w,before){s.mu.Unlock();return}
 s.mu.Unlock();send(w,200,q,"")
}
func(s *server)answerCallback(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
 for k:=range p{switch k{case "callback_query_id","text","show_alert","cache_time":default:fail(w,400,"Bad Request: unsupported callback answer parameter");return}}
 id,ok:=p["callback_query_id"].(string)
 text:="";if v,exists:=p["text"];exists{var valid bool;text,valid=v.(string);if !valid||utf8.RuneCountInString(text)>200{fail(w,400,"Bad Request: invalid callback answer text");return}}
 alert,valid:=boolParam(p,"show_alert")
 cache,cacheValid:=intParam(p,"cache_time",0)
 // Nonzero cache behavior is not simulated.
 if !ok||id==""||!valid||!cacheValid||cache!=0{fail(w,400,"Bad Request: invalid or unsupported callback answer");return}
 s.mu.Lock()
 for i:=range s.callbacks{
  if s.callbacks[i].ID==id{
   before:=s.checkpoint()
   s.callbacks[i].Answered=true;s.callbacks[i].Text=text;s.callbacks[i].ShowAlert=alert
   if !s.commitState(w,before){s.mu.Unlock();return}
   s.mu.Unlock();send(w,200,true,"");return
  }
 }
 s.mu.Unlock();fail(w,400,"Bad Request: callback query not found")
}
