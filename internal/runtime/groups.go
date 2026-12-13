package runtime

import (
 "net/http"
 "sort"
 "strconv"
 "strings"
 "unicode/utf8"
)

const maxGroups=100

// Groups may be explicitly shared across bot partitions. Roles and can_send_messages
// are control-plane state; they do not imply full Telegram admin privileges.
type GroupMembership struct {
 Status string `json:"status"`
 CanSendMessages bool `json:"can_send_messages"`
 Rights GroupAdminRights `json:"rights,omitempty"`
 PromotedBy int64 `json:"promoted_by,omitempty"`
}
type VirtualGroup struct {
 Chat Chat `json:"chat"`
 OwnerID int64 `json:"owner_id"`
 Members map[int64]GroupMembership `json:"members"`
 MessagesDisabled bool `json:"messages_disabled,omitempty"`
 Description string `json:"description,omitempty"`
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
 if kind=="supergroup"||kind=="channel"{return -1000000000000-bot*1000-seq}
 return -bot*1000-seq
}
func validGroupTitle(v string)bool{return utf8.ValidString(v)&&strings.TrimSpace(v)!=""&&utf8.RuneCountInString(v)<=128}
func(s *server)validGroups()bool{
 if s.nextGroup<0||s.nextGroup>maxGroups||len(s.groups)>maxGroups{return false}
 local:=map[int64]bool{}
 for id,g:=range s.groups{
  if id!=g.Chat.ID||!validGroupDescription(g.Description)||!validGroupTitle(g.Chat.Title)||g.Chat.FirstName!=""||g.Chat.Username!=""||(g.Chat.Type!="group"&&g.Chat.Type!="supergroup"&&g.Chat.Type!="channel"){return false}
  origin,seq:=groupOrigin(g.Chat)
  if origin<1||seq<1||seq>maxGroups||len(g.Members)>maxAccounts+maxBots{return false}
  if origin==s.bot.ID{if seq>s.nextGroup||local[seq]{return false};local[seq]=true}
  if _,ok:=s.accounts[g.OwnerID];!ok{return false}
  if g.Members[g.OwnerID]!=(GroupMembership{Status:"creator",CanSendMessages:true}){return false}
  if _,ok:=g.Members[s.bot.ID];!ok{return false}
  for uid,m:=range g.Members{
   if _,bot:=s.environment.bots[uid];!bot{if _,ok:=s.accounts[uid];!ok{return false}}
   if m.Status!="administrator"&&(m.Rights!=(GroupAdminRights{})||m.PromotedBy!=0){return false}
   if g.Chat.Type!="channel"&&(m.Rights.CanPostMessages||m.Rights.CanEditMessages){return false}
   switch m.Status{
   case "creator":if uid!=g.OwnerID||!m.CanSendMessages{return false}
   case "administrator":
    if !m.CanSendMessages{return false}
    if m.PromotedBy!=0{if s.environment.bots[m.PromotedBy]==nil||g.Members[m.PromotedBy].Status==""||uid==m.PromotedBy{return false}}
   case "member":
   case "restricted","kicked":
    if m.CanSendMessages||s.environment.bots[uid]!=nil||m.Status=="restricted"&&g.Chat.Type!="supergroup"{return false}
   case "left":if m.CanSendMessages{return false}
   default:return false
   }
  }
 }
 return int64(len(local))==s.nextGroup
}
func memberPresent(m GroupMembership)bool{return m.Status=="creator"||m.Status=="administrator"||m.Status=="member"||m.Status=="restricted"}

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
   if !strictJSON(w,r,&p)||!validGroupTitle(p.Title)||(p.Type!="group"&&p.Type!="supergroup"&&p.Type!="channel"){fail(w,400,"Bad Request: invalid group");return}
   s.mu.Lock();defer s.mu.Unlock()
   if _,ok:=s.accounts[p.OwnerID];!ok{fail(w,400,"Bad Request: owner not found");return}
   if s.nextGroup>=maxGroups||len(s.groups)>=maxGroups{fail(w,429,"Sandbox group capacity reached");return}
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
 if len(parts)==2&&parts[1]=="attach"{if r.Method!="POST"{fail(w,405,"Method not allowed");return};s.attachGroup(w,r,id);return}
 if len(parts)!=2||(parts[1]!="members"&&parts[1]!="messages"&&parts[1]!="edit"){fail(w,404,"Unknown group control method");return}
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 if parts[1]=="members"{s.setGroupMember(w,r,id);return}
 if parts[1]=="edit"{s.controlGroupEdit(w,r,id);return}
 s.injectGroupText(w,r,id)
}
func(s *server)setGroupMember(w http.ResponseWriter,r *http.Request,id int64){
 var p struct{UserID int64 `json:"user_id"`;Status string `json:"status"`;CanSend *bool `json:"can_send_messages"`;Rights *GroupAdminRights `json:"rights"`}
 if !strictJSON(w,r,&p)||(p.Status!="member"&&p.Status!="administrator"&&p.Status!="left"){fail(w,400,"Bad Request: invalid membership");return}
 canSend:=p.Status!="left"
 if p.CanSend!=nil{canSend=*p.CanSend}
 if p.Status=="administrator"&&!canSend||p.Status=="left"&&canSend{fail(w,400,"Bad Request: inconsistent membership permission");return}
 var rights GroupAdminRights
 if p.Rights!=nil{if p.Status!="administrator"{fail(w,400,"Bad Request: rights require administrator status");return};rights=*p.Rights}
 s.changeGroupMembership(w,id,p.UserID,GroupMembership{Status:p.Status,CanSendMessages:canSend,Rights:rights})
}
func(s *server)groupMemberWire(id int64,m GroupMembership,kind string)map[string]any{
 user:=s.accounts[id].User
 if b:=s.environment.bots[id];b!=nil{user=b.effectiveBot("")}
 status:=m.Status;if status==""{status="left"}
 result:=map[string]any{"status":status,"user":user}
 if status=="creator"{result["is_anonymous"]=false}
 if status=="administrator"{
  result["is_anonymous"]=false;result["can_be_edited"]=m.PromotedBy==s.bot.ID;result["can_manage_chat"]=true
  for _,name:=range []string{"can_delete_messages","can_manage_video_chats","can_restrict_members","can_promote_members","can_change_info","can_invite_users","can_post_stories","can_edit_stories","can_delete_stories","can_send_welcome_messages","can_pin_messages","can_manage_topics"}{result[name]=false}
  result["can_delete_messages"]=m.Rights.CanDeleteMessages;result["can_restrict_members"]=m.Rights.CanRestrictMembers;result["can_promote_members"]=m.Rights.CanPromoteMembers;result["can_change_info"]=m.Rights.CanChangeInfo
  if kind=="channel"{result["can_post_messages"]=m.Rights.CanPostMessages;result["can_edit_messages"]=m.Rights.CanEditMessages}
 }
 if status=="kicked"{result["until_date"]=int64(0)}
 if status=="restricted"{result["is_member"]=true;result["until_date"]=int64(0);for k,v:=range groupPermissions(false){result[k]=v}}
 return result
}
func(s *server)groupQuery(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r)
 if err!=nil{fail(w,400,"Bad Request: invalid chat parameters");return}
 count:=1;if method=="getChatMember"{count=2}
 id,ok:=intParam(p,"chat_id",0)
 if !ok||id==0||len(p)!=count{fail(w,400,"Bad Request: invalid chat parameters");return}
 _,unlock:=s.lockAccountPartitions();defer unlock()
 if id>0&&method=="getChat"{
  if a,ok:=s.accounts[id];ok&&a.Started&&!a.Blocked{send(w,200,a.chat(),"");return}
  fail(w,400,"Bad Request: chat not found");return
 }
 g,ok:=s.groups[id]
 if !ok{fail(w,400,"Bad Request: chat not found");return}
 if !memberPresent(g.Members[s.bot.ID]){fail(w,403,"Forbidden: bot is not a group member");return}
 switch method{
 case "getChat":
  result:=map[string]any{"id":g.Chat.ID,"type":g.Chat.Type,"title":g.Chat.Title}
  if g.Description!=""{result["description"]=g.Description}
  if g.Chat.Type!="channel"{result["permissions"]=groupPermissions(!g.MessagesDisabled)}
  send(w,200,result,"")
 case "getChatMemberCount":
  n:=0;for _,m:=range g.Members{if memberPresent(m){n++}};send(w,200,n,"")
 case "getChatMember":
  uid,ok:=intParam(p,"user_id",0)
  if !ok||uid<1{fail(w,400,"Bad Request: invalid user ID");return}
  if s.environment.bots[uid]!=nil{if _,ok:=g.Members[uid];!ok{fail(w,400,"Bad Request: user not found");return}}else if _,ok:=s.accounts[uid];!ok{fail(w,400,"Bad Request: user not found");return}
  send(w,200,s.groupMemberWire(uid,g.Members[uid],g.Chat.Type),"")
 case "getChatAdministrators":
  ids:=[]int64{}
  for uid,m:=range g.Members{if s.environment.bots[uid]==nil&&(m.Status=="creator"||m.Status=="administrator"){ids=append(ids,uid)}}
  sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
  result:=[]map[string]any{}
  for _,uid:=range ids{result=append(result,s.groupMemberWire(uid,g.Members[uid],g.Chat.Type))}
  send(w,200,result,"")
 }
}
func(s *server)injectGroupText(w http.ResponseWriter,r *http.Request,id int64){
 var p struct{UserID int64 `json:"user_id"`;Text string `json:"text"`;ReplyToMessageID int64 `json:"reply_to_message_id"`}
 if !strictJSON(w,r,&p)||!validText(p.Text)||p.ReplyToMessageID<0{fail(w,400,"Bad Request: invalid group message");return}
 s.sharedGroupText(w,id,p.UserID,p.Text,p.ReplyToMessageID,false,true)
}
func(s *server)sendGroupText(w http.ResponseWriter,id int64,text string,replyID int64,allowMissing bool){
 s.sharedGroupText(w,id,s.bot.ID,text,replyID,allowMissing,false)
}
