package runtime

import (
 "bytes"
 "database/sql"
 "encoding/json"
 "errors"
 "net/http"
 "os"
 "path/filepath"
 "reflect"
)

const maxSnapshotBytes = 64 << 20

// Version 2 stores current accounts in relational tables. The account field
// remains for legacy migration and in-memory rollback; disk snapshots omit it.
type snapshot struct {
 BotID int64 `json:"bot_id"`
 Documents map[string]StoredDocument `json:"documents,omitempty"`
 Groups map[int64]VirtualGroup `json:"groups,omitempty"`
 MiniAppStorage map[int64]map[string]string `json:"mini_app_storage,omitempty"`
 Payments PaymentState `json:"payments,omitempty"`
 PreCheckoutUpdatesDisabled bool `json:"pre_checkout_updates_disabled,omitempty"`
 NextGroup int64 `json:"next_group,omitempty"`
 GroupPrivacy bool `json:"group_privacy,omitempty"`
 ChatMemberUpdates bool `json:"chat_member_updates,omitempty"`
 MyChatMemberUpdatesDisabled bool `json:"my_chat_member_updates_disabled,omitempty"`
 EditedMessageUpdatesDisabled bool `json:"edited_message_updates_disabled,omitempty"`
 ChannelPostUpdatesDisabled bool `json:"channel_post_updates_disabled,omitempty"`
 EditedChannelPostUpdatesDisabled bool `json:"edited_channel_post_updates_disabled,omitempty"`
 Accounts map[int64]Account `json:"accounts,omitempty"`
 Keyboards map[int64]ReplyKeyboardState `json:"keyboards,omitempty"`
 CommandLists map[string][]BotCommand `json:"command_lists,omitempty"`
 ProfileOverrides map[string]string `json:"profile_overrides,omitempty"`
 BusinessEligible bool `json:"business_eligible,omitempty"`
 BusinessOwners map[int64]bool `json:"business_owners,omitempty"`
 BusinessConnections map[int64]BusinessConnection `json:"business_connections,omitempty"`
 BusinessUpdatesDisabled bool `json:"business_updates_disabled,omitempty"`
 BusinessMessageUpdatesDisabled bool `json:"business_message_updates_disabled,omitempty"`
 EditedBusinessUpdatesDisabled bool `json:"edited_business_updates_disabled,omitempty"`
 DeletedBusinessUpdatesDisabled bool `json:"deleted_business_updates_disabled,omitempty"`
 BusinessReads map[int64]bool `json:"business_reads,omitempty"`
 BusinessChats map[string]BusinessChatState `json:"business_chats,omitempty"`
 BusinessMessages []Message `json:"business_messages,omitempty"`
 BusinessClock int64 `json:"business_clock,omitempty"`
 NextBusinessMessage int64 `json:"next_business_message,omitempty"`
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
 if _,err=db.Exec("PRAGMA foreign_keys=ON");err!=nil{return nil,err}
 if _,err=db.Exec("CREATE TABLE IF NOT EXISTS sandbox_state (id INTEGER PRIMARY KEY CHECK(id=1), schema_version INTEGER NOT NULL, revision INTEGER NOT NULL, payload BLOB NOT NULL)");err!=nil{return nil,err}
 s:=New(token,key).(*server)
 payload,err:=json.Marshal(s.capture());if err!=nil{return nil,err}
 if _,err=db.Exec("INSERT OR IGNORE INTO sandbox_state(id,schema_version,revision,payload) VALUES(1,1,0,?)",payload);err!=nil{return nil,err}
 var version int
 var revision int64
 if err=db.QueryRow("SELECT schema_version,revision,payload FROM sandbox_state WHERE id=1 AND length(payload)<=?",maxSnapshotBytes).Scan(&version,&revision,&payload);err!=nil{return nil,err}
 if (version!=1&&version!=2)||revision<0{return nil,errors.New("unsupported sandbox database schema")}
 var state snapshot
 if err=json.Unmarshal(payload,&state);err!=nil{return nil,errors.New("invalid sandbox state")}
 if state.BotID!=s.bot.ID||state.Messages==nil||state.Updates==nil||state.Callbacks==nil||state.NextMessage<0||state.NextUpdate<0||state.NextCallback<0||len(state.Messages)>10000||len(state.Updates)>10000||len(state.Callbacks)>10000{return nil,errors.New("invalid or incompatible sandbox state")}
 // Legacy version-1 snapshots predate the account map.
 if version==1{
  if state.Accounts==nil{state.Accounts=defaultAccounts();state.NextUser=defaultUserID}
  if !validAccounts(state.Accounts,state.NextUser){return nil,errors.New("invalid sandbox accounts")}
 }else if state.Accounts!=nil{return nil,errors.New("unexpected account snapshot in schema v2")}
 if state.Keyboards==nil{state.Keyboards=map[int64]ReplyKeyboardState{}}
 if !validCommandLists(state.CommandLists){return nil,errors.New("invalid sandbox command settings")}
 if !validProfileOverrides(state.ProfileOverrides){return nil,errors.New("invalid sandbox bot profile settings")}
 s.restore(state)
 s.store=&stateStore{db:db,revision:revision}
 if err=s.loadBots(version);err!=nil{return nil,err}
 if version==1{
  if !s.registry.validSharedAccounts(){return nil,errors.New("inconsistent shared virtual identities")}
  if err=s.migrateAccounts();err!=nil{return nil,err}
 }else if err=s.loadRelationalAccounts();err!=nil{return nil,err}
 for _,b:=range s.registry.bots{if !b.validBusinessState()||!b.validBusinessMessages()||!b.validDocuments()||!b.validGroups()||!b.validMiniAppStorage()||!b.validPayments(){return nil,errors.New("invalid business, media or group state")}}
 if !s.registry.validSharedGroups(){return nil,errors.New("inconsistent shared groups")}
 if err=s.normalizeBusinessOwners();err!=nil{return nil,err}
 success=true
 return s,nil
}

