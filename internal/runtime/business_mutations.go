package runtime

import (
 "encoding/json"
 "net/http"
 "strings"
 "sort"
)

type BusinessMessagesDeleted struct {
 BusinessConnectionID string `json:"business_connection_id"`
 Chat Chat `json:"chat"`
 MessageIDs []int64 `json:"message_ids"`
}

func(s *server)businessMessageIndex(cid string,id int64)int{
 for i,m:=range s.businessMessages{if m.BusinessConnectionID==cid&&m.ID==id{return i}}
 return -1
}
func(s *server)businessActive(c BusinessConnection,chat int64)bool{
 return c.IsEnabled&&s.businessChats[businessChatKey(c.ID,chat)].Enabled
}
func(s *server)businessRecent(c BusinessConnection,chat int64)bool{
 ch:=s.businessChats[businessChatKey(c.ID,chat)]
 now:=s.businessNow()
 return s.businessActive(c,chat)&&ch.LastIncoming>0&&now>=ch.LastIncoming&&now-ch.LastIncoming<businessReplyWindow
}
func businessIDs(v any)([]int64,bool){
 if str,ok:=v.(string);ok{
  d:=json.NewDecoder(strings.NewReader(str));d.UseNumber()
  var values []any
  if d.Decode(&values)!=nil||!json.Valid([]byte(str)){return nil,false}
  v=values
 }
 a,ok:=v.([]any)
 if !ok||len(a)<1||len(a)>100{return nil,false}
 ids:=make([]int64,0,len(a));seen:=map[int64]bool{}
 for _,v:=range a{
  if _,ok:=v.(json.Number);!ok{return nil,false}
  id,ok:=intParam(map[string]any{"id":v},"id",0)
  if !ok||id<1||seen[id]{return nil,false}
  seen[id]=true;ids=append(ids,id)
 }
 return ids,true
}
func(s *server)editBusinessMessage(w http.ResponseWriter,p map[string]any,fixture bool){
 if len(p)!=4{fail(w,400,"Bad Request: invalid business edit parameters");return}
 cid,ok:=p["business_connection_id"].(string)
 chat,ok2:=intParam(p,"chat_id",0);id,ok3:=intParam(p,"message_id",0)
 text,ok4:=p["text"].(string)
 if !ok||cid==""||!ok2||chat<1||!ok3||id<1||!ok4||!validText(text){fail(w,400,"Bad Request: invalid business edit");return}
 s.mu.Lock();defer s.mu.Unlock()
 c,ok:=s.findBusinessConnection(cid);i:=s.businessMessageIndex(cid,id)
 if !ok||i<0||s.businessMessages[i].Chat.ID!=chat{fail(w,400,"Bad Request: business message not found");return}
 m:=s.businessMessages[i]
 if !s.businessActive(c,chat)||fixture&&m.SenderBusinessBot!=nil||!fixture&&(!c.Rights.CanReply||!s.businessRecent(c,chat)||m.SenderBusinessBot==nil){
  fail(w,403,"Forbidden: business edit not permitted");return
 }
 if m.Text==text{fail(w,400,"Bad Request: message is not modified");return}
 if fixture&&!s.editedBusinessUpdatesDisabled&&len(s.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}
 before:=s.checkpoint()
 m.Text=text;m.Entities=nil;m.EditDate=s.businessNow()
 s.businessMessages[i]=m
 if fixture&&!s.editedBusinessUpdatesDisabled{s.enqueue(Update{EditedBusinessMessage:&m})}
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
func(s *server)businessBotMutation(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
 if method=="deleteBusinessMessages"{s.deleteBusiness(w,p,false);return}
 if len(p)!=3{fail(w,400,"Bad Request: invalid read parameters");return}
 cid,ok:=p["business_connection_id"].(string)
 chat,ok2:=intParam(p,"chat_id",0);id,ok3:=intParam(p,"message_id",0)
 if !ok||cid==""||!ok2||chat<1||!ok3||id<1{fail(w,400,"Bad Request: invalid read parameters");return}
 s.mu.Lock();defer s.mu.Unlock()
 c,ok:=s.findBusinessConnection(cid);i:=s.businessMessageIndex(cid,id)
 if !ok||i<0||s.businessMessages[i].Chat.ID!=chat{fail(w,400,"Bad Request: business message not found");return}
 if !c.Rights.CanReadMessages||!s.businessRecent(c,chat)||s.businessMessages[i].SenderBusinessBot!=nil{fail(w,403,"Forbidden: business read not permitted");return}
 before:=s.checkpoint();s.businessReads[id]=true
 if !s.commitState(w,before){return}
 send(w,200,true,"")
}
func(s *server)deleteBusiness(w http.ResponseWriter,p map[string]any,fixture bool){
 count:=2;if fixture{count=3}
 if len(p)!=count{fail(w,400,"Bad Request: invalid business delete parameters");return}
 cid,ok:=p["business_connection_id"].(string);ids,valid:=businessIDs(p["message_ids"])
 chat,chatOK:=intParam(p,"chat_id",0)
 if !ok||cid==""||!valid||fixture&&(!chatOK||chat<1){fail(w,400,"Bad Request: invalid business delete parameters");return}
 s.mu.Lock();defer s.mu.Unlock()
 c,ok:=s.findBusinessConnection(cid)
 if !ok{fail(w,400,"Bad Request: business connection not found");return}
 var peer Chat
 selected:=map[int64]bool{}
 for _,id:=range ids{
  i:=s.businessMessageIndex(cid,id)
  if i<0{fail(w,400,"Bad Request: business message not found");return}
  m:=s.businessMessages[i]
  if peer.ID==0{peer=m.Chat}
  if peer.ID!=m.Chat.ID||fixture&&chat!=m.Chat.ID{fail(w,400,"Bad Request: messages must be from same chat");return}
  if !s.businessActive(c,m.Chat.ID)||fixture&&m.SenderBusinessBot!=nil||!fixture&&!(c.Rights.CanDeleteAllMessages||c.Rights.CanDeleteSentMessages&&m.SenderBusinessBot!=nil){
   fail(w,403,"Forbidden: business delete not permitted");return
  }
  if !fixture&&s.businessNow()-m.Date>=48*3600{fail(w,400,"Bad Request: business message cannot be deleted");return}
  selected[id]=true
 }
 if fixture&&!s.deletedBusinessUpdatesDisabled&&len(s.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}
 before:=s.checkpoint()
 next:=make([]Message,0,len(s.businessMessages)-len(ids))
 for _,m:=range s.businessMessages{if !selected[m.ID]{next=append(next,m)}else{delete(s.businessReads,m.ID)}}
 s.businessMessages=next
 if fixture&&!s.deletedBusinessUpdatesDisabled{s.enqueue(Update{DeletedBusinessMessages:&BusinessMessagesDeleted{BusinessConnectionID:cid,Chat:peer,MessageIDs:ids}})}
 if !s.commitState(w,before){return}
 send(w,200,true,"")
}
func(s *server)controlBusinessMutation(w http.ResponseWriter,r *http.Request){
 if r.URL.Path=="/sandbox/v1/business/reads"{
  if r.Method!="GET"{fail(w,405,"Method not allowed");return}
  q:=r.URL.Query();cid:=q.Get("business_connection_id")
  if len(q)!=1||len(q["business_connection_id"])!=1||cid==""{fail(w,400,"Bad Request: business connection ID required");return}
  s.mu.Lock();defer s.mu.Unlock()
  if _,ok:=s.findBusinessConnection(cid);!ok{fail(w,400,"Bad Request: business connection not found");return}
  ids:=[]int64{}
  for _,m:=range s.businessMessages{if m.BusinessConnectionID==cid&&s.businessReads[m.ID]{ids=append(ids,m.ID)}}
  sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
  send(w,200,ids,"");return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
 if r.URL.Path=="/sandbox/v1/business/edit"{s.editBusinessMessage(w,p,true);return}
 s.deleteBusiness(w,p,true)
}
