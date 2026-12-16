package runtime

import "net/http"

// Studio uses the same underlying profile and command state as Bot API clients.
// No bot token or registry credentials are returned by this control endpoint.
func(s *server)controlBotProfile(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{
  Action string `json:"action"`
  Language string `json:"language_code"`
  Scope string `json:"scope"`
  Name *string `json:"name"`
  Description *string `json:"description"`
  ShortDescription *string `json:"short_description"`
  Commands *[]BotCommand `json:"commands"`
 }
 if !strictJSON(w,r,&p)||!validCommandLanguage(p.Language){fail(w,400,"Bad Request: invalid profile request");return}
 if p.Scope==""{p.Scope="default"}
 if !validCommandScope(p.Scope){fail(w,400,"Bad Request: invalid command scope");return}
 hasProfile:=p.Name!=nil||p.Description!=nil||p.ShortDescription!=nil
 switch p.Action{
 case "read","delete_commands":
  if hasProfile||p.Commands!=nil{fail(w,400,"Bad Request: unexpected profile fields");return}
 case "profile":
  if p.Name==nil||p.Description==nil||p.ShortDescription==nil||p.Commands!=nil||
   !validProfileText("name",*p.Name)||!validProfileText("description",*p.Description)||!validProfileText("short_description",*p.ShortDescription){fail(w,400,"Bad Request: invalid profile overrides");return}
 case "commands":
  if hasProfile||p.Commands==nil||!validCommandList(*p.Commands){fail(w,400,"Bad Request: invalid command list");return}
 default:fail(w,400,"Bad Request: invalid profile action");return
 }
 s.mu.Lock();defer s.mu.Unlock()
 commandKey:=p.Scope+":"+p.Language
 switch p.Action{
 case "profile":
  next:=cloneProfileOverrides(s.profileOverrides)
  for field,value:=range map[string]string{"name":*p.Name,"description":*p.Description,"short_description":*p.ShortDescription}{
   key:=field+":"+p.Language
   if value==""{delete(next,key)}else{next[key]=value}
  }
  if len(next)>maxProfileOverrides{fail(w,429,"Sandbox bot profile settings capacity reached");return}
  before:=s.checkpoint();s.profileOverrides=next
  if !s.commitState(w,before){return}
 case "commands":
  if _,exists:=s.commandLists[commandKey];!exists&&len(s.commandLists)>=maxCommandLists{fail(w,429,"Sandbox command settings capacity reached");return}
  before:=s.checkpoint();s.commandLists[commandKey]=append([]BotCommand{},(*p.Commands)...)
  if !s.commitState(w,before){return}
 case "delete_commands":
  before:=s.checkpoint();delete(s.commandLists,commandKey)
  if !s.commitState(w,before){return}
 }
 send(w,200,map[string]any{
  "bot_id":s.bot.ID,"username":s.bot.Username,"language_code":p.Language,"scope":p.Scope,
  "name":s.profileOverrides["name:"+p.Language],
  "description":s.profileOverrides["description:"+p.Language],
  "short_description":s.profileOverrides["short_description:"+p.Language],
  "effective_name":s.profileText("name",p.Language),
  "effective_description":s.profileText("description",p.Language),
  "effective_short_description":s.profileText("short_description",p.Language),
  "commands":append([]BotCommand{},s.commandLists[commandKey]...),
 },"")
}
