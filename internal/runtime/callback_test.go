package runtime

import "testing"

const clickPath = "/sandbox/v1/callbacks"

func TestInlineCallbackRoundtrip(t *testing.T) {
 h:=New("123456:local_test",controlKey)
 code,res:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"Choose","reply_markup":{"inline_keyboard":[[{"text":"Confirm","callback_data":"confirm"}]]}}`,"")
 if code!=200 {t.Fatal(code,res)}
 m:=res["result"].(map[string]any)
 if m["reply_markup"]==nil {t.Fatal(m)}
 code,res=call(t,h,"POST",clickPath,`{"message_id":1,"row":0,"column":0}`,controlKey)
 if code!=200{t.Fatal(code,res)}
 id:=res["result"].(map[string]any)["id"].(string)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates:=res["result"].([]any)
 if len(updates)!=1{t.Fatal(res)}
 u:=updates[0].(map[string]any)
 if _,exists:=u["message"];exists{t.Fatal(u)}
 cb:=u["callback_query"].(map[string]any)
 if cb["id"]!=id||cb["data"]!="confirm"||cb["from"].(map[string]any)["id"]!=float64(100001)||cb["message"].(map[string]any)["message_id"]!=float64(1){t.Fatal(cb)}
 code,res=call(t,h,"POST",botPath+"answerCallbackQuery",`{"callback_query_id":"`+id+`","text":"Confirmed","show_alert":true}`,"")
 if code!=200||res["result"]!=true{t.Fatal(code,res)}
 _,res=call(t,h,"GET",clickPath,"",controlKey)
 event:=res["result"].([]any)[0].(map[string]any)
 if event["answered"]!=true||event["text"]!="Confirmed"||event["show_alert"]!=true{t.Fatal(event)}
 _,res=call(t,h,"POST",botPath+"getUpdates",`{"offset":2}`,"")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
}
func TestCallbackValidationAndFilter(t *testing.T){
 h:=New("123456:local_test",controlKey)
 for _,body:=range []string{
  `{"chat_id":100001,"text":"X","reply_markup":{"inline_keyboard":[[{"text":"A","url":"https://example.com"}]]}}`,
  `{"chat_id":100001,"text":"X","reply_markup":{"inline_keyboard":[[{"text":"A","callback_data":""}]]}}`,
  `{"chat_id":100001,"text":"X","reply_markup":{"inline_keyboard":[[{"text":"A","callback_data":"1234567890123456789012345678901234567890123456789012345678901234567"}]]}}`,
  `{"chat_id":100001,"text":"X","reply_markup":{"inline_keyboard":[[]]}}`,
 }{if code,_:=call(t,h,"POST",botPath+"sendMessage",body,"");code!=400{t.Fatal(code,body)}}
 code,res:=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"Choose","reply_markup":{"inline_keyboard":[[{"text":"OK","callback_data":"ok"}]]}}`,"")
 if code!=200{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",clickPath,`{"message_id":1,"row":0,"column":0}`,"");code!=401{t.Fatal(code)}
 for _,body:=range []string{`{"message_id":99,"row":0,"column":0}`,`{"message_id":1,"row":1,"column":0}`,`{"message_id":1,"column":0}`}{if code,_:=call(t,h,"POST",clickPath,body,controlKey);code!=400{t.Fatal(code,body)}}
 if code,_:=call(t,h,"POST",botPath+"answerCallbackQuery",`{"callback_query_id":"missing"}`,"");code!=400{t.Fatal(code)}
 call(t,h,"POST",botPath+"getUpdates",`{"allowed_updates":["message"]}`,"")
 code,res=call(t,h,"POST",clickPath,`{"message_id":1,"row":0,"column":0}`,controlKey)
 if code!=200{t.Fatal(code,res)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 call(t,h,"POST",botPath+"getUpdates",`{"allowed_updates":["callback_query"]}`,"")
 call(t,h,"POST",controlPath,`{"text":"filtered"}`,controlKey)
 call(t,h,"POST",clickPath,`{"message_id":1,"row":0,"column":0}`,controlKey)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["callback_query"]==nil{t.Fatal(res)}
}