func(s *server)Close()error{
 s.stopWebhooks()
 s.mu.Lock();defer s.mu.Unlock()
 if s.store==nil{return nil}
 return s.store.db.Close()
}

// All snapshot operations require the server mutex. Nested message payloads
// are immutable in this slice; callback state values must be copied.
func(s *server)capture()snapshot{
 return snapshot{BotID:s.bot.ID,Documents:cloneDocuments(s.documents),Groups:cloneGroups(s.groups),MiniAppStorage:cloneMiniAppStorage(s.miniAppStorage),Payments:clonePayments(s.payments),PreCheckoutUpdatesDisabled:s.preCheckoutUpdatesDisabled,NextGroup:s.nextGroup,GroupPrivacy:s.groupPrivacy,ChatMemberUpdates:s.chatMemberUpdates,MyChatMemberUpdatesDisabled:s.myChatMemberUpdatesDisabled,EditedMessageUpdatesDisabled:s.editedMessageUpdatesDisabled,ChannelPostUpdatesDisabled:s.channelPostUpdatesDisabled,EditedChannelPostUpdatesDisabled:s.editedChannelPostUpdatesDisabled,Accounts:cloneAccounts(s.accounts),Keyboards:cloneKeyboards(s.keyboards),CommandLists:cloneCommandLists(s.commandLists),ProfileOverrides:cloneProfileOverrides(s.profileOverrides),BusinessEligible:s.businessEligible,BusinessOwners:cloneBusinessMap(s.businessOwners),BusinessConnections:cloneBusinessMap(s.businessConnections),BusinessUpdatesDisabled:s.businessUpdatesDisabled,BusinessMessageUpdatesDisabled:s.businessMessageUpdatesDisabled,EditedBusinessUpdatesDisabled:s.editedBusinessUpdatesDisabled,DeletedBusinessUpdatesDisabled:s.deletedBusinessUpdatesDisabled,BusinessReads:cloneBusinessMap(s.businessReads),BusinessChats:cloneBusinessChats(s.businessChats),BusinessMessages:append([]Message{},s.businessMessages...),BusinessClock:s.businessClock,NextBusinessMessage:s.nextBusinessMessage,NextUser:s.nextUser,Messages:append([]Message{},s.messages...),Updates:append([]Update{},s.updates...),Callbacks:append([]CallbackState{},s.callbacks...),NextMessage:s.nextMessage,NextUpdate:s.nextUpdate,NextCallback:s.nextCallback,MessageUpdates:s.messageUpdates,CallbackUpdates:s.callbackUpdates}
}
func(s *server)restore(v snapshot){
 s.documents=cloneDocuments(v.Documents);s.groups=cloneGroups(v.Groups);s.miniAppStorage=cloneMiniAppStorage(v.MiniAppStorage);s.payments=clonePayments(v.Payments);s.preCheckoutUpdatesDisabled=v.PreCheckoutUpdatesDisabled;s.nextGroup=v.NextGroup;s.groupPrivacy=v.GroupPrivacy;s.chatMemberUpdates=v.ChatMemberUpdates;s.myChatMemberUpdatesDisabled=v.MyChatMemberUpdatesDisabled;s.editedMessageUpdatesDisabled=v.EditedMessageUpdatesDisabled;s.channelPostUpdatesDisabled=v.ChannelPostUpdatesDisabled;s.editedChannelPostUpdatesDisabled=v.EditedChannelPostUpdatesDisabled
 s.accounts=v.Accounts;s.nextUser=v.NextUser;s.keyboards=cloneKeyboards(v.Keyboards);s.commandLists=cloneCommandLists(v.CommandLists);s.profileOverrides=cloneProfileOverrides(v.ProfileOverrides)
 s.businessEligible=v.BusinessEligible;s.businessOwners=cloneBusinessMap(v.BusinessOwners);s.businessConnections=cloneBusinessMap(v.BusinessConnections);s.businessUpdatesDisabled=v.BusinessUpdatesDisabled
 s.businessMessageUpdatesDisabled=v.BusinessMessageUpdatesDisabled;s.editedBusinessUpdatesDisabled=v.EditedBusinessUpdatesDisabled;s.deletedBusinessUpdatesDisabled=v.DeletedBusinessUpdatesDisabled;s.businessReads=cloneBusinessMap(v.BusinessReads);s.businessChats=cloneBusinessChats(v.BusinessChats);s.businessMessages=append([]Message{},v.BusinessMessages...);s.businessClock=v.BusinessClock;s.nextBusinessMessage=v.NextBusinessMessage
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
 if s.saveState(before){return true}
 fail(w,503,"Sandbox state could not be saved; reopen the database")
 return false
}
func(s *server)saveState(before *snapshot)bool{
 if before==nil{return true}
 payload,err:=json.Marshal(s.capture())
 if err==nil&&len(payload)<=maxSnapshotBytes{
  old,marshalErr:=json.Marshal(before)
  if marshalErr==nil&&bytes.Equal(old,payload){return true}
  if err=s.persistPartition(!reflect.DeepEqual(before.Accounts,s.accounts));err==nil{return true}
 }
 s.restore(*before)
 return false
}
