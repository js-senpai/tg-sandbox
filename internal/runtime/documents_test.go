package runtime

import (
 "bytes"
 "encoding/json"
 "fmt"
 "mime/multipart"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "testing"
)

func uploadDocument(t *testing.T,h http.Handler,route,name string,data []byte,fields map[string]string)(int,map[string]any){
 t.Helper()
 var body bytes.Buffer
 form:=multipart.NewWriter(&body)
 for k,v:=range fields{if err:=form.WriteField(k,v);err!=nil{t.Fatal(err)}}
 part,err:=form.CreateFormFile("document",name);if err!=nil{t.Fatal(err)}
 if _,err=part.Write(data);err!=nil{t.Fatal(err)}
 if err=form.Close();err!=nil{t.Fatal(err)}
 req:=httptest.NewRequest("POST",route,&body);req.Header.Set("Content-Type",form.FormDataContentType())
 if route=="/sandbox/v1/documents"{req.Header.Set("Authorization","Bearer "+controlKey)}
 w:=httptest.NewRecorder();h.ServeHTTP(w,req)
 var result map[string]any
 if err=json.Unmarshal(w.Body.Bytes(),&result);err!=nil{t.Fatal(err,w.Body.String())}
 return w.Code,result
}
func TestDocumentRoundtripAndScope(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 data:=[]byte("synthetic fixture")
 code,res:=uploadDocument(t,h,botPath+"sendDocument","sample.txt",data,map[string]string{"chat_id":"100001","caption":"A document"})
 if code!=200{t.Fatal(code,res)}
 msg:=res["result"].(map[string]any);doc:=msg["document"].(map[string]any)
 if msg["caption"]!="A document"||msg["text"]!=nil||doc["file_name"]!="sample.txt"||doc["file_size"]!=float64(len(data)){t.Fatal(msg)}
 id:=doc["file_id"].(string);unique:=doc["file_unique_id"].(string)
 code,res=call(t,h,"POST",botPath+"getFile",fmt.Sprintf(`{"file_id":%q}`,id),"")
 if code!=200{t.Fatal(code,res)}
 file:=res["result"].(map[string]any)
 route:="/file/bot123456:local_test/"+file["file_path"].(string)
 w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",route,nil))
 if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data)||w.Header().Get("Content-Type")!="application/octet-stream"{t.Fatal(w.Code,w.Body.String(),w.Header())}
 if code,_:=call(t,h,"POST",botPath+"sendDocument",fmt.Sprintf(`{"chat_id":100001,"document":%q}`,id),"");code!=200{t.Fatal(code)}
 _,token:=addBot(t,h,"Other","other_file_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/getFile",fmt.Sprintf(`{"file_id":%q}`,id),"");code!=400{t.Fatal(code)}
 code,res=uploadDocument(t,h,"/bot"+token+"/sendDocument","sample.txt",data,map[string]string{"chat_id":"100001"})
 if code!=200{t.Fatal(code,res)}
 other:=res["result"].(map[string]any)["document"].(map[string]any)
 if other["file_id"]==id||other["file_unique_id"]!=unique{t.Fatal(other)}
 for _,bad:=range []string{"https://example.com/file.pdf","file:///etc/passwd","../../secret",unique}{
  if code,_:=call(t,h,"POST",botPath+"sendDocument",fmt.Sprintf(`{"chat_id":100001,"document":%q}`,bad),"");code!=400{t.Fatal(bad,code)}
 }
 if code,_:=call(t,h,"GET","/file/bot123456:wrong/"+file["file_path"].(string),"","");code!=401{t.Fatal(code)}
 if code,_:=call(t,h,"GET","/file/bot123456:local_test/../secret","","");code!=404{t.Fatal(code)}
}
func TestDocumentPersistenceAndIncoming(t *testing.T){
 path:=filepath.Join(t.TempDir(),"files.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 user:=createAccount(t,h,"Uploader")
 fields:=map[string]string{"user_id":fmt.Sprint(user),"caption":"Incoming"}
 code,res:=uploadDocument(t,h,"/sandbox/v1/documents","input.txt",[]byte("incoming"),fields)
 if code!=200{t.Fatal(code,res)}
 id:=res["result"].(map[string]any)["document"].(map[string]any)["file_id"].(string)
 if !h.accounts[user].Started{t.Fatal("first contact not recorded")}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["message"].(map[string]any)["document"].(map[string]any)["file_id"]!=id{t.Fatal(res)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:new_token",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 code,res=call(t,h,"POST","/bot123456:new_token/getFile",fmt.Sprintf(`{"file_id":%q}`,id),"")
 if code!=200{t.Fatal(code,res)}
 route:="/file/bot123456:new_token/"+res["result"].(map[string]any)["file_path"].(string)
 w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",route,nil))
 if w.Code!=200||w.Body.String()!="incoming"{t.Fatal(w.Code,w.Body.String())}
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_document BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 if code,_:=uploadDocument(t,h,"/sandbox/v1/documents","rollback.txt",[]byte("rollback"),fields);code!=503{t.Fatal(code)}
 if len(h.messages)!=1||len(h.updates)!=1{t.Fatal("failed upload mutated history")}
}
func TestDocumentUploadValidation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 for _,name:=range []string{"../bad.txt","a\\bad.txt",".",".."}{
  if code,_:=uploadDocument(t,h,botPath+"sendDocument",name,[]byte("x"),map[string]string{"chat_id":"100001"});code!=400{t.Fatal(name,code)}
 }
 if code,_:=uploadDocument(t,h,botPath+"sendDocument","large.txt",make([]byte,1048577),map[string]string{"chat_id":"100001"});code!=413{t.Fatal(code)}
 if len(h.messages)!=0{t.Fatal("rejected upload changed history")}
}
