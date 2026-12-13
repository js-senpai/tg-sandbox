package runtime

import (
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "mime"
 "net/http"
 "regexp"
 "strings"
 "unicode/utf8"
)

const maxMediaGroup=10
var errDocumentSize=errors.New("media too large")
var mediaPartName=regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
type mediaAttachment struct{name string;data []byte}

// Collect bounded parts before resolving references. Names are exact opaque
// keys, never paths. No disk spool, network fetch or unused file accepted.
func readMediaParts(w http.ResponseWriter,r *http.Request,maxFiles int)(map[string]any,map[string]mediaAttachment,error){
 files:=map[string]mediaAttachment{}
 if !strings.HasPrefix(r.Header.Get("Content-Type"),"multipart/form-data"){
  p,err:=params(w,r);return p,files,err
 }
 r.Body=http.MaxBytesReader(w,r.Body,int64(maxFiles*maxDocumentBytes+65536))
 reader,err:=r.MultipartReader();if err!=nil{return nil,nil,err}
 p:=map[string]any{}
 seen:=map[string]bool{}
 for{
  part,err:=reader.NextPart()
  if err==io.EOF{return p,files,nil}
  if err!=nil{var tooLarge *http.MaxBytesError;if errors.As(err,&tooLarge){return nil,nil,errDocumentSize};return nil,nil,err}
  field:=part.FormName()
  if !mediaPartName.MatchString(field)||seen[field]||len(seen)>=maxFiles+3{return nil,nil,errors.New("invalid or duplicate multipart field")}
  seen[field]=true
  _,attrs,err:=mime.ParseMediaType(part.Header.Get("Content-Disposition"))
  if err!=nil{return nil,nil,err}
  name,hasName:=attrs["filename"]
  if hasName{
   if len(files)>=maxFiles||!validDocumentName(name){return nil,nil,errors.New("invalid media attachment")}
   data,err:=io.ReadAll(io.LimitReader(part,maxDocumentBytes+1))
   if err!=nil{var tooLarge *http.MaxBytesError;if errors.As(err,&tooLarge){return nil,nil,errDocumentSize};return nil,nil,err}
   if len(data)>maxDocumentBytes{return nil,nil,errDocumentSize}
   if len(data)==0{return nil,nil,errors.New("empty attachment")}
   files[field]=mediaAttachment{name:name,data:data}
  }else{
   data,err:=io.ReadAll(io.LimitReader(part,65537))
   if err!=nil{var tooLarge *http.MaxBytesError;if errors.As(err,&tooLarge){return nil,nil,errDocumentSize};return nil,nil,err}
   if len(data)>65536||!utf8.Valid(data){return nil,nil,errors.New("invalid media parameter")}
   p[field]=string(data)
  }
  part.Close()
 }
}

// Some clients include the method in multipart even with a method-specific
// URL. Accept only an exact match on bot requests, never on control routes.
func validMultipartMethod(r *http.Request,p map[string]any,method string,incoming bool)bool{
 v,exists:=p["method"]
 if !exists{return true}
 if incoming||!strings.HasPrefix(r.Header.Get("Content-Type"),"multipart/form-data")||v!=method{return false}
 delete(p,"method")
 return true
}

type groupItem struct{kind,ref,caption string;uploaded *StoredDocument}

func(s *server)prepareMediaGroup(v any,files map[string]mediaAttachment,incoming bool)([]groupItem,error){
 if str,ok:=v.(string);ok{if json.Unmarshal([]byte(str),&v)!=nil{return nil,errors.New("invalid media JSON")}}
 array,ok:=v.([]any)
 if !ok||len(array)<2||len(array)>maxMediaGroup{return nil,errors.New("media group must contain 2-10 items")}
 items:=make([]groupItem,0,len(array))
 used:=map[string]bool{}
 groupKind:=""
 for _,value:=range array{
  obj,ok:=value.(map[string]any);if !ok{return nil,errors.New("invalid media item")}
  for k:=range obj{if k!="type"&&k!="media"&&k!="caption"{return nil,errors.New("unsupported media item parameter")}}
  kind,ok:=obj["type"].(string)
  ref,refOK:=obj["media"].(string)
  if !ok||!refOK||ref==""||(kind!="photo"&&kind!="document")||groupKind!=""&&groupKind!=kind{return nil,errors.New("invalid or mixed media types")}
  groupKind=kind
  item:=groupItem{kind:kind,ref:ref}
  if v,exists:=obj["caption"];exists{
   var valid bool;item.caption,valid=v.(string)
   if !valid||!utf8.ValidString(item.caption)||utf8.RuneCountInString(item.caption)>1024{return nil,errors.New("invalid media caption")}
  }
  if strings.HasPrefix(ref,"attach://"){
   name:=strings.TrimPrefix(ref,"attach://")
   file,ok:=files[name]
   if !ok||!mediaPartName.MatchString(name){return nil,errors.New("unknown media attachment")}
   used[name]=true
   var stored StoredDocument
   if kind=="photo"{
    var err error;stored,err=photoDocument(s.bot.ID,file.name,file.data);if err!=nil{return nil,err}
   }else{stored=StoredDocument{Metadata:documentMetadata(s.bot.ID,file.name,file.data),Data:file.data}}
   item.uploaded=&stored
  }else if incoming{return nil,errors.New("incoming album requires uploaded files")}
  items=append(items,item)
 }
 if len(used)!=len(files){return nil,errors.New("unused media attachment")}
 return items,nil
}

