package runtime

import (
 "net/http"
 "sort"
 "strconv"
 "strings"
 "unicode/utf8"
 "time"
)

const maxGroups=100

// The initial group fixture is partition-local. Roles and can_send_messages
// are control-plane state; they do not imply full Telegram admin privileges.
type GroupMembership struct {
 Status string `json:"status"`
 CanSendMessages bool `json:"can_send_messages"`
}
type VirtualGroup struct {
 Chat Chat `json:"chat"`
 OwnerID int64 `json:"owner_id"`
 Members map[int64]GroupMembership `json:"members"`
}
func cloneGroups(in map[int64]VirtualGroup)map[int64]VirtualGroup{
 out:=make(map[int64]VirtualGroup,len(in))
 for id,g:=range in{
  members:=make(map[int64]GroupMembership,len(g.Members))
  for uid,m:=range g.Members{members[uid]=m}
  g.Members=members;out[id]=g
 }
 return out
}
func groupChatID(bot,seq int64,kind string)int64{
 if kind=="supergroup"{return -1000000000000-bot*1000-seq}
 return -bot*1000-seq
}
func validGroupTitle(v string)bool{return utf8.ValidString(v)&&strings.TrimSpace(v)!=""&&utf8.RuneCountInString(v)<=128}
func(s *server)validGroups()bool{
 if s.nextGroup<0||s.nextGroup>maxGroups||int64(len(s.groups))!=s.nextGroup{return false}
 for id,g:=range s.groups{
  if id!=g.Chat.ID||!validGroupTitle(g.Chat.Title)||g.Chat.FirstName!=""||g.Chat.Username!=""||(g.Chat.Type!="group"&&g.Chat.Type!="supergroup"){return false}
  seq:=-id-s.bot.ID*1000
  if g.Chat.Type=="supergroup"{seq-=1000000000000}
  if seq<1||seq>s.nextGroup||len(g.Members)>maxAccounts+1{return false}
  if _,ok:=s.accounts[g.OwnerID];!ok{return false}
  if g.Members[g.OwnerID]!=(GroupMembership{Status:"creator",CanSendMessages:true}){return false}
  if _,ok:=g.Members[s.bot.ID];!ok{return false}
  for uid,m:=range g.Members{
   if uid!=s.bot.ID{if _,ok:=s.accounts[uid];!ok{return false}}
   switch m.Status{
   case "creator":if uid!=g.OwnerID||!m.CanSendMessages{return false}
   case "administrator":if !m.CanSendMessages{return false}
   case "member":
   case "left":if m.CanSendMessages{return false}
   default:return false
   }
  }
 }
 return true
}
func memberPresent(m GroupMembership)bool{return m.Status=="creator"||m.Status=="administrator"||m.Status=="member"}

