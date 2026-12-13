package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

const snapshotPath="/sandbox/v1/snapshots"
func TestSnapshotRestoreSQLite(t *testing.T){
 db:=filepath.Join(t.TempDir(),"snapshot.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer func(){h.Close()}()
 ctrl:=func(path,body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,path,body,want)}
 if code,_:=call(t,h,"POST",snapshotPath,`{"action":"create","name":"base"}`,"");code!=401{t.Fatal(code)}
 ctrl("/sandbox/v1/messages",`{"text":"/start"}`,200)
 ctrl(paymentBalancePath,`{"user_id":100001,"balance":50}`,200)
 ctrl(snapshotPath,`{"action":"create","name":"base"}`,200)
 ctrl(snapshotPath,`{"action":"create","name":"base"}`,409)
 uid:=createAccount(t,h,"Later")
 ctrl("/sandbox/v1/messages",fmt.Sprintf(`{"user_id":%d,"text":"later"}`,uid),200)
 ctrl(paymentBalancePath,`{"user_id":100001,"balance":20}`,200)
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_restore BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 ctrl(snapshotPath,`{"action":"restore","name":"base"}`,503)
 if len(h.messages)!=2||h.payments.Balances[100001]!=20{t.Fatal("failed restore changed state")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_restore");err!=nil{t.Fatal(err)}
 ctrl(snapshotPath,`{"action":"restore","name":"base"}`,200)
 if len(h.accounts)!=1||len(h.messages)!=1||len(h.updates)!=1||h.payments.Balances[100001]!=50{t.Fatal("snapshot not restored")}
 ctrl("/sandbox/v1/messages",`{"text":"changed again"}`,200)
 ctrl(snapshotPath,`{"action":"restore","name":"base"}`,200)
 if len(h.messages)!=1||h.nextMessage!=1||h.nextUpdate!=1{t.Fatal("snapshot mutated")}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 if len(h.accounts)!=1||len(h.messages)!=1||h.payments.Balances[100001]!=50{t.Fatal("restore not persisted")}
 ctrl(snapshotPath,`{"action":"restore","name":"base"}`,404)
}
func TestSnapshotGuards(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 ctrl:=func(body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,snapshotPath,body,want)}
 ctrl(`{"action":"create","name":"../bad"}`,400)
 ctrl(`{"action":"create","name":"base","path":"/tmp/file"}`,400)
 ctrl(`{"action":"create","name":"base"}`,200)
 h.scenarioMu.Lock()
 code,_:=call(t,h,"POST",snapshotPath,`{"action":"restore","name":"base"}`,controlKey)
 h.scenarioMu.Unlock()
 if code!=409{t.Fatal(code)}
 h.mu.Lock();h.polling=true;h.mu.Unlock()
 ctrl(`{"action":"restore","name":"base"}`,409)
 h.mu.Lock();h.polling=false;h.mu.Unlock()
 ctrl(`{"action":"delete","name":"base"}`,200)
 ctrl(`{"action":"restore","name":"base"}`,404)
 ctrl(`{"action":"create","name":"base"}`,200)
 child,_:=addBot(t,h,"Other","snapshot_other_bot")
 ctrl(`{"action":"restore","name":"base"}`,409)
 sharedGroupPost(t,h,fmt.Sprintf("/sandbox/v1/bots/%d/snapshots",child),`{"action":"create","name":"child"}`,404)
}
