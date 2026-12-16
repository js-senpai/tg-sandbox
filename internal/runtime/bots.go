package runtime

import (
 "crypto/rand"
 "encoding/hex"
 "fmt"
 "net/http"
 "sort"
 "strconv"
 "strings"
 "sync"
)

const maxBots=32

type botRegistry struct {
 mu sync.RWMutex
 root *server
 bots map[int64]*server
}
type botCredentials struct {
 Bot User `json:"bot"`
 Token string `json:"bot_token"`
}
func freshBotToken(id int64)(string,error){
 var b [24]byte
 if _,err:=rand.Read(b[:]);err!=nil{return "",err}
 return fmt.Sprintf("%d:%s",id,hex.EncodeToString(b[:])),nil
}
func(r *botRegistry)byToken(token string)*server{
 prefix,_,ok:=strings.Cut(token,":");if !ok{return nil}
 id,err:=strconv.ParseInt(prefix,10,64);if err!=nil{return nil}
 r.mu.RLock();defer r.mu.RUnlock()
 b:=r.bots[id];if b!=nil&&equal(token,b.token){return b};return nil
}
func validBotUsername(name string)bool{
 return usernameRE.MatchString(name)&&strings.HasSuffix(strings.ToLower(name),"bot")
}
func(s *server)controlBots(w http.ResponseWriter,r *http.Request){
 reg:=s.registry
 if r.URL.Path=="/sandbox/v1/bots"{
  switch r.Method{
  case "GET":
   reg.mu.RLock();list:=make([]User,0,len(reg.bots));for _,b:=range reg.bots{list=append(list,b.currentBot())};reg.mu.RUnlock()
   sort.Slice(list,func(i,j int)bool{return list[i].ID<list[j].ID});send(w,200,list,"")
  case "POST":
   var p struct{FirstName string `json:"first_name"`;Username string `json:"username"`}
   if !strictJSON(w,r,&p)||!validName(p.FirstName)||!validBotUsername(p.Username){fail(w,400,"Bad Request: invalid bot profile");return}
   reg.mu.Lock();defer reg.mu.Unlock()
   if len(reg.bots)>=maxBots{fail(w,429,"Sandbox bot capacity reached");return}
   id:=s.bot.ID
   for existing,b:=range reg.bots{
    if strings.EqualFold(b.bot.Username,p.Username){fail(w,400,"Bad Request: username already exists");return}
    if existing>id{id=existing}
   }
   id++
   token,err:=freshBotToken(id);if err!=nil{fail(w,500,"Unable to generate local token");return}
   b:=newPartition(token,s.key);b.environment=reg;b.bot.FirstName=p.FirstName;b.bot.Username=p.Username
   if s.store!=nil{if err=s.saveNewBot(b);err!=nil{fail(w,503,"Sandbox bot could not be saved; reopen database");return}}
   reg.bots[id]=b
   send(w,200,botCredentials{Bot:b.currentBot(),Token:b.token},"")
  default:fail(w,405,"Method not allowed")
  }
  return
 }
 rest:=strings.TrimPrefix(r.URL.Path,"/sandbox/v1/bots/")
 part,suffix,scoped:=strings.Cut(rest,"/")
 id,err:=strconv.ParseInt(part,10,64);if err!=nil||id<1{fail(w,400,"Bad Request: invalid bot ID");return}
 reg.mu.RLock();b:=reg.bots[id];reg.mu.RUnlock()
 if b==nil{fail(w,404,"Sandbox bot not found");return}
 if !scoped{
  if r.Method!="GET"{fail(w,405,"Method not allowed");return}
  send(w,200,botCredentials{Bot:b.currentBot(),Token:b.token},"");return
 }
 if suffix!="bot-profile"&&suffix!="api-traces"&&suffix!="faults"&&suffix!="scenarios/validate"&&suffix!="scenarios/run"&&suffix!="payments/subscription"&&suffix!="payments/link-checkout"&&suffix!="payments/link-status"&&suffix!="payments/clock"&&suffix!="payments/balance"&&suffix!="payments/checkout"&&suffix!="mini-app/storage"&&suffix!="mini-app/data"&&suffix!="mini-app/allow"&&suffix!="mini-app/launch"&&suffix!="mini-app/init-data"&&suffix!="messages"&&suffix!="callbacks"&&suffix!="keyboards"&&suffix!="users"&&suffix!="documents"&&suffix!="photos"&&suffix!="media-groups"&&suffix!="webhook/allow"&&suffix!="groups"&&!strings.HasPrefix(suffix,"groups/")&&!strings.HasPrefix(suffix,"users/")&&!strings.HasPrefix(suffix,"business/"){fail(w,404,"Unknown scoped control method");return}
 clone:=r.Clone(r.Context());clone.URL.Path="/sandbox/v1/"+suffix;clone.URL.RawPath=""
 b.ServeHTTP(w,clone)
}
