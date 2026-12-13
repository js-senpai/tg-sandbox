// Package sandbox implements the deliberately limited, in-memory M0 contract.
package sandbox

import (
 "crypto/subtle"
 "encoding/json"
 "errors"
 "io"
 "mime"
 "net"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "sync"
 "unicode/utf8"
)

const (
 ChatID int64 = 100
 maxMessages = 1000
 maxBody = 64 << 10
 maxQuery = 8192
)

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
 MessageID int64 `json:"message_id"`
 From User `json:"from"`
 Chat Chat `json:"chat"`
 Date int64 `json:"date"`
 Text string `json:"text"`
}
type Update struct {
 UpdateID int64 `json:"update_id"`
 Message Message `json:"message"`
}

type Server struct {
 botToken string
 controlToken string
 mu sync.Mutex
 messages []Message
 updates []Update
 nextUpdate int64
}

// New creates an isolated environment. Only synthetic credentials are accepted.
func New(botToken, controlToken string) (*Server,error) {
 suffix:=strings.TrimPrefix(botToken,"1:tg_sandbox_")
 if suffix==botToken || len(suffix)<8 || len(suffix)>128 || strings.IndexFunc(suffix,func(r rune)bool{
  return !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='_'||r=='-')
 })>=0 || len(controlToken)<24 || len(controlToken)>256 || strings.ContainsAny(controlToken," \r\n\t") {
  return nil,errors.New("invalid synthetic credentials")
 }
 return &Server{botToken:botToken,controlToken:controlToken,messages:make([]Message,0),updates:make([]Update,0),nextUpdate:1},nil
}

func botUser() User {return User{ID:1,IsBot:true,FirstName:"Sandbox",Username:"tg_sandbox_fixture_bot"}}
func humanUser() User {return User{ID:ChatID,FirstName:"Synthetic user"}}
func equalSecret(a,b string)bool{return subtle.ConstantTimeCompare([]byte(a),[]byte(b))==1}
func loopbackHost(host string) bool {
 if h,_,err:=net.SplitHostPort(host);err==nil{host=h}
 if host=="localhost"{return true}
 ip:=net.ParseIP(strings.Trim(host,"[]"))
 return ip!=nil&&ip.IsLoopback()
}
func result(w http.ResponseWriter, value any) {write(w,200,map[string]any{"ok":true,"result":value})}
func failure(w http.ResponseWriter,code int,description string){write(w,code,map[string]any{"ok":false,"error_code":code,"description":description})}
func write(w http.ResponseWriter,code int,value any){
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.WriteHeader(code)
 _=json.NewEncoder(w).Encode(value)
}
func (s *Server) ServeHTTP(w http.ResponseWriter,r *http.Request){
 if !loopbackHost(r.Host)||r.Header.Get("Origin")!=""||r.Header.Get("Sec-Fetch-Site")!=""{
  failure(w,403,"Forbidden: local non-browser requests only");return
 }
 if r.Method!="GET"&&r.Method!="POST"{failure(w,405,"Method Not Allowed");return}
 if r.URL.Path=="/health"{
  if r.Method!="GET"{failure(w,405,"Method Not Allowed");return}
  if r.URL.RawQuery!=""||r.ContentLength!=0{failure(w,400,"Bad Request: unexpected parameters");return}
  result(w,map[string]any{"status":"ready","protocol_version":1,"stage":"m0"});return
 }
 if strings.HasPrefix(r.URL.Path,"/sandbox/v1/"){
  if !equalSecret(r.Header.Get("Authorization"),"Bearer "+s.controlToken){failure(w,401,"Unauthorized");return}
  s.control(w,r);return
 }
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,"/"),"/")
 if len(parts)!=2||!strings.HasPrefix(parts[0],"bot"){failure(w,404,"Not Found");return}
 if !equalSecret(strings.TrimPrefix(parts[0],"bot"),s.botToken){failure(w,401,"Unauthorized");return}
 switch parts[1]{
 case "getMe","getUpdates","sendMessage":
 default:failure(w,404,"Not Found: unsupported method");return
 }
 p,err:=parameters(w,r)
 if err!=nil{failure(w,400,"Bad Request: invalid parameters");return}
 switch parts[1]{
 case "getMe":
  if len(p)!=0{failure(w,400,"Bad Request: unsupported parameters");return}
  result(w,map[string]any{"id":1,"is_bot":true,"first_name":"Sandbox","username":"tg_sandbox_fixture_bot","can_join_groups":false,"can_read_all_group_messages":false,"supports_inline_queries":false});return
 case "getUpdates":s.getUpdates(w,p)
 case "sendMessage":
  if !only(p,"chat_id","text"){failure(w,400,"Bad Request: unsupported parameters");return}
  id,err:=integer(p,"chat_id",0)
  if err!=nil||id!=ChatID{failure(w,400,"Bad Request: chat not found");return}
  s.appendMessage(w,p,false)
 }
}
func (s *Server) control(w http.ResponseWriter,r *http.Request){
 switch r.URL.Path{
 case "/sandbox/v1/messages":
  if r.Method!="POST"{failure(w,405,"Method Not Allowed");return}
  p,err:=parameters(w,r)
  if err!=nil||!only(p,"text"){failure(w,400,"Bad Request: invalid parameters");return}
  s.appendMessage(w,p,true)
 case "/sandbox/v1/history":
  if r.Method!="GET"{failure(w,405,"Method Not Allowed");return}
  p,err:=parameters(w,r);if err!=nil||len(p)!=0{failure(w,400,"Bad Request: invalid parameters");return}
  s.mu.Lock();m:=append([]Message{},s.messages...);s.mu.Unlock()
  result(w,m)
 default:failure(w,404,"Not Found")
 }
}

