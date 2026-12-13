package runtime

import (
 "encoding/json"
 "io"
 "strings"
 "net/http"
 "reflect"
 "time"
)

// messageIndex requires the mutex and never resolves an ID from another chat.
func(s *server)messageIndex(chatID,messageID int64)int{
 for i,m:=range s.messages{if m.ID==messageID&&m.Chat.ID==chatID{return i}}
 return -1
}
func objectParam(v any)(map[string]any,bool){
 if str,ok:=v.(string);ok{
  var m map[string]any
  decoder:=json.NewDecoder(strings.NewReader(str));decoder.UseNumber()
  if decoder.Decode(&m)!=nil||m==nil||decoder.Decode(new(any))!=io.EOF{return nil,false}
  return m,true
 }
 m,ok:=v.(map[string]any);return m,ok&&m!=nil
}
func parseReply(p map[string]any)(int64,bool,bool){
 if value,exists:=p["reply_parameters"];exists{
  if _,legacy:=p["reply_to_message_id"];legacy{return 0,false,false}
  if _,legacy:=p["allow_sending_without_reply"];legacy{return 0,false,false}
  m,ok:=objectParam(value);if !ok{return 0,false,false}
  for k:=range m{if k!="message_id"&&k!="allow_sending_without_reply"{return 0,false,false}}
  id,ok:=intParam(m,"message_id",0);allow,valid:=boolParam(m,"allow_sending_without_reply")
  return id,allow,ok&&valid&&id>0
 }
 if _,exists:=p["reply_to_message_id"];exists{
  id,ok:=intParam(p,"reply_to_message_id",0);allow,valid:=boolParam(p,"allow_sending_without_reply")
  return id,allow,ok&&valid&&id>0
 }
 if _,exists:=p["allow_sending_without_reply"];exists{return 0,false,false}
 return 0,false,true
}
func(s *server)mutateMessage(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
 if _,exists:=p["business_connection_id"];exists&&method=="editMessageText"{s.editBusinessMessage(w,p,false);return}
 for k:=range p{
  if k=="chat_id"||k=="message_id"{continue}
  if method!="deleteMessage"&&k=="reply_markup"{continue}
  if method=="editMessageText"&&k=="text"{continue}
  fail(w,400,"Bad Request: unsupported message mutation parameter");return
 }
 chat,ok:=intParam(p,"chat_id",0);id,ok2:=intParam(p,"message_id",0)
 if !ok||!ok2||chat==0||id<1{fail(w,400,"Bad Request: invalid chat or message");return}
 var markup *InlineKeyboard
 if v,exists:=p["reply_markup"];exists{
  obj,valid:=objectParam(v);if !valid{fail(w,400,"Bad Request: invalid reply markup");return}
  rows,empty:=obj["inline_keyboard"].([]any)
  if !(len(obj)==1&&empty&&len(rows)==0){
   markup,valid=parseInlineKeyboard(obj);if !valid{fail(w,400,"Bad Request: unsupported reply markup");return}
  }
 }
 text,_:=p["text"].(string)
 if method=="editMessageText"&&!validText(text){fail(w,400,"Bad Request: invalid text");return}
 if chat<0{
  if _,hasMarkup:=p["reply_markup"];hasMarkup||method=="editMessageReplyMarkup"{fail(w,400,"Bad Request: group markup not implemented");return}
  if method=="deleteMessage"{s.deleteGroupBatch(w,chat,[]int64{id});return}
  s.editGroupText(w,chat,id,s.bot.ID,text,false);return
 }
 s.mu.Lock();defer s.mu.Unlock()
 index:=s.messageIndex(chat,id)
 if index<0{fail(w,400,"Bad Request: message not found");return}
 m:=s.messages[index]
 if m.Invoice!=nil||m.SuccessfulPayment!=nil||m.RefundedPayment!=nil{fail(w,400,"Bad Request: payment messages cannot be mutated in this subset");return}
 if (m.Document!=nil||len(m.Photo)>0)&&method!="deleteMessage"{fail(w,400,"Bad Request: use editMessageCaption for media captions");return}
 if method=="deleteMessage"{
  if time.Now().Unix()-m.Date>=48*60*60{fail(w,400,"Bad Request: message cannot be deleted");return}
  before:=s.checkpoint()
  // Copy on write: historical update and reply payloads remain immutable.
  next:=make([]Message,0,len(s.messages)-1);next=append(next,s.messages[:index]...);next=append(next,s.messages[index+1:]...);s.messages=next
  if !s.commitState(w,before){return};send(w,200,true,"");return
 }
 if !m.From.IsBot||m.From.ID!=s.bot.ID{fail(w,400,"Bad Request: message cannot be edited");return}
 if method=="editMessageText"&&m.Text==text&&reflect.DeepEqual(m.ReplyMarkup,markup)||method=="editMessageReplyMarkup"&&reflect.DeepEqual(m.ReplyMarkup,markup){fail(w,400,"Bad Request: message is not modified");return}
 before:=s.checkpoint()
 if method=="editMessageText"{m.Text=text;m.Entities=nil}
 m.ReplyMarkup=markup;m.EditDate=time.Now().Unix()
 s.messages[index]=m
 if !s.commitState(w,before){return};send(w,200,m,"")
}
