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

func TestSnapshotCapacityAndAuthorizationReset(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 ctrl:=func(body string,want int){t.Helper();sharedGroupPost(t,h,snapshotPath,body,want)}
 for i:=0;i<4;i++{ctrl(fmt.Sprintf(`{"action":"create","name":"s%d"}`,i),200)}
 ctrl(`{"action":"create","name":"extra"}`,429)
 h.mu.Lock();h.miniAppAllowed="http://127.0.0.1:3000/app";h.webhookAllowed="http://127.0.0.1:3000/hook";h.mu.Unlock()
 ctrl(`{"action":"restore","name":"s0"}`,200)
 if h.miniAppAllowed!=""||h.webhookAllowed!=""{t.Fatal("restore retained authorization")}
 ctrl(`{"action":"delete","name":"s0"}`,200)
 ctrl(`{"action":"create","name":"extra"}`,200)
}
func TestSnapshotRejectsStaleWriter(t *testing.T){
 db:=filepath.Join(t.TempDir(),"stale.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 sharedGroupPost(t,h,snapshotPath,`{"action":"create","name":"base"}`,200)
 other,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer other.Close()
 sharedGroupPost(t,other,"/sandbox/v1/messages",`{"text":"other writer"}`,200)
 sharedGroupPost(t,h,snapshotPath,`{"action":"restore","name":"base"}`,503)
 if len(h.messages)!=0||len(other.messages)!=1{t.Fatal("stale restore mutated state")}
}

func TestMultiBotSnapshotAtomicRestore(t *testing.T){
 db:=filepath.Join(t.TempDir(),"multi-snapshot.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer func(){h.Close()}()
 child,token:=addBot(t,h,"Second","multi_snapshot_bot")
 b:=h.registry.bots[child]
 owner:=createAccount(t,h,"Owner")
 sharedGroupPost(t,h,fmt.Sprintf("/sandbox/v1/users/%d/settings",owner),`{"is_premium":false}`,200)
 id:=createGroupFixture(t,h,owner,"group")
 path:=fmt.Sprintf("%s/%d",groupsPath,id)
 scoped:=fmt.Sprintf("/sandbox/v1/bots/%d",child)
 ctrl:=func(path,body string,want int){t.Helper();sharedGroupPost(t,h,path,body,want)}
 ctrl(fmt.Sprintf("%s/users/%d/attach",scoped,owner),`{"source_bot_id":123456}`,200)
 ctrl(path+"/attach",fmt.Sprintf(`{"bot_id":%d}`,child),200)
 ctrl(path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"baseline"}`,owner),200)
 ctrl(paymentBalancePath,`{"user_id":100001,"balance":50}`,200)
 ctrl(scoped+ "/payments/balance",`{"user_id":100001,"balance":70}`,200)
 ctrl(snapshotPath,`{"action":"create","name":"multi"}`,200)
 ctrl(path+"/messages",fmt.Sprintf(`{"user_id":%d,"text":"later"}`,owner),200)
 ctrl(fmt.Sprintf("/sandbox/v1/users/%d/settings",owner),`{"is_premium":true}`,200)
 later:=createAccount(t,h,"Later")
 ctrl(fmt.Sprintf("%s/users/%d/attach",scoped,later),`{"source_bot_id":123456}`,200)
 ctrl(scoped+"/payments/balance",`{"user_id":100001,"balance":10}`,200)
 b.scenarioMu.Lock();code,_:=call(t,h,"POST",snapshotPath,`{"action":"restore","name":"multi"}`,controlKey);b.scenarioMu.Unlock()
 if code!=409{t.Fatal(code)}
 b.mu.Lock();b.polling=true;b.mu.Unlock()
 ctrl(snapshotPath,`{"action":"restore","name":"multi"}`,409)
 b.mu.Lock();b.polling=false;b.mu.Unlock()
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_multi_restore BEFORE UPDATE ON sandbox_bots BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 ctrl(snapshotPath,`{"action":"restore","name":"multi"}`,503)
 if len(h.messages)!=2||len(b.messages)!=2||b.payments.Balances[100001]!=10||!b.accounts[owner].User.IsPremium{t.Fatal("partial rollback")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_multi_restore");err!=nil{t.Fatal(err)}
 ctrl(snapshotPath,`{"action":"restore","name":"multi"}`,200)
 check:=func(){t.Helper();if len(h.messages)!=1||len(b.messages)!=1||b.payments.Balances[100001]!=70||h.payments.Balances[100001]!=50||len(h.accounts)!=2||len(b.accounts)!=2||h.accounts[owner].User.IsPremium||b.accounts[owner].User.IsPremium||!h.registry.validSharedAccounts()||!h.registry.validSharedGroups(){t.Fatal("multi restore mismatch")}}
 check()
 if b.token!=token{t.Fatal("credentials changed")}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};b=h.registry.bots[child];check()
}

func TestSnapshotRestoreEmptyReplyKeyboard(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 child,token:=addBot(t,h,"Keyboard","snapshot_keyboard_bot")
 ctrl:=func(body string){t.Helper();sharedGroupPost(t,h,snapshotPath,body,200)}
 ctrl(`{"action":"create","name":"empty"}`)
 for i:=0;i<2;i++{
  ctrl(`{"action":"restore","name":"empty"}`)
  for _,fixture:=range []struct{token,path string}{
   {"123456:local_test","/sandbox/v1/keyboards"},
   {token,fmt.Sprintf("/sandbox/v1/bots/%d/keyboards",child)},
  }{
   if code,_:=call(t,h,"POST","/bot"+fixture.token+"/sendMessage",`{"chat_id":100001,"text":"Choose","reply_markup":{"keyboard":[["Yes"]],"one_time_keyboard":true}}`,"");code!=200{t.Fatal(code)}
   if code,_:=call(t,h,"POST",fixture.path,`{"chat_id":100001,"row":0,"column":0}`,controlKey);code!=200{t.Fatal(code)}
   _,res:=call(t,h,"GET",fixture.path+"?chat_id=100001","",controlKey)
   if res["result"].(map[string]any)["hidden"]!=true{t.Fatal(res)}
  }
 }
}
