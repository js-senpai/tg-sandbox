package runtime

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "net"
 "net/http"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "time"
)

var webhookSecretRE=regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)
var webhookPathRE=regexp.MustCompile(`^/[A-Za-z0-9._/-]*$`)

type webhookDelivery struct{
 url string
 secret string
 cancel context.CancelFunc
 done chan struct{}
 inFlight bool
 lastError string
 lastErrorDate int64
}

// Explicit exact URL allowlist, intentionally narrower than Telegram's
// public HTTPS support. No DNS, credentials, query, fragment or escaped path.
func validWebhookURL(raw string)bool{
 if len(raw)>2048{return false}
 u,err:=url.Parse(raw)
 if err!=nil||u.Scheme!="http"||u.Opaque!=""||u.User!=nil||u.Hostname()!="127.0.0.1"||u.RawQuery!=""||u.ForceQuery||u.Fragment!=""||u.RawFragment!=""||strings.Contains(raw,"#")||u.RawPath!=""||!webhookPathRE.MatchString(u.Path){return false}
 port,err:=strconv.Atoi(u.Port())
 if err!=nil||port<1||port>65535||u.Host!="127.0.0.1:"+strconv.Itoa(port){return false}
 for _,part:=range strings.Split(u.Path,"/"){if part=="."||part==".."{return false}}
 return raw=="http://"+u.Host+u.Path
}

func(s *server)controlWebhookAllow(w http.ResponseWriter,r *http.Request){
 if r.Method=="GET"{
  s.mu.Lock();defer s.mu.Unlock()
  send(w,200,map[string]string{"url":s.webhookAllowed},"");return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{URL *string `json:"url"`}
 if !strictJSON(w,r,&p)||p.URL==nil||*p.URL!=""&&!validWebhookURL(*p.URL){fail(w,400,"Bad Request: invalid local webhook destination");return}
 s.mu.Lock();defer s.mu.Unlock()
 if s.webhookClosed{fail(w,503,"Sandbox is closing");return}
 if s.webhook!=nil&&s.webhookAllowed!=*p.URL{fail(w,409,"Conflict: delete webhook before changing authorization");return}
 s.webhookAllowed=*p.URL
 send(w,200,map[string]string{"url":s.webhookAllowed},"")
}

func(s *server)webhookInfo()map[string]any{
 info:=map[string]any{"url":"","has_custom_certificate":false,"pending_update_count":len(s.updates)}
 if run:=s.webhook;run!=nil{
  info["url"]=run.url;info["max_connections"]=1;info["ip_address"]="127.0.0.1"
  if run.lastError!=""{info["last_error_message"]=run.lastError;info["last_error_date"]=run.lastErrorDate}
 }
 kinds:=[]string{}
 if s.messageUpdates{kinds=append(kinds,"message")}
 if s.callbackUpdates{kinds=append(kinds,"callback_query")}
 if !s.businessUpdatesDisabled{kinds=append(kinds,"business_connection")}
 if !s.businessMessageUpdatesDisabled{kinds=append(kinds,"business_message")}
 if !s.editedBusinessUpdatesDisabled{kinds=append(kinds,"edited_business_message")}
 if !s.deletedBusinessUpdatesDisabled{kinds=append(kinds,"deleted_business_messages")}
 if s.chatMemberUpdates{kinds=append(kinds,"chat_member")}
 if !s.myChatMemberUpdatesDisabled{kinds=append(kinds,"my_chat_member")}
 if !s.editedMessageUpdatesDisabled{kinds=append(kinds,"edited_message")}
 if !s.channelPostUpdatesDisabled{kinds=append(kinds,"channel_post")}
 if !s.editedChannelPostUpdatesDisabled{kinds=append(kinds,"edited_channel_post")}
 if !s.preCheckoutUpdatesDisabled{kinds=append(kinds,"pre_checkout_query")}
 info["allowed_updates"]=kinds
 return info
}
func(s *server)getWebhookInfo(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r)
 if err!=nil||len(p)!=0{fail(w,400,"Bad Request: invalid webhook info parameters");return}
 s.mu.Lock();defer s.mu.Unlock()
 send(w,200,s.webhookInfo(),"")
}

