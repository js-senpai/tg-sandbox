package runtime

import (
 "net/http"
 "reflect"
 "time"
)

// IDs retain their allocating bot and sequence after attachment.
func groupOrigin(chat Chat)(int64,int64){
 n:=-chat.ID
 if chat.Type=="supergroup"||chat.Type=="channel"{n-=1000000000000}
 if n<=0{return 0,0}
 return n/1000,n%1000
}
func groupHistory(s *server,id int64)[]Message{
 list:=[]Message{}
 for _,m:=range s.messages{if m.Chat.ID==id{list=append(list,m)}}
 return list
}
func linkedGroups(all []*server,id int64)[]*server{
 out:=[]*server{}
 for _,b:=range all{if _,ok:=b.groups[id];ok{out=append(out,b)}}
 return out
}
func copyGroup(g VirtualGroup)VirtualGroup{
 out:=g;out.Members=make(map[int64]GroupMembership,len(g.Members))
 for uid,m:=range g.Members{out.Members[uid]=m}
 return out
}
// Startup verification: shared groups cannot silently diverge or reference
// missing bot partitions or ambiguous local identities.
func(reg *botRegistry)validSharedGroups()bool{
 for _,b:=range reg.bots{
  for id,g:=range b.groups{
   origin,_:=groupOrigin(g.Chat)
   source:=reg.bots[origin]
   if source==nil||!reflect.DeepEqual(source.groups[id],g){return false}
   history:=groupHistory(source,id)
   if !reflect.DeepEqual(history,groupHistory(b,id)){return false}
   for uid:=range g.Members{
    if other:=reg.bots[uid];other!=nil{
     if !reflect.DeepEqual(other.groups[id],g){return false}
    }else if origin!=b.bot.ID||len(g.Members)>0{
     a,ok:=b.accounts[uid]
     if !ok{return false}
     // Any group with multiple linked bots must use shared human identities.
     linked:=0
     for bid:=range g.Members{if reg.bots[bid]!=nil{linked++}}
     if linked>1&&(!a.SharedIdentity||uid==defaultUserID){return false}
    }
   }
  }
 }
 return true
}
func membershipEvent(b *server,g VirtualGroup,uid int64,old,next GroupMembership)bool{
 status:=old.Status;if status==""{status="left"}
 if status==next.Status&&old.Rights==next.Rights{return false}
 if uid==b.bot.ID{return !b.myChatMemberUpdatesDisabled}
 return b.chatMemberUpdates&&g.Members[b.bot.ID].Status=="administrator"
}
func emitMembership(b *server,g VirtualGroup,uid int64,old,next GroupMembership){
 emitMembershipAs(b,g,uid,old,next,b.accounts[g.OwnerID].User)
}
func emitMembershipAs(b *server,g VirtualGroup,uid int64,old,next GroupMembership,actor User){
 event:=&ChatMemberUpdated{Chat:g.Chat,From:actor,Date:time.Now().Unix(),OldChatMember:b.groupMemberWire(uid,old,g.Chat.Type),NewChatMember:b.groupMemberWire(uid,next,g.Chat.Type)}
 if uid==b.bot.ID{b.enqueue(Update{MyChatMember:event})}else{b.enqueue(Update{ChatMember:event})}
}
func(s *server)attachGroup(w http.ResponseWriter,r *http.Request,id int64){
 var p struct{BotID int64 `json:"bot_id"`}
 if !strictJSON(w,r,&p)||p.BotID<=0||p.BotID==s.bot.ID{fail(w,400,"Bad Request: invalid target bot");return}
 all,unlock:=s.lockAccountPartitions();defer unlock()
 g,ok:=s.groups[id]
 if !ok{fail(w,404,"Sandbox group not found");return}
 target:=s.environment.bots[p.BotID]
 if target==nil{fail(w,404,"Sandbox target bot not found");return}
 if existing,ok:=target.groups[id];ok{send(w,200,existing,"");return}
 for uid:=range g.Members{
  if s.environment.bots[uid]!=nil{continue}
  from,ok:=s.accounts[uid];to,exists:=target.accounts[uid]
  if !ok||!exists||!from.SharedIdentity||!to.SharedIdentity||from.User!=to.User||uid==defaultUserID{fail(w,409,"Sandbox group requires explicitly shared users attached to target bot");return}
 }
 history:=groupHistory(s,id)
 if len(target.groups)>=maxGroups||len(target.messages)+len(history)>10000{fail(w,429,"Sandbox group or history capacity reached");return}
 linked:=linkedGroups(all,id)
 next:=GroupMembership{Status:"member",CanSendMessages:true}
 old:=GroupMembership{}
 for _,b:=range append(append([]*server{},linked...),target){
  if membershipEvent(b,g,p.BotID,old,next)&&len(b.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}
 }
 before:=map[*server]snapshot{}
 g=copyGroup(g);g.Members[p.BotID]=next
 for _,b:=range linked{
  before[b]=b.capture();b.groups[id]=copyGroup(g)
  if membershipEvent(b,g,p.BotID,old,next){emitMembership(b,g,p.BotID,old,next)}
 }
 before[target]=target.capture();target.groups[id]=copyGroup(g)
 target.messages=append(target.messages,history...)
 for _,m:=range history{if m.ID>target.nextMessage{target.nextMessage=m.ID}}
 if membershipEvent(target,g,p.BotID,old,next){emitMembership(target,g,p.BotID,old,next)}
 if !s.commitAccounts(w,before){return}
 send(w,200,g,"")
}
func(s *server)changeGroupMembership(w http.ResponseWriter,id,uid int64,next GroupMembership){
 all,unlock:=s.lockAccountPartitions();defer unlock()
 g,ok:=s.groups[id];if !ok{fail(w,404,"Sandbox group not found");return}
 if uid==g.OwnerID{fail(w,400,"Bad Request: group owner is immutable");return}
 if g.Chat.Type!="channel"&&(next.Rights.CanPostMessages||next.Rights.CanEditMessages){fail(w,400,"Bad Request: channel rights require channel");return}
 linked:=linkedGroups(all,id)
 if other:=s.environment.bots[uid];other!=nil{
  if _,ok:=other.groups[id];!ok{fail(w,409,"Sandbox bot must attach to group first");return}
 }else{
  a,ok:=s.accounts[uid];if !ok{fail(w,400,"Bad Request: user not found");return}
  if len(linked)>1{
   for _,b:=range linked{
    member,ok:=b.accounts[uid]
    if !ok||!member.SharedIdentity||!a.SharedIdentity||member.User!=a.User||uid==defaultUserID{fail(w,409,"Sandbox shared group requires linked user identity");return}
   }
  }
 }
 old:=g.Members[uid]
 if old==next{send(w,200,g,"");return}
 for _,b:=range linked{if membershipEvent(b,g,uid,old,next)&&len(b.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}}
 before:=map[*server]snapshot{}
 updated:=copyGroup(g);updated.Members[uid]=next
 for _,b:=range linked{
  before[b]=b.capture()
  b.groups[id]=copyGroup(updated)
  if membershipEvent(b,g,uid,old,next){emitMembership(b,g,uid,old,next)}
 }
 if !s.commitAccounts(w,before){return}
 send(w,200,updated,"")
}
func(s *server)sharedGroupText(w http.ResponseWriter,id,uid int64,text string,replyID int64,allowMissing,incoming bool){
 all,unlock:=s.lockAccountPartitions();defer unlock()
 g,ok:=s.groups[id]
 if !ok{if incoming{fail(w,404,"Sandbox group not found")}else{fail(w,400,"Bad Request: chat not found")};return}
 from:=s.effectiveBot("")
 if incoming{
  a,ok:=s.accounts[uid];if !ok{fail(w,400,"Bad Request: user not found");return}
  from=a.User
 }
 member:=g.Members[uid]
 if !groupCanSend(g,member){fail(w,403,"Forbidden: group member cannot send");return}
 if g.Chat.Type=="channel"&&replyID!=0{fail(w,400,"Bad Request: channel replies not implemented");return}
 var reply *Message
 if replyID!=0{
  index:=s.messageIndex(id,replyID)
  if index<0&&!allowMissing{fail(w,400,"Bad Request: message to reply not found");return}
  if index>=0{copy:=s.messages[index];copy.ReplyToMessage=nil;reply=&copy}
 }
 linked:=linkedGroups(all,id)
 deliver:=map[*server]bool{}
 next:=int64(0)
 for _,b:=range linked{
  if b.nextMessage>next{next=b.nextMessage}
  if g.Chat.Type=="channel"{deliver[b]=incoming&&!b.channelPostUpdatesDisabled&&memberPresent(g.Members[b.bot.ID])}else{deliver[b]=incoming&&b.messageUpdates&&memberPresent(g.Members[b.bot.ID])&&b.groupTextVisible(g,text,reply)}
  if len(b.messages)>=10000||deliver[b]&&len(b.updates)>=10000{fail(w,429,"Sandbox capacity reached");return}
 }
 before:=map[*server]snapshot{}
 for _,b:=range linked{before[b]=b.capture()}
 s.nextMessage=next
 m:=s.addMessage(from,g.Chat,text);m.ReplyToMessage=reply
 if g.Chat.Type=="channel"{m.From=User{};sender:=g.Chat;m.SenderChat=&sender;m.Entities=nil}
 s.messages[len(s.messages)-1]=m
 for _,b:=range linked{
  if b!=s{b.nextMessage=m.ID;b.messages=append(b.messages,m)}
  if deliver[b]{if g.Chat.Type=="channel"{b.enqueue(Update{ChannelPost:&m})}else{b.enqueue(Update{Message:&m})}}
 }
 if !s.commitAccounts(w,before){return}
 send(w,200,m,"")
}
