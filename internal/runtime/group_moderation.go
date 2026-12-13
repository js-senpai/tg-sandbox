package runtime

import "net/http"

// Deliberately limited rights. The control plane can grant these to an admin;
// Bot API promotion cannot grant rights the acting bot does not possess.
type GroupAdminRights struct {
 CanChangeInfo bool `json:"can_change_info,omitempty"`
 CanPostMessages bool `json:"can_post_messages,omitempty"`
 CanEditMessages bool `json:"can_edit_messages,omitempty"`
 CanDeleteMessages bool `json:"can_delete_messages,omitempty"`
 CanRestrictMembers bool `json:"can_restrict_members,omitempty"`
 CanPromoteMembers bool `json:"can_promote_members,omitempty"`
}

func groupCanSend(g VirtualGroup,m GroupMembership)bool{
 if g.Chat.Type=="channel"{return m.Status=="creator"||m.Status=="administrator"&&m.Rights.CanPostMessages}
 return memberPresent(m)&&m.CanSendMessages&&(!g.MessagesDisabled||m.Status=="administrator"||m.Status=="creator")
}

func groupPermissions(text bool)map[string]bool{
 // The current simulator supports text only. Explicitly false for the
 // unsupported permissions rather than pretending media access is modeled.
 result:=map[string]bool{"can_send_messages":text}
 for _,k:=range []string{"can_send_audios","can_send_documents","can_send_photos","can_send_videos","can_send_video_notes","can_send_voice_notes","can_send_polls","can_send_other_messages","can_add_web_page_previews","can_react_to_messages","can_edit_tag","can_change_info","can_invite_users","can_pin_messages","can_manage_topics"}{result[k]=false}
 return result
}

func textPermission(p map[string]any)(bool,bool){
 obj,ok:=objectParam(p["permissions"])
 if !ok||len(obj)!=1{return false,false}
 if _,exists:=obj["can_send_messages"];!exists{return false,false}
 return boolParam(obj,"can_send_messages")
}

