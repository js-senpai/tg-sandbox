package runtime

import (
 "net/http"
 "sort"
 "strconv"
 "time"
)

const businessReplyWindow int64=86400
const maxBusinessChats=10000
const maxBusinessClock int64=253402300799 // last second of year 9999

// Business chat state is separate from ordinary bot memberships.
type BusinessChatState struct {
 ConnectionID string `json:"business_connection_id"`
 ChatID int64 `json:"chat_id"`
 Enabled bool `json:"enabled"`
 LastIncoming int64 `json:"last_incoming,omitempty"`
}
func cloneBusinessChats(in map[string]BusinessChatState)map[string]BusinessChatState{
 out:=make(map[string]BusinessChatState,len(in))
 for k,v:=range in{out[k]=v}
 return out
}
func businessChatKey(cid string,peer int64)string{return cid+":"+strconv.FormatInt(peer,10)}
func(s *server)findBusinessConnection(cid string)(BusinessConnection,bool){
 for _,c:=range s.businessConnections{if c.ID==cid{return c,true}}
 return BusinessConnection{},false
}
func(s *server)validBusinessMessages()bool{
 if len(s.businessChats)>maxBusinessChats||len(s.businessMessages)>10000||s.businessClock<0||s.businessClock>maxBusinessClock||s.nextBusinessMessage<0{return false}
 for k,ch:=range s.businessChats{
  c,ok:=s.findBusinessConnection(ch.ConnectionID)
  if !ok||ch.ChatID==c.UserChatID||k!=businessChatKey(ch.ConnectionID,ch.ChatID)||ch.LastIncoming<0||ch.LastIncoming>s.businessClock{return false}
  if _,ok=s.accounts[ch.ChatID];!ok{return false}
 }
 readCount:=0
 var previous int64
 for _,m:=range s.businessMessages{
  c,ok:=s.findBusinessConnection(m.BusinessConnectionID)
  if !ok||m.ID<=previous||m.ID>s.nextBusinessMessage||m.Date<=0||m.Date>s.businessClock{return false}
  if _,ok=s.businessChats[businessChatKey(m.BusinessConnectionID,m.Chat.ID)];!ok{return false}
  if m.SenderBusinessBot==nil{
   if m.From.ID!=m.Chat.ID{return false}
  }else if m.From.ID!=c.UserChatID||m.SenderBusinessBot.ID!=s.bot.ID{return false}
  if s.businessReads[m.ID]{if m.SenderBusinessBot!=nil{return false};readCount++}
  previous=m.ID
 }
 return readCount==len(s.businessReads)
}
// This clock is deliberately frozen on first use. Ordinary Bot API messages
// still use wall time. The control plane advances only the business clock.
func(s *server)businessNow()int64{
 if s.businessClock==0{return time.Now().Unix()}
 return s.businessClock
}
func(s *server)controlBusinessMessages(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"&&r.Method!="POST"{fail(w,405,"Method not allowed");return}
 switch r.URL.Path{
 case "/sandbox/v1/business/clock":
  if r.Method=="GET"{
   s.mu.Lock();defer s.mu.Unlock()
   send(w,200,map[string]int64{"unix_time":s.businessNow()},"");return
  }
  var p struct{AdvanceSeconds int64 `json:"advance_seconds"`}
  if !strictJSON(w,r,&p)||p.AdvanceSeconds<=0||p.AdvanceSeconds>366*86400{fail(w,400,"Bad Request: invalid business clock advance");return}
  s.mu.Lock();defer s.mu.Unlock()
  now:=s.businessNow()
  if now>maxBusinessClock-p.AdvanceSeconds{fail(w,400,"Bad Request: business clock out of range");return}
  before:=s.checkpoint();s.businessClock=now+p.AdvanceSeconds
  if !s.commitState(w,before){return}
  send(w,200,map[string]int64{"unix_time":s.businessClock},"")
 case "/sandbox/v1/business/chats":
  if r.Method=="GET"{
   s.mu.Lock();defer s.mu.Unlock()
   list:=make([]BusinessChatState,0,len(s.businessChats))
   for _,ch:=range s.businessChats{list=append(list,ch)}
   sort.Slice(list,func(i,j int)bool{if list[i].ConnectionID==list[j].ConnectionID{return list[i].ChatID<list[j].ChatID};return list[i].ConnectionID<list[j].ConnectionID})
   send(w,200,list,"");return
  }
  var p struct{ConnectionID string `json:"business_connection_id"`;ChatID int64 `json:"chat_id"`;Enabled *bool `json:"enabled"`}
  if !strictJSON(w,r,&p)||p.ConnectionID==""||p.Enabled==nil{fail(w,400,"Bad Request: invalid business chat");return}
  s.mu.Lock();defer s.mu.Unlock()
  c,ok:=s.findBusinessConnection(p.ConnectionID)
  _,peerOK:=s.accounts[p.ChatID]
  if !ok||!peerOK||p.ChatID==c.UserChatID{fail(w,400,"Bad Request: business connection or chat not found");return}
  if *p.Enabled&&!c.IsEnabled{fail(w,403,"Forbidden: business connection disabled");return}
  key:=businessChatKey(c.ID,p.ChatID)
  ch,exists:=s.businessChats[key]
  if !exists{
   if !*p.Enabled{fail(w,400,"Bad Request: business chat not selected");return}
   if len(s.businessChats)>=maxBusinessChats{fail(w,429,"Sandbox business chat capacity reached");return}
   ch=BusinessChatState{ConnectionID:c.ID,ChatID:p.ChatID}
  }
  before:=s.checkpoint()
  if ch.Enabled!=*p.Enabled{ch.LastIncoming=0}
  ch.Enabled=*p.Enabled;s.businessChats[key]=ch
  if !s.commitState(w,before){return}
  send(w,200,ch,"")
 case "/sandbox/v1/business/messages":
  if r.Method=="GET"{
   q:=r.URL.Query()
   cid:=q.Get("business_connection_id")
   if len(q)!=1||len(q["business_connection_id"])!=1||cid==""{fail(w,400,"Bad Request: business connection ID required");return}
   s.mu.Lock();defer s.mu.Unlock()
   if _,ok:=s.findBusinessConnection(cid);!ok{fail(w,400,"Bad Request: business connection not found");return}
   list:=[]Message{}
   for _,m:=range s.businessMessages{if m.BusinessConnectionID==cid{list=append(list,m)}}
   send(w,200,list,"");return
  }
  var p struct{ConnectionID string `json:"business_connection_id"`;ChatID int64 `json:"chat_id"`;Text string `json:"text"`}
  if !strictJSON(w,r,&p)||p.ConnectionID==""||!validText(p.Text){fail(w,400,"Bad Request: invalid business message");return}
  s.mu.Lock();defer s.mu.Unlock()
  c,ok:=s.findBusinessConnection(p.ConnectionID)
  peer,peerOK:=s.accounts[p.ChatID]
  if !ok||!peerOK||p.ChatID==c.UserChatID{fail(w,400,"Bad Request: business connection or chat not found");return}
  key:=businessChatKey(c.ID,p.ChatID)
  ch:=s.businessChats[key]
  if !c.IsEnabled||!ch.Enabled{fail(w,403,"Forbidden: business chat not accessible");return}
  if len(s.businessMessages)>=10000||!s.businessMessageUpdatesDisabled&&len(s.updates)>=10000{fail(w,429,"Sandbox business message capacity reached");return}
  before:=s.checkpoint()
  s.businessClock=s.businessNow();ch.LastIncoming=s.businessClock;s.businessChats[key]=ch
  s.nextBusinessMessage++
  m:=Message{ID:s.nextBusinessMessage,From:peer.User,Chat:peer.chat(),Date:s.businessClock,Text:p.Text,BusinessConnectionID:c.ID}
  s.businessMessages=append(s.businessMessages,m)
  if !s.businessMessageUpdatesDisabled{s.enqueue(Update{BusinessMessage:&m})}
  if !s.commitState(w,before){return}
  send(w,200,m,"")
 default:fail(w,404,"Unknown business control method")
 }
}
func(s *server)sendBusinessMessage(w http.ResponseWriter,p map[string]any){
 for k:=range p{if k!="business_connection_id"&&k!="chat_id"&&k!="text"{fail(w,400,"Bad Request: unsupported business sendMessage parameter");return}}
 cid,ok:=p["business_connection_id"].(string)
 peerID,idOK:=intParam(p,"chat_id",0)
 text,textOK:=p["text"].(string)
 if !ok||cid==""||!idOK||!textOK||!validText(text){fail(w,400,"Bad Request: invalid business message");return}
 s.mu.Lock();defer s.mu.Unlock()
 c,ok:=s.findBusinessConnection(cid)
 peer,peerOK:=s.accounts[peerID]
 if !ok||!peerOK||peerID==c.UserChatID{fail(w,400,"Bad Request: business connection or chat not found");return}
 ch:=s.businessChats[businessChatKey(cid,peerID)]
 now:=s.businessNow()
 if !c.IsEnabled||!ch.Enabled||!c.Rights.CanReply||ch.LastIncoming==0||now<ch.LastIncoming||now-ch.LastIncoming>=businessReplyWindow{
  fail(w,403,"Forbidden: business reply not permitted");return
 }
 if len(s.businessMessages)>=10000{fail(w,429,"Sandbox business message capacity reached");return}
 before:=s.checkpoint()
 s.nextBusinessMessage++
 bot:=s.effectiveBot("")
 owner:=s.accounts[c.UserChatID]
 m:=Message{ID:s.nextBusinessMessage,From:owner.User,Chat:peer.chat(),Date:now,Text:text,BusinessConnectionID:cid,SenderBusinessBot:&bot}
 s.businessMessages=append(s.businessMessages,m)
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
