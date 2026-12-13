package runtime

import (
 "mime"
 "net/http"
 "time"
)

const maxAPITraces=256

// Diagnostic metadata only. Never retain request URLs, raw headers, payloads,
// credentials, user IDs or response descriptions. The journal is not domain state.
type apiTraceEntry struct{
 ID uint64 `json:"id"`
 Method string `json:"method"`
 HTTPMethod string `json:"http_method"`
 StartedAtMS int64 `json:"started_at_ms"`
 DurationMS int64 `json:"duration_ms"`
 Status int `json:"http_status"`
 RequestBytes int64 `json:"request_bytes"`
 ResponseBytes int64 `json:"response_bytes"`
 Format string `json:"format"`
 Fault string `json:"fault,omitempty"`
 RetryAfter int `json:"retry_after,omitempty"`
 Cancelled bool `json:"cancelled"`
}
func newAPITrace(r *http.Request,method string)apiTraceEntry{
 if !faultMethod(method){method="unknown"}
 format:="other"
 media,_,_:=mime.ParseMediaType(r.Header.Get("Content-Type"))
 switch media{
 case "application/json":format="json"
 case "application/x-www-form-urlencoded":format="form"
 case "multipart/form-data":format="multipart"
 case "":format="unspecified"
 }
 return apiTraceEntry{Method:method,HTTPMethod:r.Method,StartedAtMS:time.Now().UnixMilli(),RequestBytes:r.ContentLength,Format:format}
}
type traceWriter struct{
 http.ResponseWriter
 status int
 bytes int64
}
func(w *traceWriter)WriteHeader(code int){
 if w.status!=0{return}
 w.status=code;w.ResponseWriter.WriteHeader(code)
}
func(w *traceWriter)Write(p []byte)(int,error){
 if w.status==0{w.WriteHeader(http.StatusOK)}
 n,err:=w.ResponseWriter.Write(p);w.bytes+=int64(n);return n,err
}
func(w *traceWriter)Unwrap()http.ResponseWriter{return w.ResponseWriter}
func(s *server)appendAPITrace(e apiTraceEntry){
 s.traceMu.Lock();defer s.traceMu.Unlock()
 s.traceSeq++;e.ID=s.traceSeq
 if len(s.traceEntries)<maxAPITraces{s.traceEntries=append(s.traceEntries,e);return}
 s.traceEntries[s.traceCursor]=e
 s.traceCursor=(s.traceCursor+1)%maxAPITraces
}
func(s *server)controlAPITraces(w http.ResponseWriter,r *http.Request){
 switch r.Method{
 case "GET":
  s.traceMu.Lock()
  list:=make([]apiTraceEntry,0,len(s.traceEntries))
  n:=len(s.traceEntries)
  for i:=0;i<n;i++{index:=n-1-i;if n==maxAPITraces{index=(s.traceCursor+n-1-i)%n};list=append(list,s.traceEntries[index])}
  s.traceMu.Unlock()
  send(w,200,list,"")
 case "POST":
  var p struct{Clear *bool `json:"clear"`}
  if !strictJSON(w,r,&p)||p.Clear==nil||!*p.Clear{fail(w,400,"Bad Request: invalid trace clear");return}
  s.traceMu.Lock();s.traceEntries=nil;s.traceCursor=0;s.traceMu.Unlock()
  send(w,200,true,"")
 default:fail(w,405,"Method not allowed")
 }
}
