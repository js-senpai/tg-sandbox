package runtime

import (
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "mime"
 "net/http"
 "strconv"
 "strings"
 "unicode"
 "unicode/utf8"
)

const maxDocumentBytes=1<<20
const maxDocumentStorage=8<<20
const maxDocuments=256

type Document struct{
 FileID string `json:"file_id"`
 FileUniqueID string `json:"file_unique_id"`
 FileName string `json:"file_name"`
 MIMEType string `json:"mime_type"`
 FileSize int `json:"file_size"`
}
type StoredDocument struct{
 Metadata Document `json:"metadata"`
 Data []byte `json:"data"`
 Photo *PhotoSize `json:"photo,omitempty"`
}
func cloneDocuments(in map[string]StoredDocument)map[string]StoredDocument{
 out:=make(map[string]StoredDocument,len(in))
 // Data is immutable; sharing byte slices across checkpoints is safe.
 for k,v:=range in{out[k]=v}
 return out
}
func validDocumentName(name string)bool{
 if name==""||name=="."||name==".."||len(name)>255||!utf8.ValidString(name)||strings.ContainsAny(name,"/\\:"){return false}
 for _,r:=range name{if unicode.IsControl(r){return false}}
 return true
}
func documentMetadata(bot int64,name string,data []byte)Document{
 hash:=sha256.Sum256(data)
 unique:="sandbox-unique-"+hex.EncodeToString(hash[:])
 scoped:=sha256.Sum256([]byte(fmt.Sprintf("%d:%s:%s",bot,unique,name)))
 return Document{FileID:"sandbox-doc-"+hex.EncodeToString(scoped[:]),FileUniqueID:unique,FileName:name,MIMEType:http.DetectContentType(data),FileSize:len(data)}
}
func(s *server)validDocuments()bool{
 if len(s.documents)>maxDocuments{return false}
 total:=0
 for id,d:=range s.documents{
  if len(d.Data)==0||len(d.Data)>maxDocumentBytes||!validDocumentName(d.Metadata.FileName)||id!=d.Metadata.FileID{return false}
  if d.Photo==nil{if d.Metadata!=documentMetadata(s.bot.ID,d.Metadata.FileName,d.Data){return false}}else{
   expected,err:=photoDocument(s.bot.ID,d.Metadata.FileName,d.Data)
   if err!=nil||expected.Metadata!=d.Metadata||*expected.Photo!=*d.Photo{return false}
  }
  total+=len(d.Data)
 }
 return total<=maxDocumentStorage
}
type documentInput struct{params map[string]any;name string;data []byte}
var errDocumentSize=errors.New("document too large")
func readDocumentInput(w http.ResponseWriter,r *http.Request,kind string)(documentInput,error){
 if !strings.HasPrefix(r.Header.Get("Content-Type"),"multipart/form-data"){
  p,err:=params(w,r);return documentInput{params:p},err
 }
 r.Body=http.MaxBytesReader(w,r.Body,maxDocumentBytes+65536)
 reader,err:=r.MultipartReader();if err!=nil{return documentInput{},err}
 result:=documentInput{params:map[string]any{}}
 seen:=map[string]bool{}
 for {
  part,err:=reader.NextPart()
  if err==io.EOF{return result,nil}
  if err!=nil{var tooLarge *http.MaxBytesError;if errors.As(err,&tooLarge){return documentInput{},errDocumentSize};return documentInput{},err}
  field:=part.FormName()
  if field==""||seen[field]||len(seen)>=4{return documentInput{},errors.New("invalid document field")}
  seen[field]=true
  // Parse raw filename, not Part.FileName, which strips directory segments.
  _,attrs,err:=mime.ParseMediaType(part.Header.Get("Content-Disposition"))
  if err!=nil{return documentInput{},err}
  name,hasName:=attrs["filename"]
  if hasName{
   if field!=kind||!validDocumentName(name){return documentInput{},errors.New("invalid document filename")}
   data,err:=io.ReadAll(io.LimitReader(part,maxDocumentBytes+1))
   if err!=nil{var tooLarge *http.MaxBytesError;if errors.As(err,&tooLarge){return documentInput{},errDocumentSize};return documentInput{},err}
   if len(data)>maxDocumentBytes{return documentInput{},errDocumentSize}
   if len(data)==0{return documentInput{},errors.New("empty document")}
   result.name=name;result.data=data
  }else{
   data,err:=io.ReadAll(io.LimitReader(part,8193))
   if err!=nil||len(data)>8192||!utf8.Valid(data){return documentInput{},errors.New("invalid document parameter")}
   result.params[field]=string(data)
  }
  part.Close()
 }
}
func(s *server)sendMedia(w http.ResponseWriter,r *http.Request,incoming bool,kind string){
 if incoming&&r.Method!="POST"{fail(w,405,"Method not allowed");return}
 input,err:=readDocumentInput(w,r,kind)
 if errors.Is(err,errDocumentSize){fail(w,413,"Sandbox document exceeds size limit");return}
 if err!=nil{fail(w,400,"Bad Request: invalid document upload");return}
 p:=input.params
 chatField:="chat_id";defaultID:=int64(0)
 if incoming{chatField="user_id";defaultID=defaultUserID}
 for k:=range p{if k!=chatField&&k!="caption"&&k!=kind{fail(w,400,"Bad Request: unsupported document parameter");return}}
 id,ok:=intParam(p,chatField,defaultID)
 caption:=""
 if v,exists:=p["caption"];exists{var valid bool;caption,valid=v.(string);if !valid||!utf8.ValidString(caption)||utf8.RuneCountInString(caption)>1024{fail(w,400,"Bad Request: invalid document caption");return}}
 if !ok||id<1{fail(w,400,"Bad Request: invalid chat");return}
 ref,hasRef:=p[kind]
 if incoming&&input.data==nil||input.data!=nil&&hasRef{fail(w,400,"Bad Request: invalid document source");return}
 var uploaded StoredDocument
 if input.data!=nil{
  if kind=="photo"{uploaded,err=photoDocument(s.bot.ID,input.name,input.data);if err!=nil{fail(w,400,"Bad Request: invalid or unsupported photo");return}}else{uploaded=StoredDocument{Metadata:documentMetadata(s.bot.ID,input.name,input.data),Data:input.data}}
 }
 s.mu.Lock();defer s.mu.Unlock()
 account,exists:=s.accounts[id]
 if !exists{fail(w,400,"Bad Request: chat not found");return}
 if account.Blocked||!incoming&&!account.Started{fail(w,403,"Forbidden: virtual chat inaccessible");return}
 if len(s.messages)>=10000||incoming&&s.messageUpdates&&len(s.updates)>=10000{fail(w,429,"Sandbox message capacity reached");return}
 var stored StoredDocument
 if input.data!=nil{
  stored=uploaded
  if _,exists:=s.documents[stored.Metadata.FileID];!exists{
   total:=len(stored.Data)
   for _,d:=range s.documents{total+=len(d.Data)}
   if len(s.documents)>=maxDocuments||total>maxDocumentStorage{fail(w,429,"Sandbox document capacity reached");return}
  }
 }else{
  fileID,valid:=ref.(string)
  if !valid{fail(w,400,"Bad Request: document file_id required");return}
  stored,exists=s.documents[fileID]
  if !exists||(stored.Photo!=nil)!=(kind=="photo"){fail(w,400,"Bad Request: unknown or mismatched media file_id");return}
 }
 before:=s.checkpoint()
 s.documents[stored.Metadata.FileID]=stored
 from:=s.effectiveBot("")
 if incoming{from=account.User;account.Started=true;s.accounts[id]=account}
 m:=s.addMessage(from,account.chat(),"")
 if stored.Photo!=nil{m.Photo=[]PhotoSize{*stored.Photo}}else{meta:=stored.Metadata;m.Document=&meta};m.Caption=caption
 s.messages[len(s.messages)-1]=m
 if incoming&&s.messageUpdates{s.enqueue(Update{Message:&m})}
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
func(s *server)getFile(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r);if err!=nil||len(p)!=1{fail(w,400,"Bad Request: invalid file parameters");return}
 id,ok:=p["file_id"].(string)
 s.mu.Lock();d,exists:=s.documents[id];s.mu.Unlock()
 if !ok||!exists{fail(w,400,"Bad Request: unknown file_id");return}
 folder:="documents";if d.Photo!=nil{folder="photos"}
 send(w,200,map[string]any{"file_id":id,"file_unique_id":d.Metadata.FileUniqueID,"file_size":len(d.Data),"file_path":folder+"/"+id},"")
}
func(s *server)downloadDocument(w http.ResponseWriter,r *http.Request){
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,"/file/bot"),"/")
 if len(parts)!=3||(parts[1]!="documents"&&parts[1]!="photos")||r.URL.RawPath!=""||r.URL.RawQuery!=""{fail(w,404,"Not Found");return}
 if !equal(parts[0],s.token){
  if s.registry!=nil{if b:=s.registry.byToken(parts[0]);b!=nil&&b!=s{b.downloadDocument(w,r);return}}
  fail(w,401,"Unauthorized");return
 }
 if r.Method!="GET"{fail(w,405,"Method not allowed");return}
 s.mu.Lock();d,exists:=s.documents[parts[2]];s.mu.Unlock()
 if !exists||(d.Photo!=nil)!=(parts[1]=="photos"){fail(w,404,"Not Found");return}
 w.Header().Set("Content-Type","application/octet-stream")
 w.Header().Set("Content-Disposition",mime.FormatMediaType("attachment",map[string]string{"filename":d.Metadata.FileName}))
 w.Header().Set("Content-Length",strconv.Itoa(len(d.Data)))
 _,_=w.Write(d.Data)
}
