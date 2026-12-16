package runtime

import (
 "net/http"
 "regexp"
 "sort"
 "unicode/utf8"
)

const maxCloudStorageKeys=1024
const maxCloudStorageBytes=1<<20
const maxCloudStorageBatch=128
var cloudStorageKey=regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func cloneMiniAppStorage(in map[int64]map[string]string)map[int64]map[string]string{
 out:=make(map[int64]map[string]string,len(in))
 for uid,items:=range in{
  m:=make(map[string]string,len(items));for k,v:=range items{m[k]=v};out[uid]=m
 }
 return out
}
func validCloudValue(v string)bool{return utf8.ValidString(v)&&utf8.RuneCountInString(v)<=4096}
func(s *server)validMiniAppStorage()bool{
 total:=0
 for uid,items:=range s.miniAppStorage{
  if _,ok:=s.accounts[uid];!ok||len(items)==0||len(items)>maxCloudStorageKeys{return false}
  for k,v:=range items{
   if !cloudStorageKey.MatchString(k)||!validCloudValue(v){return false}
   total+=len(k)+len(v)
   if total>maxCloudStorageBytes{return false}
  }
 }
 return true
}
func validCloudKeys(keys []string)bool{
 if len(keys)<1||len(keys)>maxCloudStorageBatch{return false}
 seen:=map[string]bool{}
 for _,k:=range keys{if !cloudStorageKey.MatchString(k)||seen[k]{return false};seen[k]=true}
 return true
}

func(s *server)controlMiniAppStorage(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{
  UserID int64 `json:"user_id"`
  URL string `json:"url"`
  Operation string `json:"operation"`
  Key *string `json:"key"`
  Value *string `json:"value"`
  Keys []string `json:"keys"`
 }
 if !strictJSON(w,r,&p)||p.UserID<=0{fail(w,400,"Bad Request: invalid CloudStorage request");return}
 valid:=false
 switch p.Operation{
 case "set":valid=p.Key!=nil&&p.Value!=nil&&p.Keys==nil&&cloudStorageKey.MatchString(*p.Key)&&validCloudValue(*p.Value)
 case "get","remove":valid=p.Key==nil&&p.Value==nil&&validCloudKeys(p.Keys)
 case "get_keys":valid=p.Key==nil&&p.Value==nil&&p.Keys==nil
 }
 if !valid{fail(w,400,"Bad Request: invalid CloudStorage operation");return}
 s.mu.Lock();defer s.mu.Unlock()
 if s.miniAppAllowed==""||s.miniAppAllowed!=p.URL{fail(w,403,"Forbidden: Mini App destination is not authorized");return}
 account,ok:=s.accounts[p.UserID]
 if !ok{fail(w,400,"Bad Request: virtual user not found");return}
 if account.Blocked{fail(w,403,"Forbidden: virtual user has blocked bot");return}
 items:=s.miniAppStorage[p.UserID]
 switch p.Operation{
 case "get":
  result:=make(map[string]string,len(p.Keys))
  for _,k:=range p.Keys{result[k]=items[k]}
  send(w,200,result,"");return
 case "get_keys":
  keys:=make([]string,0,len(items));for k:=range items{keys=append(keys,k)}
  sort.Strings(keys);send(w,200,keys,"");return
 case "set":
  previous,exists:=items[*p.Key]
  if exists&&previous==*p.Value{send(w,200,true,"");return}
  if !exists&&len(items)>=maxCloudStorageKeys{fail(w,429,"Sandbox CloudStorage key capacity reached");return}
  total:=len(*p.Key)+len(*p.Value)
  for _,m:=range s.miniAppStorage{for k,v:=range m{total+=len(k)+len(v)}}
  if exists{total-=len(*p.Key)+len(previous)}
  if total>maxCloudStorageBytes{fail(w,429,"Sandbox CloudStorage byte capacity reached");return}
  before:=s.checkpoint()
  if items==nil{items=map[string]string{};s.miniAppStorage[p.UserID]=items}
  items[*p.Key]=*p.Value
  if !s.commitState(w,before){return}
 case "remove":
  before:=s.checkpoint()
  for _,k:=range p.Keys{delete(items,k)}
  if len(items)==0{delete(s.miniAppStorage,p.UserID)}
  if !s.commitState(w,before){return}
 }
 send(w,200,true,"")
}