func(s *server)setWebhook(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid webhook parameters");return}
 for k:=range p{switch k{case "url","secret_token","drop_pending_updates","allowed_updates","max_connections":default:fail(w,400,"Bad Request: unsupported webhook parameter");return}}
 raw,ok:=p["url"].(string)
 drop,dropOK:=boolParam(p,"drop_pending_updates")
 max,maxOK:=intParam(p,"max_connections",1)
 if !ok||!dropOK||!maxOK||max!=1||raw!=""&&!validWebhookURL(raw){fail(w,400,"Bad Request: invalid or unsupported local webhook configuration");return}
 if raw==""{
  for k:=range p{if k!="url"&&k!="drop_pending_updates"{fail(w,400,"Bad Request: unsupported empty webhook parameters");return}}
  s.removeWebhook(w,drop);return
 }
 secret:=""
 if v,exists:=p["secret_token"];exists{
  secret,ok=v.(string);if !ok||!webhookSecretRE.MatchString(secret){fail(w,400,"Bad Request: invalid webhook secret");return}
 }
 allowed,hasAllowed:=p["allowed_updates"]
 m,c,b,bm,e,d,cm,mm,em,cp,ecp,pc:=true,true,true,true,true,true,false,true,true,true,true,true
 if hasAllowed{var valid bool;m,c,b,bm,e,d,cm,mm,em,cp,ecp,pc,valid=allowedKinds(allowed);if !valid{fail(w,400,"Bad Request: invalid allowed_updates");return}}
 s.mu.Lock();defer s.mu.Unlock()
 if s.webhookClosed{fail(w,503,"Sandbox is closing");return}
 if raw!=s.webhookAllowed{fail(w,403,"Forbidden: webhook destination is not authorized");return}
 if s.polling||s.webhook!=nil&&s.webhook.inFlight{fail(w,409,"Conflict: polling or webhook delivery active");return}
 before:=s.checkpoint()
 if hasAllowed{s.messageUpdates=m;s.callbackUpdates=c;s.businessUpdatesDisabled=!b;s.businessMessageUpdatesDisabled=!bm;s.editedBusinessUpdatesDisabled=!e;s.deletedBusinessUpdatesDisabled=!d;s.chatMemberUpdates=cm;s.myChatMemberUpdatesDisabled=!mm;s.editedMessageUpdatesDisabled=!em;s.channelPostUpdatesDisabled=!cp;s.editedChannelPostUpdatesDisabled=!ecp;s.preCheckoutUpdatesDisabled=!pc}
 if drop{s.updates=[]Update{}}
 if !s.commitState(w,before){return}
 if s.webhook!=nil{s.webhook.cancel()}
 ctx,cancel:=context.WithCancel(context.Background())
 run:=&webhookDelivery{url:raw,secret:secret,cancel:cancel,done:make(chan struct{})}
 s.webhook=run
 go s.deliverWebhooks(ctx,run)
 send(w,200,true,"")
}
func(s *server)deleteWebhook(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid webhook parameters");return}
 for k:=range p{if k!="drop_pending_updates"{fail(w,400,"Bad Request: unsupported webhook parameter");return}}
 drop,ok:=boolParam(p,"drop_pending_updates");if !ok{fail(w,400,"Bad Request: invalid drop_pending_updates");return}
 s.removeWebhook(w,drop)
}
func(s *server)removeWebhook(w http.ResponseWriter,drop bool){
 s.mu.Lock();defer s.mu.Unlock()
 if s.webhook!=nil&&s.webhook.inFlight{fail(w,409,"Conflict: webhook delivery active");return}
 if drop{
  before:=s.checkpoint();s.updates=[]Update{}
  if !s.commitState(w,before){return}
 }
 if s.webhook!=nil{s.webhook.cancel();s.webhook=nil}
 send(w,200,true,"")
}

