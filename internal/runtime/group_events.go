package runtime

import (
 "net/http"
 "strings"
)

type ChatMemberUpdated struct {
 Chat Chat `json:"chat"`
 From User `json:"from"`
 Date int64 `json:"date"`
 OldChatMember map[string]any `json:"old_chat_member"`
 NewChatMember map[string]any `json:"new_chat_member"`
}

func(s *server)controlGroupPrivacy(w http.ResponseWriter,r *http.Request){
 switch r.Method{
 case "GET":
  s.mu.Lock();defer s.mu.Unlock()
  send(w,200,map[string]bool{"enabled":s.groupPrivacy},"")
 case "POST":
  var p struct{Enabled *bool `json:"enabled"`}
  if !strictJSON(w,r,&p)||p.Enabled==nil{fail(w,400,"Bad Request: invalid group privacy setting");return}
  s.mu.Lock();defer s.mu.Unlock()
  before:=s.checkpoint()
  s.groupPrivacy=*p.Enabled
  if !s.commitState(w,before){return}
  send(w,200,map[string]bool{"enabled":s.groupPrivacy},"")
 default:fail(w,405,"Method not allowed")
 }
}

// Deliberately deterministic single-bot privacy subset. Group history is
// independent of what the bot receives. Unaddressed commands reach this bot;
// addressed commands must match its username unless it is an administrator.
func(s *server)groupTextVisible(g VirtualGroup,text string,reply *Message)bool{
 if !s.groupPrivacy||g.Members[s.bot.ID].Status=="administrator"{return true}
 if reply!=nil&&reply.From.IsBot&&reply.From.ID==s.bot.ID{return true}
 if match:=commandRE.FindStringSubmatch(text);len(match)>2{
  return match[2]==""||strings.EqualFold(match[2],"@"+s.bot.Username)
 }
 return false
}
