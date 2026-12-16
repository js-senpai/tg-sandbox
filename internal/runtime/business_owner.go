package runtime

import "net/http"

// Shared identities have an account-wide owner switch. The stored per-bot
// projections permit local connection checks under only the partition mutex.
// Changing the switch acquires the registry and ordered partition locks.
func(s *server)setGlobalBusinessOwner(w http.ResponseWriter,id int64,enabled bool){
 all,unlock:=s.lockAccountPartitions();defer unlock()
 owner,ok:=s.accounts[id]
 if !ok{fail(w,400,"Bad Request: user not found");return}
 members:=[]*server{s}
 if owner.SharedIdentity{
  for _,b:=range all{
   if b==s{continue}
   if a,ok:=b.accounts[id];ok&&a.SharedIdentity{members=append(members,b)}
  }
 }
 // Validate every affected queue before making any changes.
 for _,b:=range members{
  if !enabled&&b.businessConnections[id].IsEnabled&&!b.businessQueueSpace(w,1){return}
 }
 before:=map[*server]snapshot{}
 for _,b:=range members{
  if b.businessOwners[id]==enabled&&(enabled||!b.businessConnections[id].IsEnabled){continue}
  before[b]=b.capture()
  if enabled{b.businessOwners[id]=true}else{
   delete(b.businessOwners,id)
   if b.businessConnections[id].IsEnabled{b.disableBusiness([]int64{id})}
  }
 }
 if len(before)>0&&!s.commitAccounts(w,before){return}
 send(w,200,map[string]any{"user_id":id,"enabled":enabled},"")
}

// Called once on Open, before serving requests. Old development snapshots
// could differ across linked memberships. Preserve any previously enabled
// owner switch without activating new connections or emitting fake events.
// The root revision and changed partitions are persisted in one transaction.
func(s *server)normalizeBusinessOwners()error{
 enabled:=map[int64]bool{}
 for _,b:=range s.registry.bots{
  for id:=range b.businessOwners{
   if b.accounts[id].SharedIdentity{enabled[id]=true}
  }
 }
 before:=map[*server]snapshot{}
 for _,b:=range s.registry.bots{
  for id,a:=range b.accounts{
   if a.SharedIdentity&&enabled[id]&&!b.businessOwners[id]{
    if _,ok:=before[b];!ok{before[b]=b.capture()}
    b.businessOwners[id]=true
   }
  }
 }
 if len(before)==0{return nil}
 if _,ok:=before[s];!ok{before[s]=s.capture()}
 return persistAccountPartitions(s,before)
}