func webhookClient(raw string)*http.Client{
 u,_:=url.Parse(raw)
 dest:=u.Host
 dialer:=net.Dialer{Timeout:3*time.Second}
 transport:=&http.Transport{
  Proxy:nil,DisableKeepAlives:true,DisableCompression:true,MaxResponseHeaderBytes:16384,
  DialContext:func(ctx context.Context,network,addr string)(net.Conn,error){
   if addr!=dest{return nil,errors.New("invalid webhook dial destination")}
   return dialer.DialContext(ctx,"tcp4",dest)
  },
 }
 return &http.Client{Transport:transport,Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
}

func webhookAttempt(ctx context.Context,client *http.Client,run *webhookDelivery,u Update)string{
 body,err:=json.Marshal(u);if err!=nil{return "Webhook update encoding failed"}
 req,err:=http.NewRequestWithContext(ctx,"POST",run.url,bytes.NewReader(body));if err!=nil{return "Webhook request failed"}
 req.Header.Set("Content-Type","application/json")
 if run.secret!=""{req.Header.Set("X-Telegram-Bot-Api-Secret-Token",run.secret)}
 resp,err:=client.Do(req)
 if err!=nil{return "Webhook connection or timeout failure"}
 _=resp.Body.Close()
 if resp.StatusCode<200||resp.StatusCode>=300{return "Webhook returned HTTP "+strconv.Itoa(resp.StatusCode)}
 return ""
}

// One in-flight update per bot. Keep the queue head until the receiver
// returns 2xx and the acknowledgement is durably committed.
func(s *server)deliverWebhooks(ctx context.Context,run *webhookDelivery){
 defer close(run.done)
 client:=webhookClient(run.url);defer client.CloseIdleConnections()
 delay:=250*time.Millisecond
 for{
  s.mu.Lock()
  if s.webhook!=run||ctx.Err()!=nil{s.mu.Unlock();return}
  if len(s.updates)==0{
   notify:=s.notify;s.mu.Unlock()
   select{case <-ctx.Done():return;case <-notify:continue}
  }
  u:=s.updates[0];run.inFlight=true;s.mu.Unlock()
  problem:=webhookAttempt(ctx,client,run,u)
  s.mu.Lock()
  run.inFlight=false
  if s.webhook!=run||ctx.Err()!=nil{s.mu.Unlock();return}
  if problem==""{
   // No polling or queue dropping can run while this attempt is active.
   before:=s.checkpoint()
   s.updates=append([]Update{},s.updates[1:]...)
   if !s.saveState(before){
    run.lastError="Webhook acknowledgement could not be saved; reopen database"
    run.lastErrorDate=time.Now().Unix()
    s.mu.Unlock()
    // Pause rather than repeatedly deliver an already accepted update.
    <-ctx.Done();return
   }
   run.lastError="";run.lastErrorDate=0;delay=250*time.Millisecond
   s.mu.Unlock();continue
  }
  run.lastError=problem;run.lastErrorDate=time.Now().Unix()
  s.mu.Unlock()
  timer:=time.NewTimer(delay)
  select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
  if delay<5*time.Second{delay*=2;if delay>5*time.Second{delay=5*time.Second}}
 }
}

// Runtime shutdown revokes authorization, cancels outstanding requests and
// joins active workers before closing the shared database.
func(s *server)stopWebhooks(){
 reg:=s.environment
 if reg==nil{return}
 reg.mu.Lock()
 workers:=[]*webhookDelivery{}
 for _,b:=range reg.bots{
  b.mu.Lock()
  b.webhookClosed=true;b.webhookAllowed=""
  if b.webhook!=nil{b.webhook.cancel();workers=append(workers,b.webhook);b.webhook=nil}
  b.mu.Unlock()
 }
 reg.mu.Unlock()
 for _,run:=range workers{<-run.done}
}
