package runtime

import (
 "crypto/subtle"
 "embed"
 "encoding/json"
 "io"
 "regexp"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "sync"
 "time"
 "unicode/utf8"
)

//go:embed studio/*
var assets embed.FS

type User struct {
 ID int64 `json:"id"`
 IsBot bool `json:"is_bot"`
 FirstName string `json:"first_name"`
 Username string `json:"username,omitempty"`
 LanguageCode string `json:"language_code,omitempty"`
 IsPremium bool `json:"is_premium,omitempty"`
}
type Chat struct {
 ID int64 `json:"id"`
 Type string `json:"type"`
 FirstName string `json:"first_name,omitempty"`
 Title string `json:"title,omitempty"`
 Username string `json:"username,omitempty"`
}
type Message struct {
 ID int64 `json:"message_id"`
 From User `json:"from"`
 SenderChat *Chat `json:"sender_chat,omitempty"`
 Chat Chat `json:"chat"`
 Date int64 `json:"date"`
 Text string `json:"text,omitempty"`
 WebAppData *WebAppData `json:"web_app_data,omitempty"`
 Invoice *Invoice `json:"invoice,omitempty"`
 SuccessfulPayment *SuccessfulPayment `json:"successful_payment,omitempty"`
 RefundedPayment *RefundedPayment `json:"refunded_payment,omitempty"`
 Document *Document `json:"document,omitempty"`
 Photo []PhotoSize `json:"photo,omitempty"`
 Caption string `json:"caption,omitempty"`
 MediaGroupID string `json:"media_group_id,omitempty"`
 Entities []Entity `json:"entities,omitempty"`
 ReplyMarkup *InlineKeyboard `json:"reply_markup,omitempty"`
 ReplyToMessage *Message `json:"reply_to_message,omitempty"`
 EditDate int64 `json:"edit_date,omitempty"`
 BusinessConnectionID string `json:"business_connection_id,omitempty"`
 SenderBusinessBot *User `json:"sender_business_bot,omitempty"`
}
// Channels publish on behalf of the chat. Keep the existing value-typed
// sender internally for legacy messages, but omit it from channel wire JSON.
func(m Message)MarshalJSON()([]byte,error){
 type alias Message
 if m.Chat.Type!="channel"{return json.Marshal(alias(m))}
 return json.Marshal(struct{alias;From *User `json:"from,omitempty"`}{alias:alias(m)})
}
type Entity struct {
 Type string `json:"type"`
 Offset int `json:"offset"`
 Length int `json:"length"`
}
type Update struct {
 ID int64 `json:"update_id"`
 Message *Message `json:"message,omitempty"`
 CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
 PreCheckoutQuery *PreCheckoutQuery `json:"pre_checkout_query,omitempty"`
 BusinessConnection *BusinessConnection `json:"business_connection,omitempty"`
 BusinessMessage *Message `json:"business_message,omitempty"`
 EditedBusinessMessage *Message `json:"edited_business_message,omitempty"`
 DeletedBusinessMessages *BusinessMessagesDeleted `json:"deleted_business_messages,omitempty"`
 ChatMember *ChatMemberUpdated `json:"chat_member,omitempty"`
 MyChatMember *ChatMemberUpdated `json:"my_chat_member,omitempty"`
 EditedMessage *Message `json:"edited_message,omitempty"`
 ChannelPost *Message `json:"channel_post,omitempty"`
 EditedChannelPost *Message `json:"edited_channel_post,omitempty"`
}
type server struct {
 mu sync.Mutex
 scenarioMu sync.Mutex
 traceMu sync.Mutex
 traceEntries []apiTraceEntry
 traceCursor int
 traceSeq uint64
 savedSnapshots map[string][]byte
 faults map[string]faultRule
 activeFaultDelays int
 token,key string
 bot User
 accounts map[int64]Account
 keyboards map[int64]ReplyKeyboardState
 commandLists map[string][]BotCommand
 profileOverrides map[string]string
 businessEligible bool
 businessOwners map[int64]bool
 businessConnections map[int64]BusinessConnection
 businessUpdatesDisabled bool
 businessMessageUpdatesDisabled bool
 editedBusinessUpdatesDisabled bool
 deletedBusinessUpdatesDisabled bool
 businessReads map[int64]bool
 businessChats map[string]BusinessChatState
 businessMessages []Message
 businessClock int64
 nextBusinessMessage int64
 nextUser int64
 messages []Message
 updates []Update
 nextMessage,nextUpdate int64
 notify chan struct{}
 messageUpdates bool
 callbackUpdates bool
 callbacks []CallbackState
 nextCallback int64
 polling bool
 payments PaymentState
 preCheckoutUpdatesDisabled bool
 miniAppStorage map[int64]map[string]string
 miniAppAllowed string
 webhookAllowed string
 webhook *webhookDelivery
 webhookClosed bool
 documents map[string]StoredDocument
 groups map[int64]VirtualGroup
 nextGroup int64
 groupPrivacy bool
 chatMemberUpdates bool
 myChatMemberUpdatesDisabled bool
 editedMessageUpdatesDisabled bool
 channelPostUpdatesDisabled bool
 editedChannelPostUpdatesDisabled bool
 store *stateStore
 registry *botRegistry
 environment *botRegistry
}

