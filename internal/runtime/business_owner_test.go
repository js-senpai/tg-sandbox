package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

func businessScope(bot int64)string{return fmt.Sprintf("/sandbox/v1/bots/%d/business/",bot)}
func requireBusinessCode(t *testing.T,h *server,path,body string,want int){
 t.Helper()
 if code,res:=call(t,h,"POST",path,body,controlKey);code!=want{t.Fatal(path,code,res,want)}
}
func ownerEnabled(t *testing.T,h *server,path string,id int64)bool{
 t.Helper()
 code,res:=call(t,h,"GET",path+"accounts","",controlKey)
 if code!=200{t.Fatal(code,res)}
 for _,v:=range res["result"].([]any){if v==float64(id){return true}}
 return false
}
func TestGlobalBusinessOwner(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 child,_:=addBot(t,h,"Support","support_global_bot")
 third,_:=addBot(t,h,"Third","third_global_bot")
 owner:=createAccount(t,h,"Owner")
 attach:=func(bot int64){requireBusinessCode(t,h,fmt.Sprintf("%s/%d/attach",scopedUserPath(bot),owner),`{"source_bot_id":123456}`,200)}
 attach(child)
 on:=fmt.Sprintf(`{"user_id":%d,"enabled":true}`,owner)
 off:=fmt.Sprintf(`{"user_id":%d,"enabled":false}`,owner)
 conn:=fmt.Sprintf(`{"user_id":%d,"is_enabled":true,"rights":{"can_reply":true}}`,owner)
 requireBusinessCode(t,h,businessPath+"accounts",on,200)
 if !ownerEnabled(t,h,businessScope(child),owner){t.Fatal("owner flag not shared")}
 attach(third)
 if !ownerEnabled(t,h,businessScope(third),owner){t.Fatal("new membership missing owner flag")}
 for _,p:=range []string{businessPath,businessScope(child)}{
  requireBusinessCode(t,h,p+"eligibility",`{"enabled":true}`,200)
  requireBusinessCode(t,h,p+"connections",conn,200)
 }
 requireBusinessCode(t,h,businessScope(third)+"accounts",off,200)
 for _,p:=range []string{businessPath,businessScope(child),businessScope(third)}{
  if ownerEnabled(t,h,p,owner){t.Fatal("owner flag still enabled",p)}
 }
 for _,p:=range []string{businessPath,businessScope(child)}{
  _,res:=call(t,h,"GET",p+"connections","",controlKey)
  if res["result"].([]any)[0].(map[string]any)["is_enabled"]!=false{t.Fatal(res)}
  requireBusinessCode(t,h,p+"connections",conn,403)
 }
 requireBusinessCode(t,h,businessPath+"accounts",on,200)
 for _,p:=range []string{businessPath,businessScope(child)}{
  _,res:=call(t,h,"GET",p+"connections","",controlKey)
  if res["result"].([]any)[0].(map[string]any)["is_enabled"]!=false{t.Fatal("unexpected reconnect",res)}
 }
 requireBusinessCode(t,h,businessPath+"accounts",`{"user_id":100001,"enabled":true}`,200)
 if ownerEnabled(t,h,businessScope(child),defaultUserID){t.Fatal("fixture must remain local")}
}
func TestGlobalBusinessOwnerRollbackAndRestart(t *testing.T){
 path:=filepath.Join(t.TempDir(),"global-business.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,token:=addBot(t,h,"Support","support_global_bot")
 owner:=createAccount(t,h,"Owner")
 requireBusinessCode(t,h,fmt.Sprintf("%s/%d/attach",scopedUserPath(child),owner),`{"source_bot_id":123456}`,200)
 on:=fmt.Sprintf(`{"user_id":%d,"enabled":true}`,owner)
 off:=fmt.Sprintf(`{"user_id":%d,"enabled":false}`,owner)
 conn:=fmt.Sprintf(`{"user_id":%d,"is_enabled":true}`,owner)
 requireBusinessCode(t,h,businessPath+"accounts",on,200)
 for _,p:=range []string{businessPath,businessScope(child)}{
  requireBusinessCode(t,h,p+"eligibility",`{"enabled":true}`,200)
  requireBusinessCode(t,h,p+"connections",conn,200)
 }
 b:=h.registry.byToken(token)
 b.updates=make([]Update,10000)
 requireBusinessCode(t,h,businessPath+"accounts",off,429)
 if !h.businessOwners[owner]||!b.businessOwners[owner]||!h.businessConnections[owner].IsEnabled||!b.businessConnections[owner].IsEnabled{t.Fatal("partial revocation")}
 b.updates=[]Update{}
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_business BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 requireBusinessCode(t,h,businessPath+"accounts",off,503)
 if !h.businessOwners[owner]||!b.businessOwners[owner]||!h.businessConnections[owner].IsEnabled||!b.businessConnections[owner].IsEnabled{t.Fatal("rollback failed")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_business");err!=nil{t.Fatal(err)}
 requireBusinessCode(t,h,businessScope(child)+"accounts",off,200)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 for _,p:=range []string{businessPath,businessScope(child)}{
  if ownerEnabled(t,h,p,owner){t.Fatal("revocation lost")}
  _,res:=call(t,h,"GET",p+"connections","",controlKey)
  if res["result"].([]any)[0].(map[string]any)["is_enabled"]!=false{t.Fatal(res)}
 }
}

func TestLegacyBusinessOwnerReconciliation(t *testing.T){
 path:=filepath.Join(t.TempDir(),"legacy-business.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 child,token:=addBot(t,h,"Support","legacy_global_bot")
 owner:=createAccount(t,h,"Owner")
 requireBusinessCode(t,h,fmt.Sprintf("%s/%d/attach",scopedUserPath(child),owner),`{"source_bot_id":123456}`,200)
 requireBusinessCode(t,h,businessPath+"accounts",fmt.Sprintf(`{"user_id":%d,"enabled":true}`,owner),200)
 requireBusinessCode(t,h,businessPath+"eligibility",`{"enabled":true}`,200)
 requireBusinessCode(t,h,businessPath+"connections",fmt.Sprintf(`{"user_id":%d,"is_enabled":true}`,owner),200)
 // Construct the divergent projection that older development builds stored.
 b:=h.registry.byToken(token)
 b.mu.Lock();delete(b.businessOwners,owner)
 err=b.persistPartition(false);b.mu.Unlock()
 if err!=nil{t.Fatal(err)}
 previousRoot:=h.store.revision;previousChild:=b.store.revision
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 b=h.registry.bots[child]
 if !b.businessOwners[owner]||!h.businessConnections[owner].IsEnabled||len(b.businessConnections)!=0||len(b.updates)!=0{t.Fatal("legacy reconciliation changed connections or emitted events")}
 if h.store.revision!=previousRoot+1||b.store.revision!=previousChild+1{t.Fatal("reconciliation did not advance revisions")}
 revision:=h.store.revision
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 if !h.registry.bots[child].businessOwners[owner]||h.store.revision!=revision{t.Fatal("migration was not persisted or idempotent")}
}
