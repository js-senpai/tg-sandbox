package runtime

import (
 "database/sql"
 "encoding/json"
 "errors"
)

const identityDDL = `CREATE TABLE sandbox_identities (
 scope_bot_id INTEGER NOT NULL CHECK(scope_bot_id>=0),
 user_id INTEGER NOT NULL CHECK(user_id>0),
 first_name TEXT NOT NULL,
 username TEXT NOT NULL,
 language_code TEXT NOT NULL,
 is_premium INTEGER NOT NULL CHECK(is_premium IN (0,1)),
 PRIMARY KEY(scope_bot_id,user_id)
)`
const membershipDDL = `CREATE TABLE sandbox_memberships (
 bot_id INTEGER NOT NULL CHECK(bot_id>0),
 user_id INTEGER NOT NULL,
 scope_bot_id INTEGER NOT NULL CHECK(scope_bot_id=0 OR scope_bot_id=bot_id),
 started INTEGER NOT NULL CHECK(started IN (0,1)),
 blocked INTEGER NOT NULL CHECK(blocked IN (0,1)),
 PRIMARY KEY(bot_id,user_id),
 FOREIGN KEY(scope_bot_id,user_id) REFERENCES sandbox_identities(scope_bot_id,user_id)
)`

func(s *server)diskPayload()([]byte,error){
 state:=s.capture()
 state.Accounts=nil
 payload,err:=json.Marshal(state)
 if err==nil&&len(payload)>maxSnapshotBytes{return nil,errAccountConflict}
 return payload,err
}

// Account membership removal is not a supported operation. Promotion can
// replace a local identity with a shared one, so remove its orphan row.
func writeAccountRows(tx *sql.Tx,b *server)error{
 for id,a:=range b.accounts{
  scope:=b.bot.ID
  if a.SharedIdentity{scope=0}
  if _,err:=tx.Exec(`INSERT INTO sandbox_identities(scope_bot_id,user_id,first_name,username,language_code,is_premium)
   VALUES(?,?,?,?,?,?) ON CONFLICT(scope_bot_id,user_id) DO UPDATE SET
   first_name=excluded.first_name,username=excluded.username,language_code=excluded.language_code,is_premium=excluded.is_premium`,
   scope,id,a.User.FirstName,a.User.Username,a.User.LanguageCode,a.User.IsPremium);err!=nil{return err}
  if _,err:=tx.Exec(`INSERT INTO sandbox_memberships(bot_id,user_id,scope_bot_id,started,blocked)
   VALUES(?,?,?,?,?) ON CONFLICT(bot_id,user_id) DO UPDATE SET
   scope_bot_id=excluded.scope_bot_id,started=excluded.started,blocked=excluded.blocked`,
   b.bot.ID,id,scope,a.Started,a.Blocked);err!=nil{return err}
 }
 _,err:=tx.Exec(`DELETE FROM sandbox_identities WHERE scope_bot_id=? AND NOT EXISTS (
   SELECT 1 FROM sandbox_memberships m WHERE m.scope_bot_id=sandbox_identities.scope_bot_id AND m.user_id=sandbox_identities.user_id)`,b.bot.ID)
 return err
}

func(s *server)persistPartition(accountsChanged bool)error{
 payload,err:=s.diskPayload();if err!=nil{return err}
 tx,err:=s.store.db.Begin();if err!=nil{return err};defer tx.Rollback()
 var result sql.Result
 if s.store.botID==0{
  result,err=tx.Exec("UPDATE sandbox_state SET payload=?,revision=revision+1 WHERE id=1 AND schema_version=2 AND revision=?",payload,s.store.revision)
 }else{
  result,err=tx.Exec("UPDATE sandbox_bots SET payload=?,revision=revision+1 WHERE bot_id=? AND revision=?",payload,s.store.botID,s.store.revision)
 }
 if err!=nil{return err}
 n,err:=result.RowsAffected();if err!=nil{return err};if n!=1{return errAccountConflict}
 if accountsChanged{if err=writeAccountRows(tx,s);err!=nil{return err}}
 if err=tx.Commit();err!=nil{return err}
 s.store.revision++
 return nil
}

