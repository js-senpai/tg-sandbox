package runtime

import (
 "crypto/hmac"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "net/url"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "time"
)

var miniAppStartParam=regexp.MustCompile(`^[A-Za-z0-9_-]{0,512}$`)

// Only the bot-scoped synthetic identity is projected into WebAppUser.
// No account state, signing credentials or real Telegram signature leaves
// this endpoint. A launch fixture is read-only and creates no session.
type miniAppUser struct {
 ID int64 `json:"id"`
 FirstName string `json:"first_name"`
 Username string `json:"username,omitempty"`
 LanguageCode string `json:"language_code,omitempty"`
 IsPremium bool `json:"is_premium,omitempty"`
}

func signMiniAppData(token string,values url.Values)string{
 keys:=make([]string,0,len(values))
 for key:=range values{keys=append(keys,key)}
 sort.Strings(keys)
 pairs:=make([]string,0,len(keys))
 for _,key:=range keys{pairs=append(pairs,key+"="+values.Get(key))}
 secret:=hmac.New(sha256.New,[]byte("WebAppData"))
 _,_=secret.Write([]byte(token))
 signature:=hmac.New(sha256.New,secret.Sum(nil))
 _,_=signature.Write([]byte(strings.Join(pairs,"\n")))
 return hex.EncodeToString(signature.Sum(nil))
}

type miniAppContext struct {
 UserID int64 `json:"user_id"`
 AuthDate *int64 `json:"auth_date"`
 StartParam string `json:"start_param"`
}
func(p miniAppContext)timestamp()(int64,bool){
 date:=time.Now().Unix()
 if p.AuthDate!=nil{date=*p.AuthDate}
 return date,p.UserID>0&&miniAppStartParam.MatchString(p.StartParam)&&date>=1&&date<=253402300799
}

// Caller holds the partition mutex. Signing and authorization use one
// coherent state snapshot; no secret is returned to a browser.
func(s *server)buildMiniAppData(p miniAppContext,date int64)(string,bool){
 account,exists:=s.accounts[p.UserID]
 if !exists{return "",false}
 u:=account.User
 userJSON,err:=json.Marshal(miniAppUser{ID:u.ID,FirstName:u.FirstName,Username:u.Username,LanguageCode:u.LanguageCode,IsPremium:u.IsPremium})
 if err!=nil{return "",false}
 values:=url.Values{"auth_date":{strconv.FormatInt(date,10)},"user":{string(userJSON)}}
 if p.StartParam!=""{values.Set("start_param",p.StartParam)}
 values.Set("hash",signMiniAppData(s.token,values))
 return values.Encode(),true
}

func(s *server)miniAppInitData(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p miniAppContext
 if !strictJSON(w,r,&p){fail(w,400,"Bad Request: invalid Mini App launch context");return}
 date,ok:=p.timestamp()
 if !ok{fail(w,400,"Bad Request: invalid Mini App launch context");return}
 s.mu.Lock();defer s.mu.Unlock()
 data,ok:=s.buildMiniAppData(p,date)
 if !ok{fail(w,400,"Bad Request: virtual user not found");return}
 send(w,200,map[string]string{"init_data":data},"")
}
