package runtime

import (
 "database/sql"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

func TestRelationalAccountPersistence(t *testing.T){
 path:=filepath.Join(t.TempDir(),"normalized.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 defer h.Close()
 child,_:=addBot(t,h,"Support","support_test_bot")
 id:=createAccount(t,h,"Alice")
 attach:=fmt.Sprintf("%s/%d/attach",scopedUserPath(child),id)
 if code,_:=call(t,h,"POST",attach,`{"source_bot_id":123456}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",fmt.Sprintf("/sandbox/v1/bots/%d/messages",child),fmt.Sprintf(`{"user_id":%d,"text":"hello"}`,id),controlKey);code!=200{t.Fatal(code)}
 db:=h.store.db
 var version,count,started int
 if err=db.QueryRow("SELECT schema_version FROM sandbox_state").Scan(&version);err!=nil||version!=2{t.Fatal(version,err)}
 if err=db.QueryRow("SELECT count(*) FROM sandbox_identities WHERE user_id=? AND scope_bot_id=0",id).Scan(&count);err!=nil||count!=1{t.Fatal(count,err)}
 if err=db.QueryRow("SELECT count(*),sum(started) FROM sandbox_memberships WHERE user_id=?",id).Scan(&count,&started);err!=nil||count!=2||started!=1{t.Fatal(count,started,err)}
 var raw []byte
 if err=db.QueryRow("SELECT payload FROM sandbox_state").Scan(&raw);err!=nil{t.Fatal(err)}
 var state snapshot
 if err=json.Unmarshal(raw,&state);err!=nil||state.Accounts!=nil{t.Fatal("account data still duplicated in snapshot",err)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 defer h.Close()
 _,res:=call(t,h,"GET",scopedUserPath(child),"",controlKey)
 if res["result"].([]any)[1].(map[string]any)["started"]!=true{t.Fatal(res)}
}

func TestLegacySchemaMigration(t *testing.T){
 path:=filepath.Join(t.TempDir(),"legacy.sqlite")
 if err:=os.WriteFile(path,nil,0600);err!=nil{t.Fatal(err)}
 db,err:=sql.Open("sqlite",path);if err!=nil{t.Fatal(err)}
 h:=New("123456:local_test",controlKey).(*server)
 child,token:=addBot(t,h,"Support","support_test_bot")
 b:=h.registry.byToken(token)
 id:=defaultUserID+1
 h.accounts[id]=Account{User:User{ID:id,FirstName:"Legacy A"},Started:true}
 b.accounts[id]=Account{User:User{ID:id,FirstName:"Legacy B"},Blocked:true}
 h.nextUser=id;b.nextUser=id
 h.addMessage(h.accounts[id].User,h.accounts[id].chat(),"history")
 rootRaw,_:=json.Marshal(h.capture());childRaw,_:=json.Marshal(b.capture())
 for _,stmt:=range []string{
  "CREATE TABLE sandbox_state (id INTEGER PRIMARY KEY CHECK(id=1),schema_version INTEGER NOT NULL,revision INTEGER NOT NULL,payload BLOB NOT NULL)",
  "CREATE TABLE sandbox_bots (bot_id INTEGER PRIMARY KEY,first_name TEXT NOT NULL,username TEXT NOT NULL COLLATE NOCASE UNIQUE,revision INTEGER NOT NULL,payload BLOB NOT NULL)",
 }{if _,err=db.Exec(stmt);err!=nil{t.Fatal(err)}}
 if _,err=db.Exec("INSERT INTO sandbox_state VALUES(1,1,7,?)",rootRaw);err!=nil{t.Fatal(err)}
 if _,err=db.Exec("INSERT INTO sandbox_bots VALUES(?,?,?,4,?)",child,b.bot.FirstName,b.bot.Username,childRaw);err!=nil{t.Fatal(err)}
 if err=db.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 defer h.Close()
 var n int
 if err=h.store.db.QueryRow("SELECT count(*) FROM sandbox_identities WHERE user_id=? AND scope_bot_id<>0",id).Scan(&n);err!=nil||n!=2{t.Fatal(n,err)}
 _,res:=call(t,h,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 _,res=call(t,h,"GET",scopedUserPath(child),"",controlKey)
 if res["result"].([]any)[1].(map[string]any)["blocked"]!=true{t.Fatal(res)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 defer h.Close()
 if h.accounts[id].User.FirstName!="Legacy A"{t.Fatal(h.accounts[id])}
}
func TestRelationalMutationRollback(t *testing.T){
 h,err:=Open(filepath.Join(t.TempDir(),"state.sqlite"),"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 defer h.Close()
 id:=createAccount(t,h,"Alice")
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_membership BEFORE UPDATE ON sandbox_memberships BEGIN SELECT RAISE(ABORT,'test failure'); END");err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST",controlPath,fmt.Sprintf(`{"user_id":%d,"text":"not committed"}`,id),controlKey);code!=503{t.Fatal(code)}
 if h.accounts[id].Started||len(h.messages)!=0||len(h.updates)!=0{t.Fatal("mutation leaked")}
 var started int
 if err=h.store.db.QueryRow("SELECT started FROM sandbox_memberships WHERE bot_id=? AND user_id=?",h.bot.ID,id).Scan(&started);err!=nil||started!=0{t.Fatal(started,err)}
}