// The migration and revision bumps are atomic; prior binaries cannot reopen
// schema v2 and pre-existing stale writers cannot overwrite migrated rows.
func(s *server)migrateAccounts()error{
 tx,err:=s.store.db.Begin();if err!=nil{return err};defer tx.Rollback()
 if _,err=tx.Exec(identityDDL);err!=nil{return err}
 if _,err=tx.Exec(membershipDDL);err!=nil{return err}
 for _,b:=range s.registry.bots{
  payload,err:=b.diskPayload();if err!=nil{return err}
  var result sql.Result
  if b==s{
   result,err=tx.Exec("UPDATE sandbox_state SET schema_version=2,payload=?,revision=revision+1 WHERE id=1 AND schema_version=1 AND revision=?",payload,b.store.revision)
  }else{
   result,err=tx.Exec("UPDATE sandbox_bots SET payload=?,revision=revision+1 WHERE bot_id=? AND revision=?",payload,b.bot.ID,b.store.revision)
  }
  if err!=nil{return err}
  n,err:=result.RowsAffected();if err!=nil{return err};if n!=1{return errAccountConflict}
  if err=writeAccountRows(tx,b);err!=nil{return err}
 }
 if err=tx.Commit();err!=nil{return err}
 for _,b:=range s.registry.bots{b.store.revision++}
 return nil
}

// Load the current account projection in a read transaction and reject a
// concurrent change to any already-read snapshot. A single active writer
// remains the supported deployment model.
func(s *server)loadRelationalAccounts()error{
 tx,err:=s.store.db.Begin();if err!=nil{return err};defer tx.Rollback()
 var revision int64
 if err=tx.QueryRow("SELECT revision FROM sandbox_state WHERE id=1 AND schema_version=2").Scan(&revision);err!=nil{return err}
 if revision!=s.store.revision{return errAccountConflict}
 var count int
 if err=tx.QueryRow("SELECT count(*) FROM sandbox_bots").Scan(&count);err!=nil{return err}
 if count!=len(s.registry.bots)-1{return errAccountConflict}
 for _,b:=range s.registry.bots{
  if b!=s{
   if err=tx.QueryRow("SELECT revision FROM sandbox_bots WHERE bot_id=?",b.bot.ID).Scan(&revision);err!=nil{return err}
   if revision!=b.store.revision{return errAccountConflict}
  }
  b.accounts=map[int64]Account{}
 }
 rows,err:=tx.Query(`SELECT m.bot_id,m.user_id,m.scope_bot_id,m.started,m.blocked,
 i.first_name,i.username,i.language_code,i.is_premium
 FROM sandbox_memberships m LEFT JOIN sandbox_identities i
 ON i.scope_bot_id=m.scope_bot_id AND i.user_id=m.user_id`)
 if err!=nil{return err}
 defer rows.Close()
 for rows.Next(){
  var botID,id,scope int64
  var a Account
  if err=rows.Scan(&botID,&id,&scope,&a.Started,&a.Blocked,&a.User.FirstName,&a.User.Username,&a.User.LanguageCode,&a.User.IsPremium);err!=nil{return err}
  b:=s.registry.bots[botID]
  if b==nil||scope!=0&&scope!=botID||len(b.accounts)>=maxAccounts{return errors.New("invalid relational membership")}
  a.User.ID=id;a.SharedIdentity=scope==0
  b.accounts[id]=a
 }
 if err=rows.Err();err!=nil{return err}
 if err=rows.Close();err!=nil{return err}
 for _,b:=range s.registry.bots{if !validAccounts(b.accounts,b.nextUser){return errors.New("invalid relational accounts")}}
 if !s.registry.validSharedAccounts(){return errors.New("inconsistent shared virtual identities")}
 return tx.Commit()
}
