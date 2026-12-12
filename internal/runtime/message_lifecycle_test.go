package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
 "time"
)

func TestReplyEditDelete(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 call(t,h,"POST",controlPath,`{"text":"question"}`,controlKey)
 code,res:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"answer","reply_parameters":{"message_id":1},"reply_markup":{"inline_keyboard":[[{"text":"Old","callback_data":"old"}]]}}`,"")
 if code!=200{t.Fatal(code,res)}
 m:=res["result"].(map[string]any)
 if m["reply_to_message"].(map[string]any)["text"]!="question"{t.Fatal(m)}
 code,res=call(t,h,"POST",botPath+"editMessageText",`{"chat_id":100001,"message_id":2,"text":"updated","reply_markup":{"inline_keyboard":[[{"text":"New","callback_data":"new"}]]}}`,"")
 if code!=200{t.Fatal(code,res)}
 m=res["result"].(map[string]any)
 if m["text"]!="updated"||m["edit_date"]==nil||m["message_id"]!=float64(2){t.Fatal(m)}
 code,res=call(t,h,"POST",clickPath,`{"message_id":2,"row":0,"column":0}`,controlKey)
 if code!=200||res["result"].(map[string]any)["data"]!="new"{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",botPath+"editMessageReplyMarkup",`{"chat_id":100001,"message_id":2}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",clickPath,`{"message_id":2,"row":0,"column":0}`,controlKey);code!=400{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"editMessageText",`{"chat_id":100001,"message_id":1,"text":"forbidden"}`,"");code!=400{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"deleteMessage",`{"chat_id":100001,"message_id":2}`,"");code!=200{t.Fatal(code)}
 _,res=call(t,h,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=1{t.Fatal(res)}
 if code,_:=call(t,h,"POST",botPath+"deleteMessage",`{"chat_id":100001,"message_id":2}`,"");code!=400{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"missing","reply_parameters":{"message_id":2}}`,"");code!=400{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"fallback","reply_parameters":{"message_id":2,"allow_sending_without_reply":true}}`,"");code!=200{t.Fatal(code)}
 h.mu.Lock();h.messages[0].Date=time.Now().Add(-49*time.Hour).Unix();h.mu.Unlock()
 if code,_:=call(t,h,"POST",botPath+"deleteMessage",`{"chat_id":100001,"message_id":1}`,"");code!=400{t.Fatal(code)}
}
func TestReplyKeyboardRestart(t *testing.T){
 path:=filepath.Join(t.TempDir(),"state.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 code,res:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"Choose","reply_markup":{"keyboard":[[{"text":"Yes"},{"text":"No"}]],"one_time_keyboard":true,"resize_keyboard":true}}`,"")
 if code!=200{t.Fatal(code,res)}
 if _,exists:=res["result"].(map[string]any)["reply_markup"];exists{t.Fatal("reply keyboard must not appear as inline markup")}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,res=call(t,h,"GET","/sandbox/v1/keyboards?chat_id=100001","",controlKey)
 if res["result"]==nil{t.Fatal(res)}
 code,res=call(t,h,"POST","/sandbox/v1/keyboards",`{"chat_id":100001,"row":0,"column":1}`,controlKey)
 if code!=200||res["result"].(map[string]any)["text"]!="No"{t.Fatal(code,res)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["message"].(map[string]any)["text"]!="No"{t.Fatal(res)}
 _,res=call(t,h,"GET","/sandbox/v1/keyboards?chat_id=100001","",controlKey)
 if res["result"]==nil||res["result"].(map[string]any)["hidden"]!=true{t.Fatal(res)}
 if code,_:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"done","reply_markup":{"remove_keyboard":true}}`,"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST","/sandbox/v1/keyboards",`{"chat_id":100001,"row":0,"column":0}`,controlKey);code!=400{t.Fatal(code)}
}
func TestCrossChatAndEditRollback(t *testing.T){
 h,err:=Open(filepath.Join(t.TempDir(),"state.sqlite"),"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 id:=createAccount(t,h,"Alice")
 call(t,h,"POST",controlPath,fmt.Sprintf(`{"user_id":%d,"text":"hello"}`,id),controlKey)
 if code,_:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"wrong","reply_parameters":{"message_id":1}}`,"");code!=400{t.Fatal(code)}
 call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"original"}`,"")
 if err=h.Close();err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST",botPath+"editMessageText",`{"chat_id":100001,"message_id":2,"text":"not saved"}`,"");code!=503{t.Fatal(code)}
 _,res:=call(t,h,"GET",controlPath,"",controlKey)
 if res["result"].([]any)[1].(map[string]any)["text"]!="original"{t.Fatal(res)}
}
