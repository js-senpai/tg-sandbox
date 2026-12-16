package runtime

import (
 "errors"
 "net/http"
 "sort"
 "strings"
)

// Account mutations lock registry then partitions in ID order. Ordinary
// message, polling and bot settings handlers acquire only one partition lock.
func(s *server)lockAccountPartitions()([]*server,func()){
 reg:=s.environment
 reg.mu.Lock()
 all:=make([]*server,0,len(reg.bots))
 for _,b:=range reg.bots{all=append(all,b)}
 sort.Slice(all,func(i,j int)bool{return all[i].bot.ID<all[j].bot.ID})
 for _,b:=range all{b.mu.Lock()}
 return all,func(){
  for i:=len(all)-1;i>=0;i--{all[i].mu.Unlock()}
  reg.mu.Unlock()
 }
}

// Only call during Open, before requests are served.
func(reg *botRegistry)validSharedAccounts()bool{
 seen:=map[int64]Account{}
 for _,b:=range reg.bots{
  for id,a:=range b.accounts{
   if prev,ok:=seen[id];ok&&(prev.SharedIdentity||a.SharedIdentity){
    if !prev.SharedIdentity||!a.SharedIdentity||prev.User!=a.User{return false}
   }
   seen[id]=a
  }
 }
 return true
}

func(s *server)createSharedAccount(w http.ResponseWriter,profile User){
 all,unlock:=s.lockAccountPartitions();defer unlock()
 next:=defaultUserID
 for _,b:=range all{
  if b.nextUser>next{next=b.nextUser}
  for _,a:=range b.accounts{
   if profile.Username!=""&&strings.EqualFold(profile.Username,a.User.Username){fail(w,400,"Bad Request: username already exists");return}
  }
 }
 if len(s.accounts)>=maxAccounts||next>=defaultUserID+maxAccounts-1{fail(w,429,"Sandbox account capacity reached");return}
 before:=map[*server]snapshot{s:s.capture()}
 profile.ID=next+1
 account:=Account{User:profile,SharedIdentity:true}
 s.nextUser=profile.ID;s.accounts[profile.ID]=account
 if !s.commitAccounts(w,before){return}
 send(w,200,account,"")
}

func(s *server)attachSharedAccount(w http.ResponseWriter,r *http.Request,id int64){
 var p struct{SourceBotID int64 `json:"source_bot_id"`}
 if !strictJSON(w,r,&p)||id<=defaultUserID||p.SourceBotID<=0||p.SourceBotID==s.bot.ID{
  fail(w,400,"Bad Request: invalid shared account source");return
 }
 all,unlock:=s.lockAccountPartitions();defer unlock()
 source:=s.environment.bots[p.SourceBotID]
 if source==nil{fail(w,404,"Sandbox source bot not found");return}
 a,exists:=source.accounts[id]
 if !exists{fail(w,404,"Sandbox source user not found");return}
 for _,b:=range all{
  if other,ok:=b.accounts[id];ok&&b!=source{
   if !a.SharedIdentity||!other.SharedIdentity||a.User!=other.User{
    fail(w,409,"Sandbox legacy identity collision; no automatic merge");return
   }
  }
  if !a.SharedIdentity&&a.User.Username!=""{
   for otherID,other:=range b.accounts{
    if otherID!=id&&strings.EqualFold(other.User.Username,a.User.Username){
     fail(w,409,"Sandbox legacy username collision; no automatic merge");return
    }
   }
  }
 }
 if current,ok:=s.accounts[id];ok{send(w,200,current,"");return}
 if len(s.accounts)>=maxAccounts{fail(w,429,"Sandbox account capacity reached");return}
 before:=map[*server]snapshot{s:s.capture()}
 if !a.SharedIdentity{
  before[source]=source.capture()
  a.SharedIdentity=true;source.accounts[id]=a
 }
 member:=Account{User:a.User,SharedIdentity:true}
 s.accounts[id]=member
 if source.businessOwners[id]{s.businessOwners[id]=true}
 if id>s.nextUser{s.nextUser=id}
 if !s.commitAccounts(w,before){return}
 send(w,200,member,"")
}

func(s *server)updateSharedAccount(w http.ResponseWriter,id int64,blocked,premium *bool){
 all,unlock:=s.lockAccountPartitions();defer unlock()
 a,exists:=s.accounts[id]
 if !exists{fail(w,400,"Bad Request: user not found");return}
 before:=map[*server]snapshot{s:s.capture()}
 if blocked!=nil{a.Blocked=*blocked}
 if premium!=nil{
  a.User.IsPremium=*premium
  if a.SharedIdentity{
   for _,b:=range all{
    if b==s{continue}
    if other,ok:=b.accounts[id];ok&&other.SharedIdentity{
     before[b]=b.capture()
     other.User.IsPremium=*premium;b.accounts[id]=other
    }
   }
  }
 }
 s.accounts[id]=a
 if !s.commitAccounts(w,before){return}
 send(w,200,a,"")
}

var errAccountConflict=errors.New("sandbox account revision or capacity conflict")

// Persist changed partitions atomically. Always advance the root revision
// as a global allocator/identity guard, even for a child-only mutation.
// The caller holds every partition lock. A stale process cannot commit a
// shared account change to a different partition with an outdated allocation.
func(s *server)commitAccounts(w http.ResponseWriter,before map[*server]snapshot)bool{
 root:=s.environment.root
 if root.store==nil{return true}
 if _,ok:=before[root];!ok{before[root]=root.capture()}
 if err:=persistAccountPartitions(root,before);err==nil{return true}
 for b,state:=range before{b.restore(state)}
 fail(w,503,"Sandbox account state could not be saved; reopen the database")
 return false
}
func persistAccountPartitions(root *server,before map[*server]snapshot)error{
 tx,err:=root.store.db.Begin();if err!=nil{return err};defer tx.Rollback()
 for b:=range before{
  payload,err:=b.diskPayload();if err!=nil{return err}
  if len(payload)>maxSnapshotBytes{return errAccountConflict}
  var changed int64
  if b==root{
   result,err:=tx.Exec("UPDATE sandbox_state SET payload=?,revision=revision+1 WHERE id=1 AND revision=?",payload,b.store.revision)
   if err!=nil{return err};changed,err=result.RowsAffected();if err!=nil{return err}
  }else{
   result,err:=tx.Exec("UPDATE sandbox_bots SET payload=?,revision=revision+1 WHERE bot_id=? AND revision=?",payload,b.bot.ID,b.store.revision)
   if err!=nil{return err};changed,err=result.RowsAffected();if err!=nil{return err}
  }
  if changed!=1{return errAccountConflict}
  if err=writeAccountRows(tx,b);err!=nil{return err}
 }
 if err=tx.Commit();err!=nil{return err}
 for b:=range before{b.store.revision++}
 return nil
}
