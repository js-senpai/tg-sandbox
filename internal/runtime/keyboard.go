package runtime

import (
 "net/http"
 "strconv"
 "strings"
 "unicode/utf8"
)

// Reply keyboard is client state, separate from Message.reply_markup, which
// is reserved for InlineKeyboardMarkup on the Telegram wire.
type ReplyKeyboardState struct {
 Rows [][]string `json:"keyboard"`
 OneTime bool `json:"one_time_keyboard"`
 Resize bool `json:"resize_keyboard"`
 Hidden bool `json:"hidden"`
}
func cloneKeyboards(in map[int64]ReplyKeyboardState)map[int64]ReplyKeyboardState{
 out:=make(map[int64]ReplyKeyboardState,len(in));for id,v:=range in{out[id]=v};return out
}
func parseSendMarkup(value any)(*InlineKeyboard,*ReplyKeyboardState,bool,bool){
 obj,ok:=objectParam(value);if !ok{return nil,nil,false,false}
 if _,inline:=obj["inline_keyboard"];inline{
  m,valid:=parseInlineKeyboard(obj);return m,nil,false,valid
 }
 if _,remove:=obj["remove_keyboard"];remove{
  b,valid:=boolParam(obj,"remove_keyboard");return nil,nil,b,valid&&b&&len(obj)==1
 }
 for k:=range obj{if k!="keyboard"&&k!="one_time_keyboard"&&k!="resize_keyboard"{return nil,nil,false,false}}
 rows,ok:=obj["keyboard"].([]any);if !ok||len(rows)==0||len(rows)>100{return nil,nil,false,false}
 one,ok:=boolParam(obj,"one_time_keyboard");resize,ok2:=boolParam(obj,"resize_keyboard")
 if !ok||!ok2{return nil,nil,false,false}
 keyboard:=&ReplyKeyboardState{Rows:[][]string{},OneTime:one,Resize:resize}
 count:=0
 for _,row:=range rows{
  cells,ok:=row.([]any);if !ok||len(cells)==0||len(cells)>8{return nil,nil,false,false}
  out:=[]string{}
  for _,cell:=range cells{
   text,ok:=cell.(string)
   if !ok{m,valid:=cell.(map[string]any);if !valid||len(m)!=1{return nil,nil,false,false};text,ok=m["text"].(string)}
   if !ok||strings.TrimSpace(text)==""||utf8.RuneCountInString(text)>256{return nil,nil,false,false}
   count++;if count>100{return nil,nil,false,false};out=append(out,text)
  }
  keyboard.Rows=append(keyboard.Rows,out)
 }
 return nil,keyboard,false,true
}
func(s *server)controlKeyboards(w http.ResponseWriter,r *http.Request){
 if r.Method=="GET"{
  values:=r.URL.Query()["chat_id"];if len(values)!=1{fail(w,400,"Bad Request: chat ID required");return}
  id,err:=strconv.ParseInt(values[0],10,64);if err!=nil||id<1{fail(w,400,"Bad Request: invalid chat ID");return}
  s.mu.Lock();defer s.mu.Unlock()
  if _,exists:=s.accounts[id];!exists{fail(w,400,"Bad Request: chat not found");return}
  k,exists:=s.keyboards[id];if !exists{send(w,200,nil,"");return};send(w,200,k,"");return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{ChatID int64 `json:"chat_id"`;Row *int `json:"row"`;Column *int `json:"column"`}
 if !strictJSON(w,r,&p)||p.ChatID<1||p.Row==nil||p.Column==nil||*p.Row<0||*p.Column<0{fail(w,400,"Bad Request: invalid button coordinates");return}
 s.mu.Lock();defer s.mu.Unlock()
 a,exists:=s.accounts[p.ChatID];if !exists||!a.Started||a.Blocked{fail(w,403,"Forbidden: virtual user cannot interact with bot");return}
 k,exists:=s.keyboards[p.ChatID]
 if !exists||*p.Row>=len(k.Rows)||*p.Column>=len(k.Rows[*p.Row]){fail(w,400,"Bad Request: button not found");return}
 if len(s.messages)>=10000||(s.messageUpdates&&len(s.updates)>=10000){fail(w,429,"Sandbox capacity reached");return}
 before:=s.checkpoint()
 m:=s.addMessage(a.User,a.chat(),k.Rows[*p.Row][*p.Column])
 if k.OneTime{k.Hidden=true;s.keyboards[p.ChatID]=k}
 if s.messageUpdates{s.enqueue(Update{Message:&m})}
 if !s.commitState(w,before){return};send(w,200,m,"")
}
