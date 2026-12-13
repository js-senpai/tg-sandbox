package runtime

import (
 "bytes"
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "unicode"
 "unicode/utf8"
)

const maxJSONDepth=32
const maxJSONBytes=65536

// Canonicalize each Unicode simple-fold class, matching encoding/json's
// case-insensitive struct field matching. Reject ambiguous spellings even in
// map-valued payloads rather than silently choosing a last value.
func foldJSONKey(key string)string{
 return strings.Map(func(r rune)rune{
  smallest:=r
  for next:=unicode.SimpleFold(r);next!=r;next=unicode.SimpleFold(next){if next<smallest{smallest=next}}
  return smallest
 },key)
}

func scanJSONValue(d *json.Decoder,depth int)bool{
 token,err:=d.Token();if err!=nil{return false}
 delim,ok:=token.(json.Delim);if !ok{return true}
 if depth>=maxJSONDepth{return false}
 switch delim{
 case '{':
  seen:=map[string]struct{}{}
  for d.More(){
   field,err:=d.Token();if err!=nil{return false}
   key,ok:=field.(string);if !ok{return false}
   key=foldJSONKey(key)
   if _,duplicate:=seen[key];duplicate{return false};seen[key]=struct{}{}
   if !scanJSONValue(d,depth+1){return false}
  }
  end,err:=d.Token();return err==nil&&end==json.Delim('}')
 case '[':
  for d.More(){if !scanJSONValue(d,depth+1){return false}}
  end,err:=d.Token();return err==nil&&end==json.Delim(']')
 default:return false
 }
}

// Read the full bounded body once, then use the same policy as JSON-valued
// query, form and multipart fields. This is not a general JSON schema engine.
func decodeBoundedJSON(w http.ResponseWriter,r *http.Request,out any,strict bool)bool{
 r.Body=http.MaxBytesReader(w,r.Body,maxJSONBytes)
 raw,err:=io.ReadAll(r.Body);if err!=nil{return false}
 return decodeJSONBytes(raw,out,strict)
}

func decodeJSONParam(raw string,out any)bool{
 if len(raw)>maxJSONBytes{return false}
 return decodeJSONBytes([]byte(raw),out,false)
}

func decodeJSONBytes(raw []byte,out any,strict bool)bool{
 if len(raw)>maxJSONBytes||!utf8.Valid(raw){return false}
 scan:=json.NewDecoder(bytes.NewReader(raw));scan.UseNumber()
 if !scanJSONValue(scan,0){return false}
 if _,err:=scan.Token();err!=io.EOF{return false}
 d:=json.NewDecoder(bytes.NewReader(raw));if strict{d.DisallowUnknownFields()}else{d.UseNumber()}
 return d.Decode(out)==nil
}
