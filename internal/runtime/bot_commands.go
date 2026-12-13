package runtime

import (
 "encoding/json"
 "net/http"
 "regexp"
 "strings"
 "unicode/utf8"
)

const maxCommandLists=64

// BotCommand is the supported non-ephemeral subset of the Bot API type.
type BotCommand struct {
 Command string `json:"command"`
 Description string `json:"description"`
}

var botCommandRE=regexp.MustCompile(`^[a-z0-9_]{1,32}$`)
var commandLanguageRE=regexp.MustCompile(`^[a-z]{2}$`)

func validCommandScope(scope string)bool{
 return scope=="default"||scope=="all_private_chats"
}
func validCommandLanguage(language string)bool{
 return language==""||commandLanguageRE.MatchString(language)
}
func validCommandList(list []BotCommand)bool{
 if list==nil||len(list)>100{return false}
 seen:=make(map[string]bool,len(list))
 for _,c:=range list{
  n:=utf8.RuneCountInString(c.Description)
  if !botCommandRE.MatchString(c.Command)||!utf8.ValidString(c.Description)||n<1||n>256||seen[c.Command]{return false}
  seen[c.Command]=true
 }
 return true
}
func validCommandLists(lists map[string][]BotCommand)bool{
 if len(lists)>maxCommandLists{return false}
 for key,list:=range lists{
  scope,language,ok:=strings.Cut(key,":")
  if !ok||!validCommandScope(scope)||!validCommandLanguage(language)||!validCommandList(list){return false}
 }
 return true
}
func cloneCommandLists(in map[string][]BotCommand)map[string][]BotCommand{
 out:=make(map[string][]BotCommand,len(in))
 for k,v:=range in{out[k]=append([]BotCommand{},v...)}
 return out
}
// Bot API accepts serialized JSON in query/form parameters as well as native JSON.
func commandJSON(v any)(any,bool){
 if raw,ok:=v.(string);ok{
  var decoded any
  if json.Unmarshal([]byte(raw),&decoded)!=nil{return nil,false}
  return decoded,true
 }
 return v,true
}
func commandSettingsKey(p map[string]any)(string,bool){
 scope,language:="default",""
 if v,exists:=p["scope"];exists{
  decoded,ok:=commandJSON(v);if !ok{return "",false}
  obj,ok:=decoded.(map[string]any);if !ok||len(obj)!=1{return "",false}
  scope,ok=obj["type"].(string);if !ok||!validCommandScope(scope){return "",false}
 }
 if v,exists:=p["language_code"];exists{
  var ok bool
  language,ok=v.(string);if !ok||!validCommandLanguage(language){return "",false}
 }
 return scope+":"+language,true
}
func parseBotCommandList(v any)([]BotCommand,bool){
 decoded,ok:=commandJSON(v);if !ok{return nil,false}
 values,ok:=decoded.([]any);if !ok||len(values)>100{return nil,false}
 list:=make([]BotCommand,0,len(values))
 for _,value:=range values{
  item,ok:=value.(map[string]any);if !ok||len(item)!=2{return nil,false}
  command,ok:=item["command"].(string);if !ok{return nil,false}
  description,ok:=item["description"].(string);if !ok{return nil,false}
  list=append(list,BotCommand{Command:command,Description:description})
 }
 return list,validCommandList(list)
}
func(s *server)botCommandSettings(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r)
 if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
 for k:=range p{
  if k!="scope"&&k!="language_code"&&!(method=="setMyCommands"&&k=="commands"){
   fail(w,400,"Bad Request: unsupported command settings parameter");return
  }
 }
 key,ok:=commandSettingsKey(p)
 if !ok{fail(w,400,"Bad Request: invalid or unsupported command scope or language");return}
 var commands []BotCommand
 if method=="setMyCommands"{
  commands,ok=parseBotCommandList(p["commands"])
  if !ok{fail(w,400,"Bad Request: invalid or unsupported bot commands");return}
 }
 s.mu.Lock();defer s.mu.Unlock()
 if method=="getMyCommands"{
  send(w,200,append([]BotCommand{},s.commandLists[key]...),"");return
 }
 if method=="setMyCommands"{
  if _,exists:=s.commandLists[key];!exists&&len(s.commandLists)>=maxCommandLists{
   fail(w,429,"Sandbox command settings capacity reached");return
  }
 }
 before:=s.checkpoint()
 if method=="deleteMyCommands"{delete(s.commandLists,key)}else{s.commandLists[key]=commands}
 if !s.commitState(w,before){return}
 send(w,200,true,"")
}
