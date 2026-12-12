package runtime

import (
 "encoding/json"
 "io"
 "net/http"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "unicode/utf8"
)

const defaultUserID int64 = 100001
const maxAccounts = 1000

// Account is a sandbox control-plane object, not a Telegram wire type.
type Account struct {
 User User `json:"user"`
 Started bool `json:"started"`
 Blocked bool `json:"blocked"`
}
func (a Account)chat()Chat{return Chat{ID:a.User.ID,Type:"private",FirstName:a.User.FirstName,Username:a.User.Username}}
func defaultAccounts()map[int64]Account{return map[int64]Account{defaultUserID:{User:User{ID:defaultUserID,FirstName:"Test User"},Started:true}}}
func cloneAccounts(in map[int64]Account)map[int64]Account{out:=make(map[int64]Account,len(in));for id,a:=range in{out[id]=a};return out}
func validAccounts(in map[int64]Account,next int64)bool{
 if len(in)<1||len(in)>maxAccounts||next<defaultUserID||next>=defaultUserID+maxAccounts{return false}
 if _,ok:=in[defaultUserID];!ok{return false}
 for id,a:=range in{if id<defaultUserID||id>next||a.User.ID!=id||a.User.IsBot||!validName(a.User.FirstName){return false}}
 return true
}
var usernameRE=regexp.MustCompile(`^[A-Za-z0-9_]{5,32}$`)
var languageRE=regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)
func validName(v string)bool{return strings.TrimSpace(v)!=""&&utf8.ValidString(v)&&utf8.RuneCountInString(v)<=64}
func strictJSON(w http.ResponseWriter,r *http.Request,out any)bool{
 r.Body=http.MaxBytesReader(w,r.Body,65536)
 d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
 return d.Decode(out)==nil&&d.Decode(new(any))==io.EOF
}
func(s *server)controlUsers(w http.ResponseWriter,r *http.Request){
 if r.URL.Path=="/sandbox/v1/users"{
  switch r.Method{
  case "GET":
   s.mu.Lock()
   list:=make([]Account,0,len(s.accounts));for _,a:=range s.accounts{list=append(list,a)}
   s.mu.Unlock();sort.Slice(list,func(i,j int)bool{return list[i].User.ID<list[j].User.ID});send(w,200,list,"")
  case "POST":
   var p struct{FirstName string `json:"first_name"`;Username string `json:"username"`;LanguageCode string `json:"language_code"`;IsPremium bool `json:"is_premium"`}
   if !strictJSON(w,r,&p)||!validName(p.FirstName)||(p.Username!=""&&!usernameRE.MatchString(p.Username))||(p.LanguageCode!=""&&!languageRE.MatchString(p.LanguageCode)){fail(w,400,"Bad Request: invalid virtual user profile");return}
   s.mu.Lock()
   if len(s.accounts)>=maxAccounts||s.nextUser>=defaultUserID+maxAccounts-1{s.mu.Unlock();fail(w,429,"Sandbox account capacity reached");return}
   for _,a:=range s.accounts{if p.Username!=""&&strings.EqualFold(a.User.Username,p.Username){s.mu.Unlock();fail(w,400,"Bad Request: username already exists");return}}
   before:=s.checkpoint();s.nextUser++
   account:=Account{User:User{ID:s.nextUser,FirstName:p.FirstName,Username:p.Username,LanguageCode:p.LanguageCode,IsPremium:p.IsPremium}}
   s.accounts[s.nextUser]=account
   if !s.commitState(w,before){s.mu.Unlock();return};s.mu.Unlock();send(w,200,account,"")
  default:fail(w,405,"Method not allowed")
  }
  return
 }
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,"/sandbox/v1/users/"),"/")
 if len(parts)!=2||parts[1]!="settings"{fail(w,404,"Unknown control method");return}
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 id,err:=strconv.ParseInt(parts[0],10,64);if err!=nil{fail(w,400,"Bad Request: invalid user ID");return}
 var p struct{Blocked *bool `json:"blocked"`;IsPremium *bool `json:"is_premium"`}
 if !strictJSON(w,r,&p)||(p.Blocked==nil&&p.IsPremium==nil){fail(w,400,"Bad Request: invalid account settings");return}
 s.mu.Lock()
 account,exists:=s.accounts[id];if !exists{s.mu.Unlock();fail(w,400,"Bad Request: user not found");return}
 before:=s.checkpoint()
 if p.Blocked!=nil{account.Blocked=*p.Blocked};if p.IsPremium!=nil{account.User.IsPremium=*p.IsPremium}
 s.accounts[id]=account
 if !s.commitState(w,before){s.mu.Unlock();return};s.mu.Unlock();send(w,200,account,"")
}
func(s *server)controlHistory(w http.ResponseWriter,r *http.Request){
 q:=r.URL.Query();var id int64
 if values,exists:=q["chat_id"];exists{
  if len(values)!=1{fail(w,400,"Bad Request: invalid chat ID");return}
  var err error;id,err=strconv.ParseInt(values[0],10,64);if err!=nil||id<1{fail(w,400,"Bad Request: invalid chat ID");return}
 }
 s.mu.Lock()
 if id!=0{if _,exists:=s.accounts[id];!exists{s.mu.Unlock();fail(w,400,"Bad Request: chat not found");return}}
 messages:=[]Message{}
 for _,m:=range s.messages{if id==0||m.Chat.ID==id{messages=append(messages,m)}}
 s.mu.Unlock();send(w,200,messages,"")
}
