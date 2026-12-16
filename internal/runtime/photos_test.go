package runtime

import (
 "bytes"
 "fmt"
 "image"
 "image/png"
 "image/jpeg"
 "encoding/json"
 "mime/multipart"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "testing"
)
func photoFixture(t *testing.T,jpg bool)[]byte{
 t.Helper()
 var b bytes.Buffer
 img:=image.NewRGBA(image.Rect(0,0,12,8))
 var err error
 if jpg{err=jpeg.Encode(&b,img,nil)}else{err=png.Encode(&b,img)}
 if err!=nil{t.Fatal(err)}
 return b.Bytes()
}
func uploadPhoto(t *testing.T,h http.Handler,route,name string,data []byte,fields map[string]string)(int,map[string]any){
 t.Helper()
 var b bytes.Buffer
 form:=multipart.NewWriter(&b)
 for k,v:=range fields{if err:=form.WriteField(k,v);err!=nil{t.Fatal(err)}}
 part,err:=form.CreateFormFile("photo",name);if err!=nil{t.Fatal(err)}
 if _,err=part.Write(data);err!=nil{t.Fatal(err)}
 if err=form.Close();err!=nil{t.Fatal(err)}
 req:=httptest.NewRequest("POST",route,&b)
 req.Header.Set("Content-Type",form.FormDataContentType())
 if route=="/sandbox/v1/photos"{req.Header.Set("Authorization","Bearer "+controlKey)}
 w:=httptest.NewRecorder();h.ServeHTTP(w,req)
 var res map[string]any
 if err=json.Unmarshal(w.Body.Bytes(),&res);err!=nil{t.Fatal(err,w.Body.String())}
 return w.Code,res
}
func TestPhotoRoundtripAndScope(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 data:=photoFixture(t,false)
 code,res:=uploadPhoto(t,h,botPath+"sendPhoto","test.png",data,map[string]string{"chat_id":"100001","caption":"Picture"})
 if code!=200{t.Fatal(code,res)}
 m:=res["result"].(map[string]any)
 if m["text"]!=nil||m["document"]!=nil||m["caption"]!="Picture"{t.Fatal(m)}
 sizes:=m["photo"].([]any)
 if len(sizes)!=1{t.Fatal(sizes)}
 p:=sizes[0].(map[string]any)
 if p["width"]!=float64(12)||p["height"]!=float64(8)||p["file_size"]!=float64(len(data)){t.Fatal(p)}
 id:=p["file_id"].(string)
 code,res=call(t,h,"GET",botPath+"getFile?file_id="+id,"","")
 if code!=200{t.Fatal(code,res)}
 route:="/file/bot123456:local_test/"+res["result"].(map[string]any)["file_path"].(string)
 w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",route,nil))
 if w.Code!=200||!bytes.Equal(w.Body.Bytes(),data){t.Fatal(w.Code)}
 if code,_:=call(t,h,"POST",botPath+"sendPhoto",fmt.Sprintf(`{"chat_id":100001,"photo":%q}`,id),"");code!=200{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendDocument",fmt.Sprintf(`{"chat_id":100001,"document":%q}`,id),"");code!=400{t.Fatal(code)}
 _,token:=addBot(t,h,"Other","other_photo_bot")
 if code,_:=call(t,h,"POST","/bot"+token+"/getFile",fmt.Sprintf(`{"file_id":%q}`,id),"");code!=400{t.Fatal(code)}
 code,res=uploadPhoto(t,h,"/bot"+token+"/sendPhoto","other.png",data,map[string]string{"chat_id":"100001"})
 if code!=200{t.Fatal(code,res)}
 other:=res["result"].(map[string]any)["photo"].([]any)[0].(map[string]any)
 if other["file_id"]==id||other["file_unique_id"]!=p["file_unique_id"]{t.Fatal(other)}
}
func TestPhotoIncomingRestartAndCaption(t *testing.T){
 path:=filepath.Join(t.TempDir(),"photos.sqlite")
 h,err:=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 user:=createAccount(t,h,"Photographer")
 code,res:=uploadPhoto(t,h,"/sandbox/v1/photos","test.jpg",photoFixture(t,true),map[string]string{"user_id":fmt.Sprint(user)})
 if code!=200{t.Fatal(code,res)}
 p:=res["result"].(map[string]any)["photo"].([]any)[0].(map[string]any)
 id:=p["file_id"].(string)
 _,res=call(t,h,"POST",botPath+"getUpdates","{}","")
 if len(res["result"].([]any))!=1||res["result"].([]any)[0].(map[string]any)["message"].(map[string]any)["photo"]==nil{t.Fatal(res)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(path,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 code,res=call(t,h,"POST",botPath+"sendPhoto",fmt.Sprintf(`{"chat_id":%d,"photo":%q,"caption":"old"}`,user,id),"")
 if code!=200{t.Fatal(code,res)}
 mid:=int64(res["result"].(map[string]any)["message_id"].(float64))
 body:=fmt.Sprintf(`{"chat_id":%d,"message_id":%d,"caption":"new"}`,user,mid)
 if code,res=call(t,h,"POST",botPath+"editMessageCaption",body,"");code!=200||res["result"].(map[string]any)["caption"]!="new"{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",botPath+"editMessageCaption",body,"");code!=400{t.Fatal(code)}
 if code,res=call(t,h,"POST",botPath+"editMessageCaption",fmt.Sprintf(`{"chat_id":%d,"message_id":%d}`,user,mid),"");code!=200||res["result"].(map[string]any)["caption"]!=nil{t.Fatal(code,res)}
 if code,_:=call(t,h,"POST",botPath+"editMessageText",fmt.Sprintf(`{"chat_id":%d,"message_id":%d,"text":"wrong"}`,user,mid),"");code!=400{t.Fatal(code)}
}
func TestPhotoValidation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 data:=photoFixture(t,false)
 for _,bad:=range [][]byte{[]byte("not image"),data[:len(data)/2],[]byte("<svg/>")}{
  if code,_:=uploadPhoto(t,h,botPath+"sendPhoto","bad.png",bad,map[string]string{"chat_id":"100001"});code!=400{t.Fatal(code)}
 }
 if code,_:=uploadPhoto(t,h,botPath+"sendPhoto","large.png",make([]byte,1048577),map[string]string{"chat_id":"100001"});code!=413{t.Fatal(code)}
 if code,_:=call(t,h,"POST",botPath+"sendPhoto",`{"chat_id":100001,"photo":"https://example.com/image.png"}`,"");code!=400{t.Fatal(code)}
 if len(h.messages)!=0{t.Fatal("invalid photo changed history")}
}
