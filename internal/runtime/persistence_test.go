package runtime

import (
 "path/filepath"
 "testing"
)

func TestPersistentRestart(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"sandbox.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey)
 if err!=nil{t.Fatal(err)}
 code,res:=call(t,h,"POST",controlPath,`{"text":"/start"}`,controlKey)
 if code!=200{t.Fatal(code,res)}
 code,res=call(t,h,"POST",botPath+"sendMessage",`{"chat_id":100001,"text":"Choose","reply_markup":{"inline_keyboard":[[{"text":"OK","callback_data":"ok"}]]}}`,"")
 if code!=200{t.Fatal(code,res)}
 code,res=call(t,h,"POST",clickPath,`{"message_id":2,"row":0,"column":0}`,controlKey)
 if code!=200{t.Fatal(code,res)}
 id:=res["result"].(map[string]any)["id"].(string)
 if code,_=call(t,h,"POST",botPath+"answerCallbackQuery",`{"callback_query_id":"`+id+`","text":"Done"}`,"");code!=200{t.Fatal(code)}
 call(t,h,"POST",botPath+"getUpdates",`{"offset":2,"allowed_updates":["callback_query"]}`,"")
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,res=call(t,h,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=2{t.Fatal(res)}
 _,res=call(t,h,"GET",clickPath,"",controlKey)
 if res["result"].([]any)[0].(map[string]any)["text"]!="Done"{t.Fatal(res)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 u:=res["result"].([]any);if len(u)!=1||u[0].(map[string]any)["update_id"]!=float64(2){t.Fatal(res)}
 call(t,h,"POST",botPath+"getUpdates",`{"offset":3}`,"")
 code,res=call(t,h,"POST",controlPath,`{"text":"filtered"}`,controlKey)
 if code!=200||res["result"].(map[string]any)["message_id"]!=float64(3){t.Fatal(code,res)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=0{t.Fatal(res)}
 code,res=call(t,h,"POST",clickPath,`{"message_id":2,"row":0,"column":0}`,controlKey)
 if code!=200||res["result"].(map[string]any)["id"]==id{t.Fatal(code,res)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if res["result"].([]any)[0].(map[string]any)["update_id"]!=float64(3){t.Fatal(res)}
}

func TestPersistentWriteConflict(t *testing.T){
 path:=filepath.Join(t.TempDir(),"sandbox.sqlite")
 a,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer a.Close()
 b,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer b.Close()
 if code,_:=call(t,a,"POST",controlPath,`{"text":"first"}`,controlKey);code!=200{t.Fatal(code)}
 if code,_:=call(t,b,"POST",controlPath,`{"text":"stale"}`,controlKey);code!=503{t.Fatal(code)}
 _,res:=call(t,b,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=0{t.Fatal("failed mutation leaked",res)}
 c,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer c.Close()
 _,res=call(t,c,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["text"]!="first"{t.Fatal(res)}
}

func TestPersistentStorageFailureRollsBack(t *testing.T){
 h,err:=Open(filepath.Join(t.TempDir(),"sandbox.sqlite"),"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 if code,_:=call(t,h,"POST",controlPath,`{"text":"not saved"}`,controlKey);code!=503{t.Fatal(code)}
 _,res:=call(t,h,"GET",controlPath,"",controlKey)
 if len(res["result"].([]any))!=0{t.Fatal(res)}
}
