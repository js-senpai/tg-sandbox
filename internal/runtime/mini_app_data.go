package runtime

import (
 "net/http"
 "unicode/utf8"
)

type WebAppData struct {
 Data string `json:"data"`
 ButtonText string `json:"button_text"`
}

// Trusted control-plane fixture for a keyboard Web App service message.
// This is not a launch session credential or a production client endpoint.
func(s *server)miniAppData(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{
  UserID int64 `json:"user_id"`
  URL string `json:"url"`
  Data string `json:"data"`
  ButtonText string `json:"button_text"`
 }
 if !strictJSON(w,r,&p)||p.UserID<=0||p.Data==""||len(p.Data)>4096||!utf8.ValidString(p.Data)||!validName(p.ButtonText){fail(w,400,"Bad Request: invalid Web App data fixture");return}
 s.mu.Lock();defer s.mu.Unlock()
 if s.miniAppAllowed==""||p.URL!=s.miniAppAllowed{fail(w,403,"Forbidden: Mini App destination is not authorized");return}
 account,exists:=s.accounts[p.UserID]
 if !exists{fail(w,400,"Bad Request: virtual user not found");return}
 if account.Blocked{fail(w,403,"Forbidden: virtual user has blocked bot");return}
 if len(s.messages)>=10000||s.messageUpdates&&len(s.updates)>=10000{fail(w,429,"Sandbox capacity reached");return}
 before:=s.checkpoint()
 account.Started=true;s.accounts[p.UserID]=account
 m:=s.addMessage(account.User,account.chat(),"")
 m.WebAppData=&WebAppData{Data:p.Data,ButtonText:p.ButtonText}
 s.messages[len(s.messages)-1]=m
 if s.messageUpdates{s.enqueue(Update{Message:&m})}
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