type params map[string]json.RawMessage
func parameters(w http.ResponseWriter,r *http.Request)(params,error){
 p:=make(params)
 invalid:=errors.New("invalid parameters")
 merge:=func(values url.Values)error{
  for k,v:=range values{
   if k==""||len(v)!=1||p[k]!=nil{return invalid}
   raw,_:=json.Marshal(v[0]);p[k]=raw
  };return nil
 }
 if len(r.URL.RawQuery)>maxQuery{return nil,invalid}
 q,err:=url.ParseQuery(r.URL.RawQuery);if err!=nil||merge(q)!=nil{return nil,invalid}
 if r.Body==nil||r.Body==http.NoBody{return p,nil}
 body,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxBody))
 if err!=nil{return nil,invalid};if len(body)==0{return p,nil}
 if r.Method!="POST"{return nil,invalid}
 media,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil{return nil,invalid}
 switch media{
 case "application/json":
  d:=json.NewDecoder(strings.NewReader(string(body)))
  first,e:=d.Token();if e!=nil||first!=json.Delim('{'){return nil,invalid}
  for d.More(){
   key,e:=d.Token();if e!=nil{return nil,invalid}
   k,ok:=key.(string);if !ok||k==""||p[k]!=nil{return nil,invalid}
   var v json.RawMessage;if d.Decode(&v)!=nil{return nil,invalid};p[k]=v
  }
  end,e:=d.Token();if e!=nil||end!=json.Delim('}'){return nil,invalid}
  var extra any;if d.Decode(&extra)!=io.EOF{return nil,invalid}
 case "application/x-www-form-urlencoded":
  v,e:=url.ParseQuery(string(body));if e!=nil||merge(v)!=nil{return nil,invalid}
 default:return nil,invalid
 }
 return p,nil
}
func only(p params,keys ...string)bool{
 for k:=range p{found:=false;for _,key:=range keys{if k==key{found=true;break}};if !found{return false}}
 return true
}
func integer(p params,key string,defaultValue int64)(int64,error){
 raw,ok:=p[key];if !ok{return defaultValue,nil}
 v:=string(raw)
 if strings.HasPrefix(v,"\""){if err:=json.Unmarshal(raw,&v);err!=nil{return 0,err}}
 return strconv.ParseInt(v,10,64)
}
func textParameter(p params)(string,bool){
 var text string
 raw,ok:=p["text"]
 if !ok||json.Unmarshal(raw,&text)!=nil||text==""||!utf8.ValidString(text)||utf8.RuneCountInString(text)>4096{return "",false}
 return text,true
}
func (s *Server) appendMessage(w http.ResponseWriter,p params,incoming bool){
 text,ok:=textParameter(p);if !ok{failure(w,400,"Bad Request: text must contain 1–4096 characters");return}
 s.mu.Lock()
 if len(s.messages)>=maxMessages{s.mu.Unlock();failure(w,429,"Too Many Requests: fixture capacity reached");return}
 sender:=botUser();if incoming{sender=humanUser()}
 id:=int64(len(s.messages))+1
 // Fixed fixture epoch: clock injection and real Telegram timing are future work.
 m:=Message{MessageID:id,From:sender,Chat:Chat{ID:ChatID,Type:"private",FirstName:humanUser().FirstName},Date:1700000000+id,Text:text}
 s.messages=append(s.messages,m)
 if incoming{s.updates=append(s.updates,Update{UpdateID:s.nextUpdate,Message:m});s.nextUpdate++}
 s.mu.Unlock()
 result(w,m)
}
func (s *Server) getUpdates(w http.ResponseWriter,p params){
 if !only(p,"offset","limit","timeout","allowed_updates"){failure(w,400,"Bad Request: unsupported parameters");return}
 offset,e1:=integer(p,"offset",0);limit,e2:=integer(p,"limit",100);timeout,e3:=integer(p,"timeout",0)
 if e1!=nil||e2!=nil||e3!=nil||offset<0||limit<1||limit>100||timeout!=0{failure(w,400,"Bad Request: short polling requires nonnegative offset, limit 1–100 and timeout 0");return}
 if raw,ok:=p["allowed_updates"];ok{
  // Form/query encodes arrays as JSON strings.
  if strings.HasPrefix(string(raw),"\""){var v string;if json.Unmarshal(raw,&v)!=nil{failure(w,400,"Bad Request: invalid allowed_updates");return};raw=[]byte(v)}
  var types []string;if len(raw)==0||raw[0]!='['||json.Unmarshal(raw,&types)!=nil||len(types)>1||(len(types)==1&&types[0]!="message"){failure(w,400,"Bad Request: only message updates are implemented");return}
 }
 s.mu.Lock()
 i:=0;for i<len(s.updates)&&s.updates[i].UpdateID<offset{i++}
 if i>0{s.updates=append([]Update{},s.updates[i:]...)}
 n:=min(len(s.updates),int(limit));out:=append([]Update{},s.updates[:n]...)
 s.mu.Unlock()
 result(w,out)
}
