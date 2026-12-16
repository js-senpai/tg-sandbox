package runtime

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "fmt"
 "image"
 _ "image/jpeg"
 _ "image/png"
 "net/http"
 "time"
 "unicode/utf8"
)

const maxPhotoDimension=4096
const maxPhotoPixels=4000000

type PhotoSize struct{
 FileID string `json:"file_id"`
 FileUniqueID string `json:"file_unique_id"`
 Width int `json:"width"`
 Height int `json:"height"`
 FileSize int `json:"file_size"`
}

// Decode configuration before allocating image pixels. Full decoding rejects
// truncated or malformed images; original bytes are retained, not re-encoded.
func photoDocument(bot int64,name string,data []byte)(StoredDocument,error){
 if len(data)==0||len(data)>maxDocumentBytes||!validDocumentName(name){return StoredDocument{},errors.New("invalid photo input")}
 cfg,format,err:=image.DecodeConfig(bytes.NewReader(data))
 if err!=nil||(format!="png"&&format!="jpeg")||cfg.Width<1||cfg.Height<1||cfg.Width>maxPhotoDimension||cfg.Height>maxPhotoDimension||int64(cfg.Width)*int64(cfg.Height)>maxPhotoPixels{return StoredDocument{},errors.New("invalid photo dimensions or format")}
 decoded,actual,err:=image.Decode(bytes.NewReader(data))
 if err!=nil||actual!=format||decoded.Bounds().Dx()!=cfg.Width||decoded.Bounds().Dy()!=cfg.Height{return StoredDocument{},errors.New("invalid photo data")}
 metadata:=documentMetadata(bot,name,data)
 hash:=sha256.Sum256([]byte(fmt.Sprintf("photo:%d:%s",bot,metadata.FileUniqueID)))
 metadata.FileID="sandbox-photo-"+hex.EncodeToString(hash[:])
 size:=PhotoSize{FileID:metadata.FileID,FileUniqueID:metadata.FileUniqueID,Width:cfg.Width,Height:cfg.Height,FileSize:len(data)}
 return StoredDocument{Metadata:metadata,Data:data,Photo:&size},nil
}

func(s *server)editMediaCaption(w http.ResponseWriter,r *http.Request){
 p,err:=params(w,r);if err!=nil{fail(w,400,"Bad Request: invalid caption parameters");return}
 for k:=range p{if k!="chat_id"&&k!="message_id"&&k!="caption"{fail(w,400,"Bad Request: unsupported caption parameter");return}}
 chat,ok:=intParam(p,"chat_id",0);id,ok2:=intParam(p,"message_id",0)
 caption:=""
 if v,exists:=p["caption"];exists{var valid bool;caption,valid=v.(string);if !valid||!utf8.ValidString(caption)||utf8.RuneCountInString(caption)>1024{fail(w,400,"Bad Request: invalid caption");return}}
 if !ok||!ok2||chat<1||id<1{fail(w,400,"Bad Request: invalid chat or message");return}
 s.mu.Lock();defer s.mu.Unlock()
 index:=s.messageIndex(chat,id)
 if index<0{fail(w,400,"Bad Request: message not found");return}
 m:=s.messages[index]
 if !m.From.IsBot||m.From.ID!=s.bot.ID||(m.Document==nil&&len(m.Photo)==0){fail(w,400,"Bad Request: caption cannot be edited");return}
 if m.Caption==caption{fail(w,400,"Bad Request: message is not modified");return}
 before:=s.checkpoint();m.Caption=caption;m.EditDate=time.Now().Unix()
 s.messages[index]=m
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
