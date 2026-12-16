package runtime

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"
)

func TestObjectParamBoundary(t *testing.T) {
 for _,raw:=range []string{`{"message_id":1,"message_id":2}`,`{"nested":{"text":"a","TEXT":"b"}}`,`{"text":"a","t\u0065xt":"b"}`,"{\"text\":\"\xff\"}",`{"message_id":1} {}`,`{"nested":`+strings.Repeat("[",33)+"0"+strings.Repeat("]",33)+"}",`{"text":"`+strings.Repeat("x",65536)+`"}`} {
  if _,ok:=objectParam(raw);ok { t.Errorf("accepted invalid object (%d bytes)",len(raw)) }
 }
 m,ok:=objectParam(`{"message_id":9007199254740991,"text":"valid"}`);if !ok||m["message_id"]!=json.Number("9007199254740991"){t.Fatal(m,ok)}
}

func TestSerializedBotAPIJSONBoundaries(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 form:=func(method string,fields url.Values)int{
  r:=httptest.NewRequest("POST",botPath+method,strings.NewReader(fields.Encode()))
  r.Header.Set("Content-Type","application/x-www-form-urlencoded")
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w.Code
 }
 for _,raw:=range []string{`{"inline_keyboard":[[{"text":"OK","callback_data":"first","callback_data":"second"}]]}`,`{"inline_keyboard":[[{"text":"OK","callback_data":"first","callback_d\u0061ta":"second"}]]}`,`{"keyboard":[[{"text":"first","text":"second"}]]}`} {
  if code:=form("sendMessage",url.Values{"chat_id":{"100001"},"text":{"fixture"},"reply_markup":{raw}});code!=400{t.Errorf("ambiguous markup accepted: %d",code)}
 }
 if code:=form("setMyCommands",url.Values{"commands":{`[{"command":"start","description":"first","description":"second"}]`}});code!=400{t.Errorf("ambiguous commands accepted: %d",code)}
 if code:=form("setMyCommands",url.Values{"commands":{`[]`},"scope":{`{"type":"default","type":"all_private_chats"}`}});code!=400{t.Errorf("ambiguous scope accepted: %d",code)}
 if code:=form("sendMessage",url.Values{"chat_id":{"100001"},"text":{"fixture"},"reply_parameters":{`{"message_id":1,"message_id":2,"allow_sending_without_reply":true}`}});code!=400{t.Errorf("ambiguous reply accepted: %d",code)}
 if len(h.messages)!=0||len(h.commandLists)!=0{t.Fatal("rejected form mutated state")}
 if code:=form("setMyCommands",url.Values{"commands":{`[{"command":"start","description":"Start"}]`}});code!=200{t.Fatal(code)}
 expectCommandList(t,h,botPath,`{}`,"start")
 if code:=form("sendMessage",url.Values{"chat_id":{"100001"},"text":{"valid"},"reply_markup":{`{"inline_keyboard":[[{"text":"OK","callback_data":"ok"}]]}`}});code!=200{t.Fatal(code)}
 if len(h.messages)!=1{t.Fatal("valid form was not stored")}
 if code,_:=call(t,h,http.MethodGet,botPath+"setMyCommands?"+url.Values{"commands":{`[{"command":"help","command":"other","description":"Help"}]`}}.Encode(),"","");code!=400{t.Fatal("ambiguous query",code)}
 expectCommandList(t,h,botPath,`{}`,"start")
}

func TestMultipartSerializedJSONBoundary(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 files:=map[string][]byte{"a":[]byte("a"),"b":[]byte("b")}
 fields:=map[string]string{"chat_id":"100001","media":`[{"type":"document","media":"attach://a","caption":"first","caption":"second"},{"type":"document","media":"attach://b"}]`}
 if code,_:=mediaMultipart(t,h,botPath+"sendMediaGroup",fields,files);code!=400{t.Errorf("ambiguous multipart media accepted: %d",code)}
 if len(h.messages)!=0||len(h.documents)!=0||h.nextMessage!=0{t.Fatal("rejected multipart mutated state")}
 fields["media"]=`[{"type":"document","media":"attach://a","caption":"valid"},{"type":"document","media":"attach://b"}]`
 if code,_:=mediaMultipart(t,h,botPath+"sendMediaGroup",fields,files);code!=200{t.Fatal(code)}
 if len(h.messages)!=2||len(h.documents)!=2{t.Fatal("valid album not stored")}
}

func TestURLFormUTF8Boundary(t *testing.T){
 for _,tc:=range []struct{name,query,body string;valid bool}{
  {"invalid query value","text=%FF","",false},
  {"invalid query key","%FF=ok","",false},
  {"invalid form value","","text=%C0%AF",false},
  {"invalid form key","","%ED%A0%80=ok",false},
  {"invalid query with valid form","text=%FF","chat_id=100001",false},
  {"duplicate across query and form","text=a","text=b",false},
  {"valid unicode query","text=%E2%82%AC+%F0%9F%98%80","",true},
  {"valid unicode form","","text=%D0%9F%D1%80%D0%B8%D0%B2%D1%96%D1%82",true},
  {"literal replacement character","","text=%EF%BF%BD",true},
 }{
  t.Run(tc.name,func(t *testing.T){
   method:=http.MethodGet;if tc.body!=""{method=http.MethodPost}
   r:=httptest.NewRequest(method,"/bot123456:local_test/sendMessage?"+tc.query,strings.NewReader(tc.body))
   if method==http.MethodPost{r.Header.Set("Content-Type","application/x-www-form-urlencoded")}
   got,err:=params(httptest.NewRecorder(),r)
   if (err==nil)!=tc.valid{t.Fatalf("valid=%v, err=%v",tc.valid,err)}
   if !tc.valid&&got!=nil{t.Fatal("invalid input returned parameters")}
   if tc.valid&&got["text"]==nil{t.Fatal("valid text not preserved")}
  })
 }
}

func TestURLFormUTF8RejectsBeforeMutation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 for _,tc:=range []struct{method,path,body string}{
  {http.MethodGet,botPath+"sendMessage?chat_id=100001&text=%FF",""},
  {http.MethodPost,botPath+"sendMessage","chat_id=100001&text=%C0%AF"},
  {http.MethodPost,botPath+"sendMessage?text=%ED%A0%80","chat_id=100001"},
 }{
  r:=httptest.NewRequest(tc.method,tc.path,strings.NewReader(tc.body))
  if tc.method==http.MethodPost{r.Header.Set("Content-Type","application/x-www-form-urlencoded")}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=400{t.Errorf("invalid UTF-8 accepted: %d",w.Code)}
 }
 if len(h.messages)!=0||len(h.updates)!=0||h.nextMessage!=0||h.nextUpdate!=0{t.Fatal("rejected text mutated state")}
 for _,value:=range []string{"Привіт 😀","\uFFFD"}{
  r:=httptest.NewRequest(http.MethodPost,botPath+"sendMessage",strings.NewReader(url.Values{"chat_id":{"100001"},"text":{value}}.Encode()))
  r.Header.Set("Content-Type","application/x-www-form-urlencoded")
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=200{t.Fatalf("valid Unicode rejected: %d",w.Code)}
  if len(h.messages)==0||h.messages[len(h.messages)-1].Text!=value{t.Fatal("Unicode text changed")}
 }
}
