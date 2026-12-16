package runtime

import (
 "net/http"
 "time"
)

// Human edits are synthetic control actions. Bot edits never generate
// edited_message updates for other bots.
func(s *server)controlGroupEdit(w http.ResponseWriter,r *http.Request,chat int64){
 var p struct{UserID int64 `json:"user_id"`;MessageID int64 `json:"message_id"`;Text string `json:"text"`}
 if !strictJSON(w,r,&p)||p.UserID<=0||p.MessageID<=0||!validText(p.Text){fail(w,400,"Bad Request: invalid group edit");return}
 s.editGroupText(w,chat,p.MessageID,p.UserID,p.Text,true)
}

func(s *server)editGroupText(w http.ResponseWriter,chat,id,actor int64,text string,incoming bool){
 all,unlock:=s.lockAccountPartitions();defer unlock()
 g,ok:=s.groups[chat]
 if !ok{fail(w,400,"Bad Request: chat not found");return}
 index:=s.messageIndex(chat,id)
 if index<0{fail(w,400,"Bad Request: message not found");return}
 m:=s.messages[index]
 if g.Chat.Type=="channel"{
  member:=g.Members[actor]
  if !(incoming&&member.Status=="creator"||member.Status=="administrator"&&member.Rights.CanEditMessages){fail(w,403,"Forbidden: channel edit not permitted");return}
  if incoming{if _,ok:=s.accounts[actor];!ok{fail(w,400,"Bad Request: unknown publisher");return}}
 }else if m.From.ID!=actor||m.From.IsBot==incoming||!groupCanSend(g,g.Members[actor]){fail(w,403,"Forbidden: group edit not permitted");return}
 if m.Document!=nil||len(m.Photo)>0||m.Text==text{fail(w,400,"Bad Request: unsupported or unchanged text");return}
 linked:=linkedGroups(all,chat)
 positions:=map[*server]int{}
 deliver:=map[*server]bool{}
 m.Text=text;m.Entities=nil;m.EditDate=time.Now().Unix()
 if incoming&&g.Chat.Type!="channel"{if match:=commandRE.FindStringSubmatch(text);len(match)>1{m.Entities=[]Entity{{Type:"bot_command",Offset:0,Length:len(match[1])}}}}
 for _,b:=range linked{
  positions[b]=b.messageIndex(chat,id)
  if positions[b]<0{fail(w,503,"Sandbox group history inconsistent");return}
  if g.Chat.Type=="channel"{deliver[b]=incoming&&!b.editedChannelPostUpdatesDisabled&&memberPresent(g.Members[b.bot.ID])}else{deliver[b]=incoming&&!b.editedMessageUpdatesDisabled&&memberPresent(g.Members[b.bot.ID])&&b.groupTextVisible(g,text,m.ReplyToMessage)}
  if deliver[b]&&len(b.updates)>=10000{fail(w,429,"Sandbox update capacity reached");return}
 }
 before:=map[*server]snapshot{}
 for _,b:=range linked{
  before[b]=b.capture()
  b.messages[positions[b]]=m
  if deliver[b]{if g.Chat.Type=="channel"{b.enqueue(Update{EditedChannelPost:&m})}else{b.enqueue(Update{EditedMessage:&m})}}
 }
 if !s.commitAccounts(w,before){return}
 send(w,200,m,"")
}

func(s *server)deleteGroupMessages(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r)
 if err!=nil||len(p)!=2{fail(w,400,"Bad Request: invalid deletion parameters");return}
 chat,ok:=intParam(p,"chat_id",0)
 ids,valid:=businessIDs(p["message_ids"])
 if !ok||chat>=0||!valid{fail(w,400,"Bad Request: invalid group message IDs");return}
 s.deleteGroupBatch(w,chat,ids)
}

func(s *server)deleteGroupBatch(w http.ResponseWriter,chat int64,ids []int64){
 all,unlock:=s.lockAccountPartitions();defer unlock()
 g,ok:=s.groups[chat]
 if !ok{fail(w,400,"Bad Request: chat not found");return}
 actor:=g.Members[s.bot.ID]
 if !memberPresent(actor){fail(w,403,"Forbidden: bot is not a group member");return}
 if g.Chat.Type=="channel"&&(actor.Status!="administrator"||!actor.Rights.CanDeleteMessages){fail(w,403,"Forbidden: channel deletion requires administrator right");return}
 admin:=actor.Status=="administrator"&&actor.Rights.CanDeleteMessages
 now:=time.Now().Unix()
 remove:=map[int64]bool{}
 for _,id:=range ids{
  index:=s.messageIndex(chat,id)
  if index<0{fail(w,400,"Bad Request: message not found");return}
  m:=s.messages[index]
  if !admin&&(!m.From.IsBot||m.From.ID!=s.bot.ID){fail(w,403,"Forbidden: cannot delete this group message");return}
  if now-m.Date>=48*60*60{fail(w,400,"Bad Request: message cannot be deleted");return}
  remove[id]=true
 }
 linked:=linkedGroups(all,chat)
 for _,b:=range linked{for _,id:=range ids{if b.messageIndex(chat,id)<0{fail(w,503,"Sandbox group history inconsistent");return}}}
 before:=map[*server]snapshot{}
 for _,b:=range linked{
  before[b]=b.capture()
  next:=make([]Message,0,len(b.messages)-len(ids))
  for _,m:=range b.messages{if m.Chat.ID!=chat||!remove[m.ID]{next=append(next,m)}}
  b.messages=next
 }
 if !s.commitAccounts(w,before){return}
 send(w,200,true,"")
}