// New creates an isolated in-memory sandbox. Callers must bind it to loopback.
func New(token, controlKey string) http.Handler {
 root:=newPartition(token,controlKey)
 root.registry=&botRegistry{root:root,bots:map[int64]*server{root.bot.ID:root}}
 root.environment=root.registry
 return root
}
func newPartition(token, controlKey string)*server {
 id,_:=strconv.ParseInt(strings.SplitN(token,":",2)[0],10,64)
 return &server{token:token,key:controlKey,bot:User{ID:id,IsBot:true,FirstName:"Sandbox Bot",Username:"sandbox_fixture_bot"},accounts:defaultAccounts(),documents:map[string]StoredDocument{},miniAppStorage:map[int64]map[string]string{},groups:map[int64]VirtualGroup{},keyboards:map[int64]ReplyKeyboardState{},commandLists:map[string][]BotCommand{},profileOverrides:map[string]string{},businessOwners:map[int64]bool{},businessConnections:map[int64]BusinessConnection{},businessChats:map[string]BusinessChatState{},businessReads:map[int64]bool{},businessMessages:[]Message{},nextUser:defaultUserID,messages:[]Message{},updates:[]Update{},notify:make(chan struct{}),messageUpdates:true,callbackUpdates:true,callbacks:[]CallbackState{}}
}
func send(w http.ResponseWriter,code int,result any,description string) {
 w.Header().Set("Content-Type","application/json")
 w.WriteHeader(code)
 if code>=400 { _=json.NewEncoder(w).Encode(map[string]any{"ok":false,"error_code":code,"description":description});return }
 _=json.NewEncoder(w).Encode(map[string]any{"ok":true,"result":result})
}
func fail(w http.ResponseWriter,code int,desc string){send(w,code,nil,desc)}
func equal(a,b string) bool {return b!=""&&subtle.ConstantTimeCompare([]byte(a),[]byte(b))==1}
func sameOrigin(r *http.Request) bool {
 origins:=r.Header.Values("Origin")
 if len(origins)==0{return true}
 if len(origins)!=1||origins[0]==""{return false}
 origin:=origins[0]
 u,err:=url.Parse(origin)
 return err==nil&&u.Scheme=="http"&&u.Host==r.Host&&u.User==nil&&u.Path==""&&u.RawQuery==""&&u.Fragment==""
}
func (s *server) ServeHTTP(w http.ResponseWriter,r *http.Request) {
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("X-Frame-Options","DENY")
 w.Header().Set("Referrer-Policy","no-referrer")
 w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
 if !sameOrigin(r){fail(w,403,"Forbidden: cross-origin request");return}
 if r.URL.Path=="/health"&&r.Method=="GET"{send(w,200,map[string]any{"status":"ready","protocol_version":1},"");return}
 if r.URL.Path=="/"&&r.Method=="GET"{http.Redirect(w,r,"/studio/",http.StatusSeeOther);return}
 if r.Method=="GET" {
  var name,typ string
  switch r.URL.Path {case "/studio/":name="index.html";typ="text/html; charset=utf-8";case "/studio/app.js":name="app.js";typ="text/javascript; charset=utf-8";case "/studio/brand.css":name="brand.css";typ="text/css; charset=utf-8";case "/studio/style.css":name="style.css";typ="text/css; charset=utf-8";case "/studio/logo.svg":name="logo.svg";typ="image/svg+xml"}
  if name!=""{b,err:=assets.ReadFile("studio/"+name);if err!=nil{fail(w,500,"Studio asset unavailable");return};w.Header().Set("Content-Type",typ);_,_=w.Write(b);return}
 }
 if strings.HasPrefix(r.URL.Path,"/sandbox/v1/"){
  if len(r.Header.Values("Authorization"))!=1||!equal(r.Header.Get("Authorization"),"Bearer "+s.key)||s.key==""{fail(w,401,"Unauthorized");return}
  if s.registry!=nil&&(r.URL.Path=="/sandbox/v1/bots"||strings.HasPrefix(r.URL.Path,"/sandbox/v1/bots/")){s.controlBots(w,r);return}
  if r.URL.Path=="/sandbox/v1/bot-profile"{s.controlBotProfile(w,r);return}
  if r.URL.Path=="/sandbox/v1/api-traces"{s.controlAPITraces(w,r);return}
  if r.URL.Path=="/sandbox/v1/faults"{s.controlFaults(w,r);return}
  if r.URL.Path=="/sandbox/v1/snapshots"{s.controlSnapshots(w,r);return}
  if r.URL.Path=="/sandbox/v1/scenarios/validate"{s.validateScenario(w,r);return}
  if r.URL.Path=="/sandbox/v1/scenarios/run"{s.runScenario(w,r);return}
  if r.URL.Path=="/sandbox/v1/users"||strings.HasPrefix(r.URL.Path,"/sandbox/v1/users/"){s.controlUsers(w,r);return}
  if r.URL.Path=="/sandbox/v1/payments/balance"||r.URL.Path=="/sandbox/v1/payments/checkout"||r.URL.Path=="/sandbox/v1/payments/clock"||r.URL.Path=="/sandbox/v1/payments/link-checkout"||r.URL.Path=="/sandbox/v1/payments/link-status"||r.URL.Path=="/sandbox/v1/payments/subscription"{s.controlPayments(w,r);return}
  if r.URL.Path=="/sandbox/v1/mini-app/storage"{s.controlMiniAppStorage(w,r);return}
  if r.URL.Path=="/sandbox/v1/mini-app/data"{s.miniAppData(w,r);return}
  if r.URL.Path=="/sandbox/v1/mini-app/allow"{s.controlMiniAppAllow(w,r);return}
  if r.URL.Path=="/sandbox/v1/mini-app/launch"{s.miniAppLaunch(w,r);return}
  if r.URL.Path=="/sandbox/v1/mini-app/init-data"{s.miniAppInitData(w,r);return}
  if r.URL.Path=="/sandbox/v1/groups"||strings.HasPrefix(r.URL.Path,"/sandbox/v1/groups/"){s.controlGroups(w,r);return}
  if r.URL.Path=="/sandbox/v1/documents"{s.sendMedia(w,r,true,"document");return}
  if r.URL.Path=="/sandbox/v1/photos"{s.sendMedia(w,r,true,"photo");return}
  if r.URL.Path=="/sandbox/v1/media-groups"{s.sendMediaGroup(w,r,true);return}
  if r.URL.Path=="/sandbox/v1/webhook/allow"{s.controlWebhookAllow(w,r);return}
  if strings.HasPrefix(r.URL.Path,"/sandbox/v1/business/"){s.controlBusiness(w,r);return}
  if r.URL.Path=="/sandbox/v1/keyboards"{s.controlKeyboards(w,r);return}
  if r.URL.Path=="/sandbox/v1/callbacks"{s.controlCallbacks(w,r);return}
  if r.URL.Path!="/sandbox/v1/messages"{fail(w,404,"Unknown control method");return}
  switch r.Method {
  case "GET":s.controlHistory(w,r)
  case "POST":
   var p struct{Text string `json:"text"`;UserID *int64 `json:"user_id"`}
   if !decode(w,r,&p)||!validText(p.Text){fail(w,400,"Bad Request: invalid text");return}
   s.mu.Lock()
   id:=defaultUserID;if p.UserID!=nil{id=*p.UserID}
   account,exists:=s.accounts[id];if !exists{s.mu.Unlock();fail(w,400,"Bad Request: user not found");return}
   if account.Blocked{s.mu.Unlock();fail(w,403,"Forbidden: virtual user has blocked bot");return}
   if len(s.messages)>=10000||len(s.updates)>=10000{s.mu.Unlock();fail(w,429,"Sandbox capacity reached");return}
   before:=s.checkpoint()
   account.Started=true;s.accounts[id]=account
   m:=s.addMessage(account.User,account.chat(),p.Text);if s.messageUpdates{s.enqueue(Update{Message:&m})};if !s.commitState(w,before){s.mu.Unlock();return};s.mu.Unlock()
   send(w,200,m,"")
  default:fail(w,405,"Method not allowed")
  }
  return
 }
 if strings.HasPrefix(r.URL.Path,"/file/bot"){s.downloadDocument(w,r);return}
 if !strings.HasPrefix(r.URL.Path,"/bot"){fail(w,404,"Not Found");return}
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,"/bot"),"/")
 if len(parts)!=2{fail(w,404,"Not Found");return}
 if !equal(parts[0],s.token){
  if s.registry!=nil{if target:=s.registry.byToken(parts[0]);target!=nil&&target!=s{target.ServeHTTP(w,r);return}}
  fail(w,401,"Unauthorized");return
 }
 if r.Method!="POST"&&r.Method!="GET"{fail(w,405,"Method not allowed");return}
 tw:=&traceWriter{ResponseWriter:w}
 entry:=newAPITrace(r,parts[1])
 started:=time.Now()
 defer func(){
  entry.DurationMS=time.Since(started).Milliseconds()
  entry.Status=tw.status
  entry.ResponseBytes=tw.bytes
  entry.Cancelled=r.Context().Err()!=nil
  s.appendAPITrace(entry)
 }()
 w=tw
 if rule,ok:=s.takeFault(parts[1]);ok{
  entry.Fault=rule.Kind
  entry.RetryAfter=rule.RetryAfter
  if rule.Kind=="delay"{defer s.finishFaultDelay()}
  if !applyFault(w,r,rule){return}
 }
 switch parts[1] {
 case "createInvoiceLink","sendInvoice","answerPreCheckoutQuery","getMyStarBalance","refundStarPayment","getStarTransactions","editUserStarSubscription":s.paymentBotMethod(w,r,parts[1])
 case "getMe":s.getMe(w)
 case "getChat","getChatMember","getChatMemberCount","getChatAdministrators":s.groupQuery(w,r,parts[1])
 case "banChatMember","unbanChatMember","restrictChatMember","promoteChatMember","setChatPermissions":s.moderateGroup(w,r,parts[1])
 case "setChatTitle","setChatDescription","leaveChat":s.administerChat(w,r,parts[1])
 case "sendDocument":s.sendMedia(w,r,false,"document")
 case "sendPhoto":s.sendMedia(w,r,false,"photo")
 case "sendMediaGroup":s.sendMediaGroup(w,r,false)
 case "editMessageCaption":s.editMediaCaption(w,r)
 case "getFile":s.getFile(w,r)
 case "getBusinessConnection":s.getBusinessConnection(w,r)
 case "readBusinessMessage","deleteBusinessMessages":s.businessBotMutation(w,r,parts[1])
 case "setMyName","getMyName","setMyDescription","getMyDescription","setMyShortDescription","getMyShortDescription":s.botProfileSettings(w,r,parts[1])
 case "setMyCommands","getMyCommands","deleteMyCommands":s.botCommandSettings(w,r,parts[1])
 case "getUpdates":
  s.getUpdates(w,r)
 case "getWebhookInfo":s.getWebhookInfo(w,r)
 case "setWebhook":s.setWebhook(w,r)
 case "deleteWebhook":s.deleteWebhook(w,r)
 case "deleteMessages":s.deleteGroupMessages(w,r)
 case "editMessageText","editMessageReplyMarkup","deleteMessage":
  s.mutateMessage(w,r,parts[1])
 case "answerCallbackQuery":
  s.answerCallback(w,r)
 case "sendMessage":
  p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
  if _,exists:=p["business_connection_id"];exists{s.sendBusinessMessage(w,p);return}
  for k:=range p{if k!="chat_id"&&k!="text"&&k!="reply_markup"&&k!="reply_parameters"&&k!="reply_to_message_id"&&k!="allow_sending_without_reply"{fail(w,400,"Bad Request: unsupported sendMessage parameter");return}}
  id,ok:=intParam(p,"chat_id",0);text,ok2:=p["text"].(string)
  if !ok||!ok2||!validText(text){fail(w,400,"Bad Request: invalid chat or text");return}
  var markup *InlineKeyboard;var keyboard *ReplyKeyboardState;remove:=false
  if value,exists:=p["reply_markup"];exists{var valid bool;markup,keyboard,remove,valid=parseSendMarkup(value);if !valid{fail(w,400,"Bad Request: invalid or unsupported reply_markup");return}}
  replyID,allowMissing,valid:=parseReply(p);if !valid{fail(w,400,"Bad Request: invalid or unsupported reply parameters");return}
  if id<0{if markup!=nil||keyboard!=nil||remove||p["reply_markup"]!=nil{fail(w,400,"Bad Request: group markup not implemented");return};s.sendGroupText(w,id,text,replyID,allowMissing);return}
  s.mu.Lock();account,exists:=s.accounts[id];if !exists{s.mu.Unlock();fail(w,400,"Bad Request: chat not found");return};if !account.Started||account.Blocked{s.mu.Unlock();fail(w,403,"Forbidden: bot cannot send to this user");return};if len(s.messages)>=10000{s.mu.Unlock();fail(w,429,"Sandbox capacity reached");return};var reply *Message;if replyID!=0{index:=s.messageIndex(id,replyID);if index<0&&!allowMissing{s.mu.Unlock();fail(w,400,"Bad Request: message to reply not found");return};if index>=0{copy:=s.messages[index];copy.ReplyToMessage=nil;reply=&copy}}
  before:=s.checkpoint();m:=s.addMessage(s.effectiveBot(""),account.chat(),text);m.ReplyMarkup=markup;m.ReplyToMessage=reply;s.messages[len(s.messages)-1]=m;if keyboard!=nil{s.keyboards[id]=*keyboard};if remove{delete(s.keyboards,id)};if !s.commitState(w,before){s.mu.Unlock();return};s.mu.Unlock();send(w,200,m,"")
 default:fail(w,404,"Not Found: method not implemented")
 }
}
func (s *server)addMessage(from User,chat Chat,text string)Message{s.nextMessage++;m:=Message{ID:s.nextMessage,From:from,Chat:chat,Date:time.Now().Unix(),Text:text};if !from.IsBot{if match:=commandRE.FindStringSubmatch(text);len(match)>1{m.Entities=[]Entity{{Type:"bot_command",Offset:0,Length:len(match[1])}}}};s.messages=append(s.messages,m);return m}
var commandRE=regexp.MustCompile(`^(/[A-Za-z0-9_]{1,32}(@[A-Za-z0-9_]{1,32})?)(\s|$)`)
func validText(s string)bool{return strings.TrimSpace(s)!=""&&utf8.RuneCountInString(s)<=4096}
func decode(w http.ResponseWriter,r *http.Request,out any)bool{
 return decodeBoundedJSON(w,r,out,false)
}
func params(w http.ResponseWriter,r *http.Request)(map[string]any,error){
 p:=map[string]any{}
 if r.Method=="GET"||strings.HasPrefix(r.Header.Get("Content-Type"),"application/x-www-form-urlencoded"){
  r.Body=http.MaxBytesReader(w,r.Body,65536);if err:=r.ParseForm();err!=nil{return nil,err};for k,v:=range r.Form{if len(v)!=1||!utf8.ValidString(k)||!utf8.ValidString(v[0]){return nil,io.ErrUnexpectedEOF};p[k]=v[0]};return p,nil
 }
 if r.ContentLength==0{return p,nil}
 if !decode(w,r,&p)||p==nil{return nil,io.ErrUnexpectedEOF};return p,nil
}
func intParam(p map[string]any,k string,def int64)(int64,bool){
 v,exists:=p[k];if !exists{return def,true}
 var str string;switch x:=v.(type){case string:str=x;case json.Number:str=x.String();default:return 0,false};i,err:=strconv.ParseInt(str,10,64);return i,err==nil
}