func(s *server)sendMediaGroup(w http.ResponseWriter,r *http.Request,incoming bool){
 if incoming&&r.Method!="POST"{fail(w,405,"Method not allowed");return}
 p,files,err:=readMediaParts(w,r,maxMediaGroup)
 if errors.Is(err,errDocumentSize){fail(w,413,"Sandbox media exceeds size limit");return}
 if err!=nil{fail(w,400,"Bad Request: invalid media group upload");return}
 if !validMultipartMethod(r,p,"sendMediaGroup",incoming){fail(w,400,"Bad Request: invalid multipart method");return}
 chatField:="chat_id";defaultID:=int64(0)
 if incoming{chatField="user_id";defaultID=defaultUserID}
 for k:=range p{if k!=chatField&&k!="media"{fail(w,400,"Bad Request: unsupported media group parameter");return}}
 id,ok:=intParam(p,chatField,defaultID)
 if !ok||id<1{fail(w,400,"Bad Request: invalid chat");return}
 items,err:=s.prepareMediaGroup(p["media"],files,incoming)
 if err!=nil{fail(w,400,"Bad Request: invalid or unsupported media group");return}
 s.mu.Lock();defer s.mu.Unlock()
 account,exists:=s.accounts[id]
 if !exists{fail(w,400,"Bad Request: chat not found");return}
 if account.Blocked||!incoming&&!account.Started{fail(w,403,"Forbidden: virtual chat inaccessible");return}
 if len(s.messages)+len(items)>10000||incoming&&s.messageUpdates&&len(s.updates)+len(items)>10000{fail(w,429,"Sandbox message capacity reached");return}
 // All references, types and combined quotas are checked before mutation.
 nextFiles:=cloneDocuments(s.documents)
 resolved:=make([]StoredDocument,len(items))
 total:=0
 for _,d:=range nextFiles{total+=len(d.Data)}
 for i,item:=range items{
  if item.uploaded!=nil{
   d:=*item.uploaded
   if _,ok:=nextFiles[d.Metadata.FileID];!ok{total+=len(d.Data);nextFiles[d.Metadata.FileID]=d}
   resolved[i]=nextFiles[d.Metadata.FileID]
  }else{
   d,ok:=s.documents[item.ref]
   if !ok||(d.Photo!=nil)!=(item.kind=="photo"){fail(w,400,"Bad Request: unknown or mismatched media file_id");return}
   resolved[i]=d
  }
 }
 if total>maxDocumentStorage||len(nextFiles)>maxDocuments{fail(w,429,"Sandbox media capacity reached");return}
 before:=s.checkpoint()
 s.documents=nextFiles
 from:=s.effectiveBot("")
 if incoming{from=account.User;account.Started=true;s.accounts[id]=account}
 groupID:=fmt.Sprintf("sandbox-album-%d-%d",s.bot.ID,s.nextMessage+1)
 messages:=make([]Message,0,len(items))
 for i,item:=range items{
  stored:=resolved[i]
  m:=s.addMessage(from,account.chat(),"")
  m.MediaGroupID=groupID;m.Caption=item.caption
  if stored.Photo!=nil{m.Photo=[]PhotoSize{*stored.Photo}}else{meta:=stored.Metadata;m.Document=&meta}
  s.messages[len(s.messages)-1]=m
  messages=append(messages,m)
  if incoming&&s.messageUpdates{s.enqueue(Update{Message:&m})}
 }
 if !s.commitState(w,before){return}
 send(w,200,messages,"")
}
