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
 if len(reg.bots)!=1{fail(w,409,"Conflict: snapshots require a single-bot environment");return}
 if !s.scenarioMu.TryLock(){fail(w,409,"Conflict: scenario already running");return}
 defer s.scenarioMu.Unlock()
 s.mu.Lock();defer s.mu.Unlock()
 if s.polling||s.webhook!=nil{fail(w,409,"Conflict: stop polling and webhook delivery first");return}
 data,exists:=s.savedSnapshots[p.Name]
 if p.Action=="create"{
  if exists{fail(w,409,"Conflict: snapshot name already exists");return}
  if len(s.savedSnapshots)>=maxSavedSnapshots{fail(w,429,"Sandbox snapshot capacity reached");return}
  payload,err:=json.Marshal(s.capture())
  if err!=nil{fail(w,500,"Snapshot serialization failed");return}
  size:=len(payload)
  for _,v:=range s.savedSnapshots{size+=len(v)}
  if size>maxSnapshotBytes{fail(w,429,"Sandbox snapshot byte capacity reached");return}
  if s.savedSnapshots==nil{s.savedSnapshots=map[string][]byte{}}
  s.savedSnapshots[p.Name]=payload
  send(w,200,savedSnapshotInfo{Name:p.Name,Bytes:len(payload)},"");return
 }
 if !exists{fail(w,404,"Snapshot not found");return}
 var next snapshot
 if json.Unmarshal(data,&next)!=nil||next.BotID!=s.bot.ID{fail(w,500,"Snapshot could not be decoded");return}
 before:=s.capture()
 s.restore(next)
 if !validAccounts(s.accounts,s.nextUser)||!s.validBusinessState()||!s.validBusinessMessages()||!s.validDocuments()||!s.validGroups()||!s.validMiniAppStorage()||!s.validPayments()||!reg.validSharedAccounts()||!reg.validSharedGroups(){
  s.restore(before);fail(w,500,"Snapshot validation failed");return
 }
 if s.store!=nil{
  if err:=s.persistRestoredSnapshot();err!=nil{s.restore(before);fail(w,503,"Sandbox snapshot could not be saved; reopen database");return}
 }
 // External authorization is process configuration, not fixture state.
 s.miniAppAllowed="";s.webhookAllowed=""
 close(s.notify);s.notify=make(chan struct{})
 send(w,200,true,"")
}
// The caller holds registry and root locks. Replacing all membership rows
// is safe only for a single-bot database with the exact expected revision.
func(s *server)persistRestoredSnapshot()error{
 payload,err:=s.diskPayload();if err!=nil{return err}
 tx,err:=s.store.db.Begin();if err!=nil{return err};defer tx.Rollback()
 var count int
 if err=tx.QueryRow("SELECT count(*) FROM sandbox_bots").Scan(&count);err!=nil{return err}
 if count!=0{return errAccountConflict}
 result,err:=tx.Exec("UPDATE sandbox_state SET payload=?,revision=revision+1 WHERE id=1 AND schema_version=2 AND revision=?",payload,s.store.revision)
 if err!=nil{return err}
 n,err:=result.RowsAffected();if err!=nil{return err};if n!=1{return errAccountConflict}
 if _,err=tx.Exec("DELETE FROM sandbox_memberships");err!=nil{return err}
 if _,err=tx.Exec("DELETE FROM sandbox_identities");err!=nil{return err}
 if err=writeAccountRows(tx,s);err!=nil{return err}
 if err=tx.Commit();err!=nil{return err}
 s.store.revision++
 return nil
}
