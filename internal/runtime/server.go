package runtime

import (
 "crypto/subtle"
 "embed"
 "encoding/json"
 "io"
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
}
type Chat struct {
 ID int64 `json:"id"`
 Type string `json:"type"`
 FirstName string `json:"first_name"`
}
type Message struct {
 ID int64 `json:"message_id"`
 From User `json:"from"`
 Chat Chat `json:"chat"`
 Date int64 `json:"date"`
 Text string `json:"text"`
}
type Update struct {
 ID int64 `json:"update_id"`
 Message Message `json:"message"`
}
type server struct {
 mu sync.Mutex
 token,key string
 bot,user User
 chat Chat
 messages []Message
 updates []Update
 nextMessage,nextUpdate int64
}

// New creates an isolated in-memory sandbox. Callers must bind it to loopback.
func New(token, controlKey string) http.Handler {
 id,_:=strconv.ParseInt(strings.SplitN(token,":",2)[0],10,64)
 return &server{token:token,key:controlKey,bot:User{ID:id,IsBot:true,FirstName:"Sandbox Bot",Username:"sandbox_fixture_bot"},user:User{ID:100001,FirstName:"Test User"},chat:Chat{ID:100001,Type:"private",FirstName:"Test User"},messages:[]Message{},updates:[]Update{}}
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
 origin:=r.Header.Get("Origin")
 if origin==""{return true}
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
  switch r.URL.Path {case "/studio/":name="index.html";typ="text/html; charset=utf-8";case "/studio/app.js":name="app.js";typ="text/javascript; charset=utf-8";case "/studio/style.css":name="style.css";typ="text/css; charset=utf-8";case "/studio/logo.svg":name="logo.svg";typ="image/svg+xml"}
  if name!=""{b,err:=assets.ReadFile("studio/"+name);if err!=nil{fail(w,500,"Studio asset unavailable");return};w.Header().Set("Content-Type",typ);_,_=w.Write(b);return}
 }
 if strings.HasPrefix(r.URL.Path,"/sandbox/v1/"){
  if !equal(r.Header.Get("Authorization"),"Bearer "+s.key)||s.key==""{fail(w,401,"Unauthorized");return}
  if r.URL.Path!="/sandbox/v1/messages"{fail(w,404,"Unknown control method");return}
  switch r.Method {
  case "GET":s.mu.Lock();m:=append([]Message{},s.messages...);s.mu.Unlock();send(w,200,m,"")
  case "POST":
   var p struct{Text string `json:"text"`}
   if !decode(w,r,&p)||!validText(p.Text){fail(w,400,"Bad Request: invalid text");return}
   s.mu.Lock()
   if len(s.messages)>=10000||len(s.updates)>=10000{s.mu.Unlock();fail(w,429,"Sandbox capacity reached");return}
   m:=s.addMessage(s.user,p.Text);s.nextUpdate++;s.updates=append(s.updates,Update{ID:s.nextUpdate,Message:m});s.mu.Unlock()
   send(w,200,m,"")
  default:fail(w,405,"Method not allowed")
  }
  return
 }
 if !strings.HasPrefix(r.URL.Path,"/bot"){fail(w,404,"Not Found");return}
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,"/bot"),"/")
 if len(parts)!=2{fail(w,404,"Not Found");return}
 if !equal(parts[0],s.token){fail(w,401,"Unauthorized");return}
 if r.Method!="POST"&&r.Method!="GET"{fail(w,405,"Method not allowed");return}
 switch parts[1] {
 case "getMe":send(w,200,s.bot,"")
 case "getUpdates":
  p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
  offset,ok:=intParam(p,"offset",0);limit,ok2:=intParam(p,"limit",100)
  if !ok||!ok2||offset<0||limit<1||limit>100{fail(w,400,"Bad Request: unsupported offset or limit");return}
  // The first slice is intentionally immediate polling; long-poll timeout is not implemented.
  if timeout,valid:=intParam(p,"timeout",0);!valid||timeout!=0{fail(w,400,"Bad Request: long polling not implemented");return}
  if _,exists:=p["allowed_updates"];exists{fail(w,400,"Bad Request: allowed_updates not implemented");return}
  s.mu.Lock();i:=0;for i<len(s.updates)&&s.updates[i].ID<offset{i++};s.updates=append([]Update{},s.updates[i:]...)
  n:=len(s.updates);if int64(n)>limit{n=int(limit)};u:=append([]Update{},s.updates[:n]...);s.mu.Unlock();send(w,200,u,"")
 case "sendMessage":
  p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
  for k:=range p{if k!="chat_id"&&k!="text"{fail(w,400,"Bad Request: unsupported sendMessage parameter");return}}
  id,ok:=intParam(p,"chat_id",0);text,ok2:=p["text"].(string)
  if !ok||id!=s.chat.ID||!ok2||!validText(text){fail(w,400,"Bad Request: invalid chat or text");return}
  s.mu.Lock();if len(s.messages)>=10000{s.mu.Unlock();fail(w,429,"Sandbox capacity reached");return};m:=s.addMessage(s.bot,text);s.mu.Unlock();send(w,200,m,"")
 default:fail(w,404,"Not Found: method not implemented")
 }
}
func (s *server)addMessage(from User,text string)Message{s.nextMessage++;m:=Message{ID:s.nextMessage,From:from,Chat:s.chat,Date:time.Now().Unix(),Text:text};s.messages=append(s.messages,m);return m}
func validText(s string)bool{return strings.TrimSpace(s)!=""&&utf8.RuneCountInString(s)<=4096}
func decode(w http.ResponseWriter,r *http.Request,out any)bool{
 r.Body=http.MaxBytesReader(w,r.Body,65536)
 d:=json.NewDecoder(r.Body);d.UseNumber()
 if d.Decode(out)!=nil{return false}
 return d.Decode(new(any))==io.EOF
}
func params(w http.ResponseWriter,r *http.Request)(map[string]any,error){
 p:=map[string]any{}
 if r.Method=="GET"||strings.HasPrefix(r.Header.Get("Content-Type"),"application/x-www-form-urlencoded"){
  r.Body=http.MaxBytesReader(w,r.Body,65536);if err:=r.ParseForm();err!=nil{return nil,err};for k,v:=range r.Form{if len(v)!=1{return nil,io.ErrUnexpectedEOF};p[k]=v[0]};return p,nil
 }
 if !decode(w,r,&p)||p==nil{return nil,io.ErrUnexpectedEOF};return p,nil
}
func intParam(p map[string]any,k string,def int64)(int64,bool){
 v,exists:=p[k];if !exists{return def,true}
 var str string;switch x:=v.(type){case string:str=x;case json.Number:str=x.String();default:return 0,false};i,err:=strconv.ParseInt(str,10,64);return i,err==nil
}