func(s *server)controlGroups(w http.ResponseWriter,r *http.Request){
 if r.URL.Path=="/sandbox/v1/groups/privacy"{s.controlGroupPrivacy(w,r);return}
 if r.URL.Path=="/sandbox/v1/groups"{
  switch r.Method{
  case "GET":
   s.mu.Lock();defer s.mu.Unlock()
   list:=make([]VirtualGroup,0,len(s.groups))
   for _,g:=range s.groups{list=append(list,g)}
   sort.Slice(list,func(i,j int)bool{return list[i].Chat.ID<list[j].Chat.ID})
   send(w,200,list,"")
  case "POST":
   var p struct{Title string `json:"title"`;Type string `json:"type"`;OwnerID int64 `json:"owner_id"`}
   if !strictJSON(w,r,&p)||!validGroupTitle(p.Title)||(p.Type!="group"&&p.Type!="supergroup"){fail(w,400,"Bad Request: invalid group");return}
   s.mu.Lock();defer s.mu.Unlock()
   if _,ok:=s.accounts[p.OwnerID];!ok{fail(w,400,"Bad Request: owner not found");return}
   if s.nextGroup>=maxGroups{fail(w,429,"Sandbox group capacity reached");return}
   before:=s.checkpoint()
   s.nextGroup++
   id:=groupChatID(s.bot.ID,s.nextGroup,p.Type)
   g:=VirtualGroup{Chat:Chat{ID:id,Type:p.Type,Title:p.Title},OwnerID:p.OwnerID,Members:map[int64]GroupMembership{p.OwnerID:{Status:"creator",CanSendMessages:true},s.bot.ID:{Status:"member",CanSendMessages:true}}}
   s.groups[id]=g
   if !s.commitState(w,before){return}
   send(w,200,g,"")
  default:fail(w,405,"Method not allowed")
  }
  return
 }
 rest:=strings.TrimPrefix(r.URL.Path,"/sandbox/v1/groups/")
 parts:=strings.Split(rest,"/")
 id,err:=strconv.ParseInt(parts[0],10,64)
 if err!=nil||id>=0{fail(w,400,"Bad Request: invalid group ID");return}
 if len(parts)==1&&r.Method=="GET"{
  s.mu.Lock();defer s.mu.Unlock()
  g,ok:=s.groups[id];if !ok{fail(w,404,"Sandbox group not found");return}
  send(w,200,g,"");return
 }
 if len(parts)!=2||(parts[1]!="members"&&parts[1]!="messages"){fail(w,404,"Unknown group control method");return}
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 if parts[1]=="members"{s.setGroupMember(w,r,id);return}
 s.injectGroupText(w,r,id)
}
func(s *server)setGroupMember(w http.ResponseWriter,r *http.Request,id int64){
 var p struct{UserID int64 `json:"user_id"`;Status string `json:"status"`;CanSend *bool `json:"can_send_messages"`}
 if !strictJSON(w,r,&p)||(p.Status!="member"&&p.Status!="administrator"&&p.Status!="left"){fail(w,400,"Bad Request: invalid membership");return}
 canSend:=p.Status!="left"
 if p.CanSend!=nil{canSend=*p.CanSend}
 if p.Status=="administrator"&&!canSend||p.Status=="left"&&canSend{fail(w,400,"Bad Request: inconsistent membership permission");return}
 s.mu.Lock();defer s.mu.Unlock()
 g,ok:=s.groups[id]
 if !ok{fail(w,404,"Sandbox group not found");return}
 if p.UserID==g.OwnerID{fail(w,400,"Bad Request: group owner is immutable");return}
 if p.UserID!=s.bot.ID{if _,ok:=s.accounts[p.UserID];!ok{fail(w,400,"Bad Request: user not found");return}}
 m:=GroupMembership{Status:p.Status,CanSendMessages:canSend}
 previous:=g.Members[p.UserID]
 oldStatus:=previous.Status;if oldStatus==""{oldStatus="left"}
 statusChanged:=oldStatus!=m.Status
 own:=p.UserID==s.bot.ID
 deliver:=statusChanged&&(own&&!s.myChatMemberUpdatesDisabled||!own&&s.chatMemberUpdates&&g.Members[s.bot.ID].Status=="administrator")
 if deliver&&len(s.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}
 before:=s.checkpoint()
 g.Members[p.UserID]=m
 if deliver{
  event:=&ChatMemberUpdated{Chat:g.Chat,From:s.accounts[g.OwnerID].User,Date:time.Now().Unix(),OldChatMember:s.groupMemberWire(p.UserID,previous),NewChatMember:s.groupMemberWire(p.UserID,m)}
  if own{s.enqueue(Update{MyChatMember:event})}else{s.enqueue(Update{ChatMember:event})}
 }
 if !s.commitState(w,before){return}
 send(w,200,g,"")
}
func(s *server)groupMemberWire(id int64,m GroupMembership)map[string]any{
 user:=s.accounts[id].User
 if id==s.bot.ID{user=s.effectiveBot("")}
 status:=m.Status;if status==""{status="left"}
 result:=map[string]any{"status":status,"user":user}
 if status=="creator"{result["is_anonymous"]=false}
 if status=="administrator"{
  result["is_anonymous"]=false;result["can_be_edited"]=false;result["can_manage_chat"]=true
  for _,name:=range []string{"can_delete_messages","can_manage_video_chats","can_restrict_members","can_promote_members","can_change_info","can_invite_users","can_post_stories","can_edit_stories","can_delete_stories","can_pin_messages","can_manage_topics"}{result[name]=false}
 }
 return result
}
func(s *server)groupQuery(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r)
 if err!=nil{fail(w,400,"Bad Request: invalid chat parameters");return}
 count:=1;if method=="getChatMember"{count=2}
 id,ok:=intParam(p,"chat_id",0)
 if !ok||id==0||len(p)!=count{fail(w,400,"Bad Request: invalid chat parameters");return}
 s.mu.Lock();defer s.mu.Unlock()
 if id>0&&method=="getChat"{
  if a,ok:=s.accounts[id];ok&&a.Started&&!a.Blocked{send(w,200,a.chat(),"");return}
  fail(w,400,"Bad Request: chat not found");return
 }
 g,ok:=s.groups[id]
 if !ok{fail(w,400,"Bad Request: chat not found");return}
 if !memberPresent(g.Members[s.bot.ID]){fail(w,403,"Forbidden: bot is not a group member");return}
 switch method{
 case "getChat":send(w,200,g.Chat,"")
 case "getChatMemberCount":
  n:=0;for _,m:=range g.Members{if memberPresent(m){n++}};send(w,200,n,"")
 case "getChatMember":
  uid,ok:=intParam(p,"user_id",0)
  if !ok||uid<1{fail(w,400,"Bad Request: invalid user ID");return}
  if uid!=s.bot.ID{if _,ok:=s.accounts[uid];!ok{fail(w,400,"Bad Request: user not found");return}}
  send(w,200,s.groupMemberWire(uid,g.Members[uid]),"")
 case "getChatAdministrators":
  ids:=[]int64{}
  for uid,m:=range g.Members{if uid!=s.bot.ID&&(m.Status=="creator"||m.Status=="administrator"){ids=append(ids,uid)}}
  sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
  result:=[]map[string]any{}
  for _,uid:=range ids{result=append(result,s.groupMemberWire(uid,g.Members[uid]))}
  send(w,200,result,"")
 }
}
func(s *server)injectGroupText(w http.ResponseWriter,r *http.Request,id int64){
 var p struct{UserID int64 `json:"user_id"`;Text string `json:"text"`;ReplyToMessageID int64 `json:"reply_to_message_id"`}
 if !strictJSON(w,r,&p)||!validText(p.Text)||p.ReplyToMessageID<0{fail(w,400,"Bad Request: invalid group message");return}
 s.mu.Lock();defer s.mu.Unlock()
 g,ok:=s.groups[id];if !ok{fail(w,404,"Sandbox group not found");return}
 account,ok:=s.accounts[p.UserID]
 if !ok{fail(w,400,"Bad Request: user not found");return}
 member:=g.Members[p.UserID]
 if !memberPresent(member)||!member.CanSendMessages{fail(w,403,"Forbidden: group member cannot send");return}
 // Fixture history remains available even when the bot has left. Only a
 // joined bot receives updates; no private chat state is changed.
 var reply *Message
 if p.ReplyToMessageID!=0{
  index:=s.messageIndex(id,p.ReplyToMessageID)
  if index<0{fail(w,400,"Bad Request: message to reply not found");return}
  copy:=s.messages[index];copy.ReplyToMessage=nil;reply=&copy
 }
 deliver:=s.messageUpdates&&memberPresent(g.Members[s.bot.ID])&&s.groupTextVisible(g,p.Text,reply)
 if len(s.messages)>=10000||deliver&&len(s.updates)>=10000{fail(w,429,"Sandbox capacity reached");return}
 before:=s.checkpoint()
 m:=s.addMessage(account.User,g.Chat,p.Text);m.ReplyToMessage=reply;s.messages[len(s.messages)-1]=m
 if deliver{s.enqueue(Update{Message:&m})}
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
func(s *server)sendGroupText(w http.ResponseWriter,id int64,text string,replyID int64,allowMissing bool){
 s.mu.Lock();defer s.mu.Unlock()
 g,ok:=s.groups[id];if !ok{fail(w,400,"Bad Request: chat not found");return}
 member:=g.Members[s.bot.ID]
 if !memberPresent(member)||!member.CanSendMessages{fail(w,403,"Forbidden: bot cannot send to group");return}
 if len(s.messages)>=10000{fail(w,429,"Sandbox capacity reached");return}
 var reply *Message
 if replyID!=0{
  index:=s.messageIndex(id,replyID)
  if index<0&&!allowMissing{fail(w,400,"Bad Request: message to reply not found");return}
  if index>=0{copy:=s.messages[index];copy.ReplyToMessage=nil;reply=&copy}
 }
 before:=s.checkpoint()
 m:=s.addMessage(s.effectiveBot(""),g.Chat,text);m.ReplyToMessage=reply;s.messages[len(s.messages)-1]=m
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
