package runtime

import (
 "encoding/json"
 "errors"
 "strings"
)

// The default bot retains its legacy snapshot. Additional bot partitions have
// relational identity and independent revisions. No token is stored on disk.
func(s *server)loadBots(version int)error{
 db:=s.store.db
 if _,err:=db.Exec("CREATE TABLE IF NOT EXISTS sandbox_bots (bot_id INTEGER PRIMARY KEY, first_name TEXT NOT NULL, username TEXT NOT NULL COLLATE NOCASE UNIQUE, revision INTEGER NOT NULL, payload BLOB NOT NULL)");err!=nil{return err}
 rows,err:=db.Query("SELECT bot_id,first_name,username,revision,payload FROM sandbox_bots ORDER BY bot_id");if err!=nil{return err};defer rows.Close()
 for rows.Next(){
  var id,rev int64;var name,username string;var payload []byte
  if err=rows.Scan(&id,&name,&username,&rev,&payload);err!=nil{return err}
  if len(s.registry.bots)>=maxBots||id<=s.bot.ID||id>=s.bot.ID+maxBots||rev<0||len(payload)>maxSnapshotBytes||!validName(name)||!validBotUsername(username)||strings.EqualFold(username,s.bot.Username){return errors.New("invalid stored bot profile")}
  var state snapshot
  if json.Unmarshal(payload,&state)!=nil||state.BotID!=id||state.Messages==nil||state.Updates==nil||state.Callbacks==nil||state.NextMessage<0||state.NextUpdate<0||state.NextCallback<0||len(state.Messages)>10000||len(state.Updates)>10000||len(state.Callbacks)>10000{return errors.New("invalid stored bot state")}
  if version==1&&!validAccounts(state.Accounts,state.NextUser)||version==2&&state.Accounts!=nil{return errors.New("invalid stored bot accounts")}
  if state.Keyboards==nil{state.Keyboards=map[int64]ReplyKeyboardState{}}
  if !validCommandLists(state.CommandLists){return errors.New("invalid stored bot command settings")}
  if !validProfileOverrides(state.ProfileOverrides){return errors.New("invalid stored bot profile settings")}
  token,e:=freshBotToken(id);if e!=nil{return e}
  b:=newPartition(token,s.key);b.environment=s.registry;b.bot.FirstName=name;b.bot.Username=username;b.restore(state)
  b.store=&stateStore{db:db,revision:rev,botID:id};s.registry.bots[id]=b
 }
 return rows.Err()
}
func(s *server)saveNewBot(b *server)error{
 // Registry lock is held by caller. Root state lock prevents a race on
 // revision with default-bot mutations. Both inserts commit atomically.
 s.mu.Lock();defer s.mu.Unlock()
 payload,err:=b.diskPayload();if err!=nil{return err}
 tx,err:=s.store.db.Begin();if err!=nil{return err};defer tx.Rollback()
 result,err:=tx.Exec("UPDATE sandbox_state SET revision=revision+1 WHERE id=1 AND revision=?",s.store.revision);if err!=nil{return err}
 changed,err:=result.RowsAffected();if err!=nil{return err};if changed!=1{return errors.New("stale bot registry")}
 if _,err=tx.Exec("INSERT INTO sandbox_bots(bot_id,first_name,username,revision,payload) VALUES(?,?,?,0,?)",b.bot.ID,b.bot.FirstName,b.bot.Username,payload);err!=nil{return err}
 if err=writeAccountRows(tx,b);err!=nil{return err}
 if err=tx.Commit();err!=nil{return err}
 s.store.revision++;b.store=&stateStore{db:s.store.db,botID:b.bot.ID};return nil
}
