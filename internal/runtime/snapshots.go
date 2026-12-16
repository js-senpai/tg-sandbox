package runtime

import (
 "encoding/json"
 "net/http"
 "regexp"
 "sort"
)

const maxSavedSnapshots=4
var snapshotName=regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type savedSnapshotInfo struct{
 Name string `json:"name"`
 Bytes int `json:"bytes"`
}
func(s *server)controlSnapshots(w http.ResponseWriter,r *http.Request){
 if s.registry==nil{fail(w,404,"Unknown control method");return}
 var p struct{Action string `json:"action"`;Name string `json:"name"`}
 if r.Method=="POST"{
  if !strictJSON(w,r,&p)||!snapshotName.MatchString(p.Name)||(p.Action!="create"&&p.Action!="restore"&&p.Action!="delete"){fail(w,400,"Bad Request: invalid snapshot operation");return}
 }else if r.Method!="GET"{fail(w,405,"Method not allowed");return}
 reg:=s.registry
 reg.mu.Lock();defer reg.mu.Unlock()
 if r.Method=="GET"{
  s.mu.Lock();defer s.mu.Unlock()
  list:=make([]savedSnapshotInfo,0,len(s.savedSnapshots))
  for name,data:=range s.savedSnapshots{list=append(list,savedSnapshotInfo{Name:name,Bytes:len(data)})}
  sort.Slice(list,func(i,j int)bool{return list[i].Name<list[j].Name})
  send(w,200,list,"");return
 }
 if p.Action=="delete"{
  s.mu.Lock();defer s.mu.Unlock()
  if _,ok:=s.savedSnapshots[p.Name];!ok{fail(w,404,"Snapshot not found");return}
  delete(s.savedSnapshots,p.Name);send(w,200,true,"");return
 }
 // Registry topology is fixed while capturing or restoring. Try-lock
 // scenarios before partition locks: a running scenario may need registry
 // access and must never be waited on while holding the registry lock.
 all:=make([]*server,0,len(reg.bots))
 for _,b:=range reg.bots{all=append(all,b)}
 sort.Slice(all,func(i,j int)bool{return all[i].bot.ID<all[j].bot.ID})
 locked:=0
 defer func(){for i:=locked-1;i>=0;i--{all[i].scenarioMu.Unlock()}}()
 for _,b:=range all{
  if !b.scenarioMu.TryLock(){fail(w,409,"Conflict: scenario already running");return}
  locked++
 }
 for _,b:=range all{b.mu.Lock()}
 defer func(){for i:=len(all)-1;i>=0;i--{all[i].mu.Unlock()}}()
 for _,b:=range all{if b.polling||b.webhook!=nil||b.activeFaultDelays!=0{fail(w,409,"Conflict: stop all polling, webhook delivery and delayed requests first");return}}
 data,exists:=s.savedSnapshots[p.Name]
 if p.Action=="create"{
  if exists{fail(w,409,"Conflict: snapshot name already exists");return}
  if len(s.savedSnapshots)>=maxSavedSnapshots{fail(w,429,"Sandbox snapshot capacity reached");return}
  states:=make([]snapshot,0,len(all))
  for _,b:=range all{states=append(states,b.capture())}
  payload,err:=json.Marshal(states)
  if err!=nil{fail(w,500,"Snapshot serialization failed");return}
  size:=len(payload)
  for _,v:=range s.savedSnapshots{size+=len(v)}
  if size>maxSnapshotBytes{fail(w,429,"Sandbox snapshot byte capacity reached");return}
  if s.savedSnapshots==nil{s.savedSnapshots=map[string][]byte{}}
  s.savedSnapshots[p.Name]=payload
  send(w,200,savedSnapshotInfo{Name:p.Name,Bytes:len(payload)},"");return
 }
 if !exists{fail(w,404,"Snapshot not found");return}
 var next []snapshot
 if json.Unmarshal(data,&next)!=nil{fail(w,500,"Snapshot could not be decoded");return}
 if len(next)!=len(all){fail(w,409,"Conflict: snapshot bot topology changed");return}
 for i,b:=range all{if next[i].BotID!=b.bot.ID{fail(w,409,"Conflict: snapshot bot topology changed");return}}
 before:=make([]snapshot,len(all))
 for i,b:=range all{before[i]=b.capture();b.restore(next[i])}
 rollback:=func(){for i,b:=range all{b.restore(before[i])}}
 for _,b:=range all{
  if !validAccounts(b.accounts,b.nextUser)||!b.validBusinessState()||!b.validBusinessMessages()||!b.validDocuments()||!b.validGroups()||!b.validMiniAppStorage()||!b.validPayments(){
   rollback();fail(w,500,"Snapshot validation failed");return
  }
 }
 if !reg.validSharedAccounts()||!reg.validSharedGroups(){rollback();fail(w,500,"Snapshot shared state validation failed");return}
 if s.store!=nil{
  if err:=s.persistRestoredSnapshot(all);err!=nil{rollback();fail(w,503,"Sandbox snapshot could not be saved; reopen database");return}
 }
 // External authorization is process configuration, not fixture state.
 for _,b:=range all{
  b.miniAppAllowed="";b.webhookAllowed="";b.faults=nil
  close(b.notify);b.notify=make(chan struct{})
 }
 send(w,200,true,"")
}
// Caller holds registry and every partition lock. Rebuild relational
// account rows only after all optimistic partition updates succeed.
func(s *server)persistRestoredSnapshot(all []*server)error{
 tx,err:=s.store.db.Begin();if err!=nil{return err};defer tx.Rollback()
 var count int
 if err=tx.QueryRow("SELECT count(*) FROM sandbox_bots").Scan(&count);err!=nil{return err}
 if count!=len(all)-1{return errAccountConflict}
 for _,b:=range all{
  payload,err:=b.diskPayload();if err!=nil{return err}
  var n int64
  if b==s{
   result,err:=tx.Exec("UPDATE sandbox_state SET payload=?,revision=revision+1 WHERE id=1 AND schema_version=2 AND revision=?",payload,b.store.revision)
   if err!=nil{return err};n,err=result.RowsAffected();if err!=nil{return err}
  }else{
   result,err:=tx.Exec("UPDATE sandbox_bots SET payload=?,revision=revision+1 WHERE bot_id=? AND revision=?",payload,b.bot.ID,b.store.revision)
   if err!=nil{return err};n,err=result.RowsAffected();if err!=nil{return err}
  }
  if n!=1{return errAccountConflict}
 }
 if _,err=tx.Exec("DELETE FROM sandbox_memberships");err!=nil{return err}
 if _,err=tx.Exec("DELETE FROM sandbox_identities");err!=nil{return err}
 for _,b:=range all{if err=writeAccountRows(tx,b);err!=nil{return err}}
 if err=tx.Commit();err!=nil{return err}
 for _,b:=range all{b.store.revision++}
 return nil
}
