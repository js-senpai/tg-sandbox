package runtime

import (
 "fmt"
 "net/http"
 "sort"
 "time"
)

// BusinessBotRights is the supported subset of the Bot API rights object.
// Only rights implemented by the text messaging slices are modeled.
type BusinessBotRights struct {
 CanReply bool `json:"can_reply,omitempty"`
 CanReadMessages bool `json:"can_read_messages,omitempty"`
 CanDeleteSentMessages bool `json:"can_delete_sent_messages,omitempty"`
 CanDeleteAllMessages bool `json:"can_delete_all_messages,omitempty"`
}
type BusinessConnection struct {
 ID string `json:"id"`
 User User `json:"user"`
 UserChatID int64 `json:"user_chat_id"`
 Date int64 `json:"date"`
 Rights BusinessBotRights `json:"rights"`
 IsEnabled bool `json:"is_enabled"`
}
func cloneBusinessMap[T any](in map[int64]T)map[int64]T{
 out:=make(map[int64]T,len(in))
 for id,v:=range in{out[id]=v}
 return out
}
func(s *server)businessID(id int64)string{return fmt.Sprintf("sandbox-business-%d-%d",s.bot.ID,id)}
func(s *server)validBusinessState()bool{
 if len(s.businessOwners)>maxAccounts||len(s.businessConnections)>maxAccounts{return false}
 for id,on:=range s.businessOwners{
  if _,ok:=s.accounts[id];!ok||!on{return false}
 }
 for id,c:=range s.businessConnections{
  if _,ok:=s.accounts[id];!ok||c.ID!=s.businessID(id)||c.User.ID!=id||c.User.IsBot||c.UserChatID!=id||c.Date<=0{return false}
  if c.IsEnabled&&(!s.businessEligible||!s.businessOwners[id]){return false}
 }
 return true
}
func(s *server)getMe(w http.ResponseWriter){
 s.mu.Lock()
 // Bot API 10.5 returns BotFullInfo. Keep these capabilities out of
 // ordinary User projections and report unsupported features explicitly false.
 result:=struct{
  User
  CanJoinGroups bool `json:"can_join_groups"`
  CanConnectToBusiness bool `json:"can_connect_to_business"`
  CanReadAllGroupMessages bool `json:"can_read_all_group_messages"`
  SupportsGuestQueries bool `json:"supports_guest_queries"`
  SupportsInlineQueries bool `json:"supports_inline_queries"`
  NeedsInlineQueryLocation bool `json:"needs_inline_query_location"`
  HasMainWebApp bool `json:"has_main_web_app"`
  HasTopicsEnabled bool `json:"has_topics_enabled"`
  AllowsUsersToCreateTopics bool `json:"allows_users_to_create_topics"`
  HasTopicSidebar bool `json:"has_topic_sidebar"`
  CanManageBots bool `json:"can_manage_bots"`
  SupportsJoinRequestQueries bool `json:"supports_join_request_queries"`
 }{User:s.effectiveBot(""),CanJoinGroups:true,CanConnectToBusiness:s.businessEligible,CanReadAllGroupMessages:!s.groupPrivacy}
 s.mu.Unlock()
 send(w,200,result,"")
}
// Current account data is projected for reads; queued updates remain immutable.
func(s *server)projectBusiness(c BusinessConnection)BusinessConnection{
 if a,ok:=s.accounts[c.UserChatID];ok{c.User=a.User}
 return c
}
func(s *server)getBusinessConnection(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r)
 if err!=nil||len(p)!=1{fail(w,400,"Bad Request: invalid business connection parameters");return}
 id,ok:=p["business_connection_id"].(string)
 if !ok||id==""{fail(w,400,"Bad Request: invalid business connection ID");return}
 s.mu.Lock();defer s.mu.Unlock()
 for _,c:=range s.businessConnections{
  if c.ID==id{send(w,200,s.projectBusiness(c),"");return}
 }
 fail(w,400,"Bad Request: business connection not found")
}
func(s *server)businessQueueSpace(w http.ResponseWriter,n int)bool{
 if !s.businessUpdatesDisabled&&len(s.updates)+n>10000{fail(w,429,"Sandbox update capacity reached");return false}
 return true
}
func(s *server)emitBusiness(c BusinessConnection){
 if s.businessUpdatesDisabled{return}
 c=s.projectBusiness(c)
 s.enqueue(Update{BusinessConnection:&c})
}
func(s *server)disableBusiness(ids []int64){
 for _,id:=range ids{
  c:=s.businessConnections[id]
  c.IsEnabled=false
  s.businessConnections[id]=c
  s.emitBusiness(c)
 }
}
func(s *server)controlBusiness(w http.ResponseWriter,r *http.Request){
 switch r.URL.Path{
 case "/sandbox/v1/business/edit","/sandbox/v1/business/delete","/sandbox/v1/business/reads":s.controlBusinessMutation(w,r);return
 case "/sandbox/v1/business/chats","/sandbox/v1/business/messages","/sandbox/v1/business/clock":s.controlBusinessMessages(w,r);return
 }
 if r.Method=="GET"{
  s.mu.Lock();defer s.mu.Unlock()
  switch r.URL.Path{
  case "/sandbox/v1/business/eligibility":send(w,200,map[string]bool{"enabled":s.businessEligible},"")
  case "/sandbox/v1/business/accounts":
   ids:=make([]int64,0,len(s.businessOwners))
   for id:=range s.businessOwners{ids=append(ids,id)}
   sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
   send(w,200,ids,"")
  case "/sandbox/v1/business/connections":
   list:=make([]BusinessConnection,0,len(s.businessConnections))
   for _,c:=range s.businessConnections{list=append(list,s.projectBusiness(c))}
   sort.Slice(list,func(i,j int)bool{return list[i].UserChatID<list[j].UserChatID})
   send(w,200,list,"")
  default:fail(w,404,"Unknown business control method")
  }
  return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 switch r.URL.Path{
 case "/sandbox/v1/business/eligibility":
  var p struct{Enabled *bool `json:"enabled"`}
  if !strictJSON(w,r,&p)||p.Enabled==nil{fail(w,400,"Bad Request: invalid business eligibility");return}
  s.mu.Lock();defer s.mu.Unlock()
  ids:=[]int64{}
  if !*p.Enabled{
   for id,c:=range s.businessConnections{if c.IsEnabled{ids=append(ids,id)}}
   sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
  }
  if !s.businessQueueSpace(w,len(ids)){return}
  before:=s.checkpoint()
  s.businessEligible=*p.Enabled
  s.disableBusiness(ids)
  if !s.commitState(w,before){return}
  send(w,200,map[string]bool{"enabled":s.businessEligible},"")
 case "/sandbox/v1/business/accounts":
  var p struct{UserID int64 `json:"user_id"`;Enabled *bool `json:"enabled"`}
  if !strictJSON(w,r,&p)||p.Enabled==nil{fail(w,400,"Bad Request: invalid business account");return}
  s.setGlobalBusinessOwner(w,p.UserID,*p.Enabled)
 case "/sandbox/v1/business/connections":
  var p struct{
   UserID int64 `json:"user_id"`
   IsEnabled *bool `json:"is_enabled"`
   Rights *BusinessBotRights `json:"rights"`
  }
  if !strictJSON(w,r,&p)||p.IsEnabled==nil{fail(w,400,"Bad Request: invalid business connection");return}
  s.mu.Lock();defer s.mu.Unlock()
  a,ok:=s.accounts[p.UserID]
  if !ok{fail(w,400,"Bad Request: user not found");return}
  c,exists:=s.businessConnections[p.UserID]
  if *p.IsEnabled&&(!s.businessEligible||!s.businessOwners[p.UserID]){fail(w,403,"Forbidden: business connection not enabled by owner or bot");return}
  if !exists&&!*p.IsEnabled{fail(w,400,"Bad Request: business connection not found");return}
  if !exists{c=BusinessConnection{ID:s.businessID(p.UserID),User:a.User,UserChatID:p.UserID,Date:time.Now().Unix()}}
  old:=c
  if p.Rights!=nil{c.Rights=*p.Rights}
  c.IsEnabled=*p.IsEnabled
  if exists&&c==old{send(w,200,s.projectBusiness(c),"");return}
  if !s.businessQueueSpace(w,1){return}
  before:=s.checkpoint()
  s.businessConnections[p.UserID]=c
  s.emitBusiness(c)
  if !s.commitState(w,before){return}
  send(w,200,s.projectBusiness(c),"")
 default:fail(w,404,"Unknown business control method")
 }
}
