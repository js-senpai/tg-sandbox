package runtime

import (
 "net/http"
 "unicode/utf8"
)

func validGroupDescription(value string)bool{
 return utf8.ValidString(value)&&utf8.RuneCountInString(value)<=255
}

// Mutate the current chat projection, not immutable historical message/update
// payloads. Linked projections are committed together using the shared guard.
func(s *server)administerChat(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r)
 if err!=nil{fail(w,400,"Bad Request: invalid chat parameters");return}
 for k:=range p{
  if k=="chat_id"||method=="setChatTitle"&&k=="title"||method=="setChatDescription"&&k=="description"{continue}
  fail(w,400,"Bad Request: unsupported chat parameter");return
 }
 id,ok:=intParam(p,"chat_id",0)
 if !ok||id>=0{fail(w,400,"Bad Request: invalid group or channel ID");return}
 value:=""
 switch method{
 case "setChatTitle":
  var valid bool;value,valid=p["title"].(string)
  if !valid||!validGroupTitle(value){fail(w,400,"Bad Request: invalid chat title");return}
 case "setChatDescription":
  if v,exists:=p["description"];exists{
   var valid bool;value,valid=v.(string)
   if !valid||!validGroupDescription(value){fail(w,400,"Bad Request: invalid chat description");return}
  }
 }
 all,unlock:=s.lockAccountPartitions();defer unlock()
 g,ok:=s.groups[id]
 if !ok{fail(w,400,"Bad Request: chat not found");return}
 actor:=g.Members[s.bot.ID]
 linked:=linkedGroups(all,id)
 if method=="leaveChat"{
  if actor.Status=="left"{send(w,200,true,"");return}
  if !memberPresent(actor){fail(w,403,"Forbidden: bot is not a member");return}
  next:=GroupMembership{Status:"left"}
  for _,b:=range linked{if membershipEvent(b,g,s.bot.ID,actor,next)&&len(b.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}}
  before:=map[*server]snapshot{}
  updated:=copyGroup(g);updated.Members[s.bot.ID]=next
  actingUser:=s.effectiveBot("")
  for _,b:=range linked{
   before[b]=b.capture();b.groups[id]=copyGroup(updated)
   if membershipEvent(b,g,s.bot.ID,actor,next){emitMembershipAs(b,g,s.bot.ID,actor,next,actingUser)}
  }
  if !s.commitAccounts(w,before){return}
  send(w,200,true,"");return
 }
 if actor.Status!="administrator"||!actor.Rights.CanChangeInfo{fail(w,403,"Forbidden: insufficient chat administration rights");return}
 if method=="setChatTitle"{
  if g.Chat.Title==value{send(w,200,true,"");return}
  g.Chat.Title=value
 }else{
  if g.Description==value{send(w,200,true,"");return}
  g.Description=value
 }
 before:=map[*server]snapshot{}
 for _,b:=range linked{before[b]=b.capture();b.groups[id]=copyGroup(g)}
 if !s.commitAccounts(w,before){return}
 send(w,200,true,"")
}
