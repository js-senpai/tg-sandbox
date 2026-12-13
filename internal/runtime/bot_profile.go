package runtime

import (
 "net/http"
 "strings"
 "unicode/utf8"
)

// Profile overrides are separate from immutable bot registry identity.
const maxProfileOverrides=192

func profileLimit(field string)int{
 switch field{
 case "name":return 64
 case "description":return 512
 case "short_description":return 120
 default:return 0
 }
}
func validProfileText(field,value string)bool{
 limit:=profileLimit(field)
 return limit>0&&utf8.ValidString(value)&&utf8.RuneCountInString(value)<=limit
}
func validProfileOverrides(in map[string]string)bool{
 if len(in)>maxProfileOverrides{return false}
 for key,v:=range in{
  field,language,ok:=strings.Cut(key,":")
  if !ok||!validCommandLanguage(language)||v==""||!validProfileText(field,v){return false}
 }
 return true
}
func cloneProfileOverrides(in map[string]string)map[string]string{
 out:=make(map[string]string,len(in))
 for k,v:=range in{out[k]=v}
 return out
}
// Requires the partition mutex. Localized reads fall back to the default.
func(s *server)profileText(field,language string)string{
 if v,ok:=s.profileOverrides[field+":"+language];ok{return v}
 if v,ok:=s.profileOverrides[field+":"];ok{return v}
 if field=="name"{return s.bot.FirstName}
 return ""
}
func(s *server)effectiveBot(language string)User{
 b:=s.bot
 b.FirstName=s.profileText("name",language)
 return b
}
func(s *server)currentBot()User{
 s.mu.Lock();defer s.mu.Unlock()
 return s.effectiveBot("")
}
func(s *server)botProfileSettings(w http.ResponseWriter,r *http.Request,method string){
 var field string
 switch method{
 case "getMyName","setMyName":field="name"
 case "getMyDescription","setMyDescription":field="description"
 case "getMyShortDescription","setMyShortDescription":field="short_description"
 default:fail(w,404,"Not Found: method not implemented");return
 }
 setting:=strings.HasPrefix(method,"set")
 p,err:=params(w,r)
 if err!=nil{fail(w,400,"Bad Request: invalid parameters");return}
 for k:=range p{
  if k!="language_code"&&!(setting&&k==field){
   fail(w,400,"Bad Request: unsupported bot profile parameter");return
  }
 }
 language:=""
 if v,exists:=p["language_code"];exists{
  var ok bool
  language,ok=v.(string)
  if !ok||!validCommandLanguage(language){fail(w,400,"Bad Request: invalid language");return}
 }
 value:=""
 if v,exists:=p[field];exists{
  var ok bool
  value,ok=v.(string)
  if !ok||!validProfileText(field,value){fail(w,400,"Bad Request: invalid bot profile value");return}
 }
 s.mu.Lock();defer s.mu.Unlock()
 if !setting{send(w,200,map[string]string{field:s.profileText(field,language)},"");return}
 key:=field+":"+language
 if _,exists:=s.profileOverrides[key];!exists&&value!=""&&len(s.profileOverrides)>=maxProfileOverrides{
  fail(w,429,"Sandbox bot profile settings capacity reached");return
 }
 before:=s.checkpoint()
 if value==""{delete(s.profileOverrides,key)}else{s.profileOverrides[key]=value}
 if !s.commitState(w,before){return}
 send(w,200,true,"")
}