func boolParam(p map[string]any,k string)(bool,bool){
 v,exists:=p[k];if !exists{return false,true}
 switch x:=v.(type){case bool:return x,true;case string:if x=="true"||x=="1"{return true,true};if x=="false"||x=="0"{return false,true}}
 return false,false
}
// allowed_updates is sticky; existing queued events are not retroactively filtered.
func allowedKinds(v any)(message,callback,business,businessMessage,editedBusiness,deletedBusiness,chatMember,myChatMember,editedMessage,channelPost,editedChannelPost,preCheckout,valid bool){
 if str,ok:=v.(string);ok{if !decodeJSONParam(str,&v){return false,false,false,false,false,false,false,false,false,false,false,false,false}}
 a,ok:=v.([]any);if !ok{return false,false,false,false,false,false,false,false,false,false,false,false,false}
 if len(a)==0{return true,true,true,true,true,true,false,true,true,true,true,true,true}
 for _,item:=range a{kind,ok:=item.(string);if !ok||kind==""{return false,false,false,false,false,false,false,false,false,false,false,false,false};switch kind{case "message":message=true;case "callback_query":callback=true;case "business_connection":business=true;case "business_message":businessMessage=true;case "edited_business_message":editedBusiness=true;case "deleted_business_messages":deletedBusiness=true;case "chat_member":chatMember=true;case "my_chat_member":myChatMember=true;case "edited_message":editedMessage=true;case "channel_post":channelPost=true;case "edited_channel_post":editedChannelPost=true;case "pre_checkout_query":preCheckout=true}}
 return message,callback,business,businessMessage,editedBusiness,deletedBusiness,chatMember,myChatMember,editedMessage,channelPost,editedChannelPost,preCheckout,true
}
func (s *server)getUpdates(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
 for k:=range p{switch k{case "offset","limit","timeout","allowed_updates":default:fail(w,400,"Bad Request: unsupported parameter");return}}
 offset,ok:=intParam(p,"offset",0);limit,ok2:=intParam(p,"limit",100);timeout,ok3:=intParam(p,"timeout",0)
 if !ok||!ok2||!ok3||limit<1||limit>100||timeout<0||timeout>50{fail(w,400,"Bad Request: invalid offset, limit or timeout (0-50 seconds)");return}
 allowed,hasAllowed:=p["allowed_updates"];allowMessage,allowCallback,allowBusiness,allowBusinessMessage,allowEditedBusiness,allowDeletedBusiness,allowChatMember,allowMyChatMember,allowEditedMessage,allowChannelPost,allowEditedChannelPost,allowPreCheckout:=true,true,true,true,true,true,false,true,true,true,true,true
 if hasAllowed{var valid bool;allowMessage,allowCallback,allowBusiness,allowBusinessMessage,allowEditedBusiness,allowDeletedBusiness,allowChatMember,allowMyChatMember,allowEditedMessage,allowChannelPost,allowEditedChannelPost,allowPreCheckout,valid=allowedKinds(allowed);if !valid{fail(w,400,"Bad Request: invalid allowed_updates");return}}
 s.mu.Lock()
 if s.webhook!=nil{s.mu.Unlock();fail(w,409,"Conflict: webhook is active");return}
 if s.polling{s.mu.Unlock();fail(w,409,"Conflict: another getUpdates request is active");return}
 before:=s.checkpoint()
 if hasAllowed{s.messageUpdates=allowMessage;s.callbackUpdates=allowCallback;s.businessUpdatesDisabled=!allowBusiness;s.businessMessageUpdatesDisabled=!allowBusinessMessage;s.editedBusinessUpdatesDisabled=!allowEditedBusiness;s.deletedBusinessUpdatesDisabled=!allowDeletedBusiness;s.chatMemberUpdates=allowChatMember;s.myChatMemberUpdatesDisabled=!allowMyChatMember;s.editedMessageUpdatesDisabled=!allowEditedMessage;s.channelPostUpdatesDisabled=!allowChannelPost;s.editedChannelPostUpdatesDisabled=!allowEditedChannelPost;s.preCheckoutUpdatesDisabled=!allowPreCheckout}
 if offset<0{
  n:=int64(len(s.updates));if offset > -n{s.updates=append([]Update{},s.updates[n+offset:]...)}
 }else{
  i:=0;for i<len(s.updates)&&s.updates[i].ID<offset{i++};s.updates=append([]Update{},s.updates[i:]...)
 }
 if !s.commitState(w,before){s.mu.Unlock();return}
 s.polling=true;s.mu.Unlock()
 defer func(){s.mu.Lock();s.polling=false;s.mu.Unlock()}()
 timer:=time.NewTimer(time.Duration(timeout)*time.Second);defer timer.Stop()
 for{
  s.mu.Lock()
  n:=len(s.updates);if int64(n)>limit{n=int(limit)}
  if n>0||timeout==0{u:=append([]Update{},s.updates[:n]...);s.mu.Unlock();send(w,200,u,"");return}
  notify:=s.notify;s.mu.Unlock()
  select{case <-r.Context().Done():return
  case <-timer.C:send(w,200,[]Update{},"");return
  case <-notify:}
 }
}
