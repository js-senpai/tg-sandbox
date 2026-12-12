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
func mediaMultipart(t *testing.T,h http.Handler,route string,fields map[string]string,files map[string][]byte)(int,map[string]any){
 t.Helper()
 var body bytes.Buffer
 writer:=multipart.NewWriter(&body)
 for k,v:=range fields{if err:=writer.WriteField(k,v);err!=nil{t.Fatal(err)}}
 for k,v:=range files{part,err:=writer.CreateFormFile(k,k+".bin");if err!=nil{t.Fatal(err)};if _,err=part.Write(v);err!=nil{t.Fatal(err)}}
 if err:=writer.Close();err!=nil{t.Fatal(err)}
 req:=httptest.NewRequest("POST",route,&body)
 req.Header.Set("Content-Type",writer.FormDataContentType())
 if route=="/sandbox/v1/media-groups"{req.Header.Set("Authorization","Bearer "+controlKey)}
 w:=httptest.NewRecorder();h.ServeHTTP(w,req)
 var result map[string]any
 if err:=json.Unmarshal(w.Body.Bytes(),&result);err!=nil{t.Fatal(err,w.Body.String())}
 return w.Code,result
}
func TestNamedMediaAttachments(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 fields:=map[string]string{"chat_id":"100001","document":"attach://upload_A"}
 if code,res:=mediaMultipart(t,h,botPath+"sendDocument",fields,map[string][]byte{"upload_A":[]byte("doc")});code!=200{t.Fatal(code,res)}
 fields["document"]="attach://missing"
 if code,_:=mediaMultipart(t,h,botPath+"sendDocument",fields,map[string][]byte{"upload_A":[]byte("doc")});code!=400{t.Fatal(code)}
 fields["document"]="attach://upload_A"
 if code,_:=mediaMultipart(t,h,botPath+"sendDocument",fields,map[string][]byte{"upload_A":[]byte("doc"),"extra":[]byte("extra")});code!=400{t.Fatal(code)}
 if len(h.messages)!=1{t.Fatal("invalid attachment changed history")}
}
func TestMediaGroupRoundtrip(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 files:=map[string][]byte{"a":photoFixture(t,false),"b":photoFixture(t,true)}
 fields:=map[string]string{"chat_id":"100001","media":`[{"type":"photo","media":"attach://a","caption":"first"},{"type":"photo","media":"attach://b"}]`}
 code,res:=mediaMultipart(t,h,botPath+"sendMediaGroup",fields,files)
 if code!=200{t.Fatal(code,res)}
 list:=res["result"].([]any)
 if len(list)!=2{t.Fatal(list)}
 a,b:=list[0].(map[string]any),list[1].(map[string]any)
 gid,ok:=a["media_group_id"].(string)
 if !ok||gid==""||b["media_group_id"]!=gid||a["caption"]!="first"||b["message_id"].(float64)!=a["message_id"].(float64)+1{t.Fatal(list)}
 id:=a["photo"].([]any)[0].(map[string]any)["file_id"].(string)
 body:=fmt.Sprintf(`{"chat_id":100001,"media":[{"type":"photo","media":%q},{"type":"photo","media":%q}]}`,id,id)
 code,res=call(t,h,"POST",botPath+"sendMediaGroup",body,"")
 if code!=200||res["result"].([]any)[0].(map[string]any)["media_group_id"]==gid{t.Fatal(code,res)}
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=0{t.Fatal("outbound echo",res)}
 for _,bad:=range []string{`[{"type":"photo","media":"attach://a"}]`,`[{"type":"photo","media":"attach://a"},{"type":"document","media":"attach://b"}]`,`[{"type":"photo","media":"attach://a"},{"type":"photo","media":"https://example.com/x"}]`}{
  fields["media"]=bad
  if code,_:=mediaMultipart(t,h,botPath+"sendMediaGroup",fields,files);code!=400{t.Fatal(code,bad)}
 }
 if len(h.messages)!=4||len(h.documents)!=2{t.Fatal("invalid group changed state")}
}
func TestIncomingMediaGroupRollbackAndRestart(t *testing.T){
 path:=filepath.Join(t.TempDir(),"albums.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 user:=createAccount(t,h,"Uploader")
 fields:=map[string]string{"user_id":fmt.Sprint(user),"media":`[{"type":"document","media":"attach://a"},{"type":"document","media":"attach://b"}]`}
 files:=map[string][]byte{"a":[]byte("one"),"b":[]byte("two")}
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_album BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 if code,_:=mediaMultipart(t,h,"/sandbox/v1/media-groups",fields,files);code!=503{t.Fatal(code)}
 if len(h.messages)!=0||len(h.updates)!=0||len(h.documents)!=0||h.accounts[user].Started||h.nextMessage!=0{t.Fatal("partial album mutation")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_album");err!=nil{t.Fatal(err)}
 code,res:=mediaMultipart(t,h,"/sandbox/v1/media-groups",fields,files)
 if code!=200{t.Fatal(code,res)}
 gid:=res["result"].([]any)[0].(map[string]any)["media_group_id"]
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 updates:=res["result"].([]any)
 if len(updates)!=2||updates[0].(map[string]any)["message"].(map[string]any)["media_group_id"]!=gid||updates[1].(map[string]any)["message"].(map[string]any)["media_group_id"]!=gid{t.Fatal(res)}
 if len(h.documents)!=2||!h.accounts[user].Started{t.Fatal("lost persisted album")}
}

func TestFrameworkMediaTransportVariants(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 fields:=map[string]string{"chat_id":"100001","method":"sendDocument"}
 code,res:=mediaMultipart(t,h,botPath+"sendDocument",fields,map[string][]byte{"document":[]byte("fixture")})
 if code!=200{t.Fatal(code,res)}
 doc:=res["result"].(map[string]any)["document"].(map[string]any)
 id:=doc["file_id"].(string)
 route:="/file/bot123456%3Alocal_test/documents/"+id
 w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",route,nil))
 if w.Code!=200||w.Body.String()!="fixture"{t.Fatal(w.Code,w.Body.String())}
 for _,bad:=range []string{"/file/bot123456%3Alocal_test/documents%2F"+id,"/file/bot123456%3Alocal_test/documents/%2e%2e/"+id,"/file/bot123456%3Alocal_test/documents/%73"+id[1:]}{
  w=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",bad,nil))
  if w.Code!=404{t.Fatal(bad,w.Code)}
 }
 fields["method"]="sendPhoto"
 if code,_:=mediaMultipart(t,h,botPath+"sendDocument",fields,map[string][]byte{"document":[]byte("fixture")});code!=400{t.Fatal(code)}
 fields=map[string]string{"chat_id":"100001","method":"sendMediaGroup","media":`[{"type":"document","media":"attach://a"},{"type":"document","media":"attach://b"}]`}
 if code,res:=mediaMultipart(t,h,botPath+"sendMediaGroup",fields,map[string][]byte{"a":[]byte("a"),"b":[]byte("b")});code!=200{t.Fatal(code,res)}
}
