package runtime

import (
 "bytes"
 "database/sql"
 "encoding/json"
 "errors"
 "net/http"
 "os"
 "path/filepath"
)

const maxSnapshotBytes = 64 << 20

// Snapshot version 1 is intentionally transitional. A single row atomically
// stores the domain and queue together; later migrations can normalize it.
type snapshot struct {
 BotID int64 `json:"bot_id"`
 Accounts map[int64]Account `json:"accounts,omitempty"`
 Keyboards map[int64]ReplyKeyboardState `json:"keyboards,omitempty"`
 CommandLists map[string][]BotCommand `json:"command_lists,omitempty"`
 ProfileOverrides map[string]string `json:"profile_overrides,omitempty"`
 NextUser int64 `json:"next_user,omitempty"`
 Messages []Message `json:"messages"`
 Updates []Update `json:"updates"`
 Callbacks []CallbackState `json:"callbacks"`
 NextMessage int64 `json:"next_message"`
 NextUpdate int64 `json:"next_update"`
 NextCallback int64 `json:"next_callback"`
 MessageUpdates bool `json:"message_updates"`
 CallbackUpdates bool `json:"callback_updates"`
}

type stateStore struct {
 db *sql.DB
 revision int64
 botID int64 // zero denotes the legacy default row
}

// Open restores or creates a local SQLite environment. Authentication tokens
// are not stored. Only one writer is supported; revisions reject stale writes.
func Open(path,token,key string)(*server,error){
 if path==""{return nil,errors.New("database path required")}
 absolute,err:=filepath.Abs(path);if err!=nil{return nil,err}
 // Create an ordinary private file, never interpret input as a SQLite URI.
 file,err:=os.OpenFile(absolute,os.O_CREATE|os.O_RDWR,0600);if err!=nil{return nil,err}
 if err=file.Close();err!=nil{return nil,err}
 db,err:=sql.Open("sqlite",absolute);if err!=nil{return nil,err}
 success:=false
 defer func(){if !success{_ = db.Close()}}()
 db.SetMaxOpenConns(1)
 if _,err=db.Exec("PRAGMA busy_timeout=3000");err!=nil{return nil,err}
 if _,err=db.Exec("PRAGMA synchronous=FULL");err!=nil{return nil,err}
 if _,err=db.Exec("CREATE TABLE IF NOT EXISTS sandbox_state (id INTEGER PRIMARY KEY CHECK(id=1), schema_version INTEGER NOT NULL, revision INTEGER NOT NULL, payload BLOB NOT NULL)");err!=nil{return nil,err}
 s:=New(token,key).(*server)
 payload,err:=json.Marshal(s.capture());if err!=nil{return nil,err}
 if _,err=db.Exec("INSERT OR IGNORE INTO sandbox_state(id,schema_version,revision,payload) VALUES(1,1,0,?)",payload);err!=nil{return nil,err}
 var version int
 var revision int64
 if err=db.QueryRow("SELECT schema_version,revision,payload FROM sandbox_state WHERE id=1 AND length(payload)<=?",maxSnapshotBytes).Scan(&version,&revision,&payload);err!=nil{return nil,err}
 if version!=1||revision<0{return nil,errors.New("unsupported sandbox database schema")}
 var state snapshot
 if err=json.Unmarshal(payload,&state);err!=nil{return nil,errors.New("invalid sandbox state")}
 if state.BotID!=s.bot.ID||state.Messages==nil||state.Updates==nil||state.Callbacks==nil||state.NextMessage<0||state.NextUpdate<0||state.NextCallback<0||len(state.Messages)>10000||len(state.Updates)>10000||len(state.Callbacks)>10000{return nil,errors.New("invalid or incompatible sandbox state")}
 // Legacy version-1 snapshots predate the account map.
 if state.Accounts==nil{state.Accounts=defaultAccounts();state.NextUser=defaultUserID}
 if !validAccounts(state.Accounts,state.NextUser){return nil,errors.New("invalid sandbox accounts")}
 if state.Keyboards==nil{state.Keyboards=map[int64]ReplyKeyboardState{}}
 if !validCommandLists(state.CommandLists){return nil,errors.New("invalid sandbox command settings")}
 if !validProfileOverrides(state.ProfileOverrides){return nil,errors.New("invalid sandbox bot profile settings")}
 s.restore(state)
 s.store=&stateStore{db:db,revision:revision}
 if err=s.loadBots();err!=nil{return nil,err}
 if !s.registry.validSharedAccounts(){return nil,errors.New("inconsistent shared virtual identities")}
 success=true
 return s,nil
}

func(s *server)Close()error{
 s.mu.Lock();defer s.mu.Unlock()
 if s.store==nil{return nil}
 return s.store.db.Close()
}

// All snapshot operations require the server mutex. Nested message payloads
// are immutable in this slice; callback state values must be copied.
func(s *server)capture()snapshot{
 return snapshot{BotID:s.bot.ID,Accounts:cloneAccounts(s.accounts),Keyboards:cloneKeyboards(s.keyboards),CommandLists:cloneCommandLists(s.commandLists),ProfileOverrides:cloneProfileOverrides(s.profileOverrides),NextUser:s.nextUser,Messages:append([]Message{},s.messages...),Updates:append([]Update{},s.updates...),Callbacks:append([]CallbackState{},s.callbacks...),NextMessage:s.nextMessage,NextUpdate:s.nextUpdate,NextCallback:s.nextCallback,MessageUpdates:s.messageUpdates,CallbackUpdates:s.callbackUpdates}
}
func(s *server)restore(v snapshot){
 s.accounts=v.Accounts;s.nextUser=v.NextUser;s.keyboards=v.Keyboards;s.commandLists=cloneCommandLists(v.CommandLists);s.profileOverrides=cloneProfileOverrides(v.ProfileOverrides)
 s.messages=v.Messages;s.updates=v.Updates;s.callbacks=v.Callbacks
 s.nextMessage=v.NextMessage;s.nextUpdate=v.NextUpdate;s.nextCallback=v.NextCallback
 s.messageUpdates=v.MessageUpdates;s.callbackUpdates=v.CallbackUpdates
}
func(s *server)checkpoint()*snapshot{
 if s.store==nil{return nil}
 state:=s.capture();return &state
}
// commitState persists before returning success. Failed writes restore all
// mutated state, including counters and filters. Pollers cannot see changes
// before commit because the caller still holds the mutex.
func(s *server)commitState(w http.ResponseWriter,before *snapshot)bool{
 if before==nil{return true}
 payload,err:=json.Marshal(s.capture())
 if err==nil&&len(payload)<=maxSnapshotBytes{
  old,marshalErr:=json.Marshal(before)
  if marshalErr==nil&&bytes.Equal(old,payload){return true}
  var result sql.Result
  if s.store.botID==0{result,err=s.store.db.Exec("UPDATE sandbox_state SET payload=?,revision=revision+1 WHERE id=1 AND revision=?",payload,s.store.revision)}else{result,err=s.store.db.Exec("UPDATE sandbox_bots SET payload=?,revision=revision+1 WHERE bot_id=? AND revision=?",payload,s.store.botID,s.store.revision)}
  if err==nil{
   var changed int64
   changed,err=result.RowsAffected()
   if err==nil&&changed==1{s.store.revision++;return true}
  }
 }
 s.restore(*before)
 fail(w,503,"Sandbox state could not be saved; reopen the database")
 return false
}