func(s *server)moderateGroup(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r)
 if err!=nil{fail(w,400,"Bad Request: invalid moderation parameters");return}
 for k:=range p{
  if k=="chat_id"||k=="user_id"&&method!="setChatPermissions"{continue}
  switch method{
  case "banChatMember":if k=="until_date"{continue}
  case "unbanChatMember":if k=="only_if_banned"{continue}
  case "restrictChatMember":if k=="permissions"||k=="until_date"||k=="use_independent_chat_permissions"{continue}
  case "setChatPermissions":if k=="permissions"||k=="use_independent_chat_permissions"{continue}
  case "promoteChatMember":if k=="can_restrict_members"||k=="can_promote_members"||k=="can_delete_messages"||k=="can_change_info"||k=="can_post_messages"||k=="can_edit_messages"{continue}
  }
  fail(w,400,"Bad Request: unsupported moderation parameter");return
 }
 id,ok:=intParam(p,"chat_id",0)
 uid,uidOK:=intParam(p,"user_id",0)
 if !ok||id>=0||!uidOK||method!="setChatPermissions"&&uid<=0{fail(w,400,"Bad Request: invalid chat or user");return}
 until,untilOK:=intParam(p,"until_date",0)
 if !untilOK||until!=0{fail(w,400,"Bad Request: only permanent moderation is supported");return}
 onlyBanned,ok:=boolParam(p,"only_if_banned")
 _,independentOK:=boolParam(p,"use_independent_chat_permissions")
 if !ok||!independentOK{fail(w,400,"Bad Request: invalid moderation flag");return}
 var allowed bool
 if method=="restrictChatMember"||method=="setChatPermissions"{
  var valid bool
  allowed,valid=textPermission(p)
  if !valid{fail(w,400,"Bad Request: only can_send_messages permission is supported");return}
 }
 restrict,ok:=boolParam(p,"can_restrict_members")
 promote,ok2:=boolParam(p,"can_promote_members")
 deleteMessages,ok3:=boolParam(p,"can_delete_messages")
 changeInfo,ok4:=boolParam(p,"can_change_info")
 post,ok5:=boolParam(p,"can_post_messages")
 edit,ok6:=boolParam(p,"can_edit_messages")
 if !ok||!ok2||!ok3||!ok4||!ok5||!ok6{fail(w,400,"Bad Request: invalid admin rights");return}
 all,unlock:=s.lockAccountPartitions();defer unlock()
 g,exists:=s.groups[id]
 if !exists{fail(w,400,"Bad Request: chat not found");return}
 actor:=g.Members[s.bot.ID]
 if actor.Status!="administrator"||(method=="promoteChatMember"&&!actor.Rights.CanPromoteMembers)||(method!="promoteChatMember"&&!actor.Rights.CanRestrictMembers){
  fail(w,403,"Forbidden: insufficient group administration rights");return
 }
 if g.Chat.Type=="channel"&&(method=="setChatPermissions"||method=="restrictChatMember"){fail(w,400,"Bad Request: unsupported channel moderation method");return}
 if method=="restrictChatMember"&&g.Chat.Type!="supergroup"||method=="promoteChatMember"&&g.Chat.Type!="supergroup"&&g.Chat.Type!="channel"{fail(w,400,"Bad Request: supergroup or supported channel required");return}
 if g.Chat.Type!="channel"&&(post||edit){fail(w,400,"Bad Request: channel rights require channel");return}
 linked:=linkedGroups(all,id)
 if method=="setChatPermissions"{
  if g.MessagesDisabled==!allowed{send(w,200,true,"");return}
  before:=map[*server]snapshot{}
  g.MessagesDisabled=!allowed
  for _,b:=range linked{before[b]=b.capture();b.groups[id]=copyGroup(g)}
  if !s.commitAccounts(w,before){return}
  send(w,200,true,"");return
 }
 if uid==g.OwnerID||uid==s.bot.ID||s.environment.bots[uid]!=nil{fail(w,403,"Forbidden: protected moderation target");return}
 old,exists:=g.Members[uid]
 if !exists{fail(w,400,"Bad Request: group member not found");return}
 if old.Status=="administrator"&&(method!="promoteChatMember"||old.PromotedBy!=s.bot.ID){fail(w,403,"Forbidden: protected administrator");return}
 next:=old
 switch method{
 case "banChatMember":
  next=GroupMembership{Status:"kicked"}
 case "unbanChatMember":
  if old.Status!="kicked"&&onlyBanned{send(w,200,true,"");return}
  next=GroupMembership{Status:"left"}
 case "restrictChatMember":
  if !memberPresent(old){fail(w,400,"Bad Request: user is not a member");return}
  next=GroupMembership{Status:"restricted"}
  if allowed{next=GroupMembership{Status:"member",CanSendMessages:true}}
 case "promoteChatMember":
  if !memberPresent(old){fail(w,400,"Bad Request: user is not a member");return}
  if restrict&&!actor.Rights.CanRestrictMembers||promote&&!actor.Rights.CanPromoteMembers||deleteMessages&&!actor.Rights.CanDeleteMessages||changeInfo&&!actor.Rights.CanChangeInfo||post&&!actor.Rights.CanPostMessages||edit&&!actor.Rights.CanEditMessages{fail(w,403,"Forbidden: cannot grant unowned rights");return}
  if !restrict&&!promote&&!deleteMessages&&!changeInfo&&!post&&!edit{next=GroupMembership{Status:"member",CanSendMessages:true}}else{
   next=GroupMembership{Status:"administrator",CanSendMessages:true,Rights:GroupAdminRights{CanRestrictMembers:restrict,CanPromoteMembers:promote,CanDeleteMessages:deleteMessages,CanChangeInfo:changeInfo,CanPostMessages:post,CanEditMessages:edit},PromotedBy:s.bot.ID}
  }
 }
 if old==next{send(w,200,true,"");return}
 for _,b:=range linked{if membershipEvent(b,g,uid,old,next)&&len(b.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}}
 before:=map[*server]snapshot{}
 updated:=copyGroup(g);updated.Members[uid]=next
 actingUser:=s.effectiveBot("")
 for _,b:=range linked{
  before[b]=b.capture()
  b.groups[id]=copyGroup(updated)
  if membershipEvent(b,g,uid,old,next){emitMembershipAs(b,g,uid,old,next,actingUser)}
 }
 if !s.commitAccounts(w,before){return}
 send(w,200,true,"")
}
