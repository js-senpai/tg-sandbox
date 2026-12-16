package main

import (
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 runtime "github.com/js-senpai/tg-sandbox/internal/runtime"
)

func TestMCPRoundTrip(t *testing.T){
 const key="test-control-secret"
 h:=httptest.NewServer(runtime.New("123456:local_test",key));defer h.Close()
 c,err:=newClient(h.URL,key);if err!=nil{t.Fatal(err)}
 requests:=[]string{
  `{"jsonrpc":"2.0","id":0,"method":"tools/list"}`,
  `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"fixture","version":"1"}}}`,
  `{"jsonrpc":"2.0","method":"notifications/initialized"}`,
  `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
  `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"snapshot_create","arguments":{"name":"base"}}}`,
  `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"scenario_run","arguments":{"version":1,"steps":[{"op":"send_message","user_id":100001,"text":"/start"}]}}}`,
  `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"messages_list","arguments":{}}}`,
  `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"snapshot_restore","arguments":{"name":"base"}}}`,
  `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"messages_list","arguments":{}}}`,
  `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"scenario_run","arguments":{"version":1,"steps":[{"op":"fetch","url":"https://example.com"}]}}}`,
  `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"messages_list","arguments":{"url":"https://example.com"}}}`,
  `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"arbitrary_http","arguments":{}}}`,
 }
 var out bytes.Buffer
 if err=serve(strings.NewReader(strings.Join(requests,"\n")+"\n"),&out,c);err!=nil{t.Fatal(err)}
 if strings.Contains(out.String(),key)||strings.Contains(out.String(),"local_test"){t.Fatal("credentials leaked")}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n");if len(lines)!=11{t.Fatal(out.String())}
 for i,line:=range lines{
  var v map[string]any;if json.Unmarshal([]byte(line),&v)!=nil||v["id"]!=float64(i){t.Fatal(line)}
  if i==0||i==10{if v["error"]==nil{t.Fatal(line)};continue}
  result:=v["result"].(map[string]any)
  if i==1{if result["protocolVersion"]!="2025-06-18"{t.Fatal(line)};continue}
  if i==2{if len(result["tools"].([]any))<10{t.Fatal(line)};continue}
  failed:=result["isError"]==true
  if failed!=(i==8||i==9){t.Fatal(line)}
  if i==5&&!strings.Contains(line,"/start"){t.Fatal(line)}
  if i==7&&strings.Contains(line,"/start"){t.Fatal(line)}
 }
}
func TestMCPRejectsNonLoopback(t *testing.T){
 for _,root:=range []string{"https://127.0.0.1:80","http://localhost:80","http://127.0.0.1:80/path","http://127.0.0.1:80@evil.example","http://127.0.0.1:65536","http://127.0.0.1:80?x=y"}{if _,err:=newClient(root,"secret");err==nil{t.Fatal(root)}}
 if _,err:=newClient("http://127.0.0.1:80","");err==nil{t.Fatal("empty key")}
}

func TestMCPScopedTools(t *testing.T){
 const key="fixture-control-key"
 h:=httptest.NewServer(runtime.New("123456:local_test",key));defer h.Close()
 c,err:=newClient(h.URL,key);if err!=nil{t.Fatal(err)}
 invoke:=func(name,body string)json.RawMessage{t.Helper();out,err:=c.invoke(name,json.RawMessage(body));if err!=nil{t.Fatal(name,err)};return out}
 created:=invoke("bot_create",`{"first_name":"Second","username":"second_mcp_bot"}`)
 var bot struct{ID int64 `json:"id"`}
 if json.Unmarshal(created,&bot)!=nil||bot.ID!=123457||strings.Contains(string(created),"token"){t.Fatal("invalid bot metadata")}
 if strings.Contains(string(invoke("bots_list",`{}`)),"token"){t.Fatal("credential field")}
 invoke("message_send",`{"bot_id":123457,"user_id":100001,"text":"child only"}`)
 if string(invoke("messages_list",`{}`))!="[]"{t.Fatal("root history leaked")}
 if !strings.Contains(string(invoke("messages_list",`{"bot_id":123457}`)),"child only"){t.Fatal("missing scoped message")}
 invoke("scenario_validate",`{"bot_id":123457,"version":1,"steps":[{"op":"send_message","user_id":100001,"text":"test"}]}`)
 invoke("scenario_run",`{"bot_id":123457,"version":1,"steps":[{"op":"send_message","user_id":100001,"text":"test"}]}`)
 invoke("fault_set",`{"bot_id":123457,"method":"sendMessage","kind":"rate_limit","count":1,"retry_after":1}`)
 if string(invoke("fault_list",`{}`))!="[]"||!strings.Contains(string(invoke("fault_list",`{"bot_id":123457}`)),"rate_limit"){t.Fatal("fault scope")}
 invoke("fault_clear",`{"bot_id":123457}`)
 if string(invoke("fault_list",`{"bot_id":123457}`))!="[]"{t.Fatal("clear failed")}
 for _,bad:=range []struct{name,body string}{
 {"messages_list",`{"bot_id":"123457/faults"}`},
 {"messages_list",`{"bot_id":null}`},
 {"messages_list",`{"bot_id":123499}`},
 {"snapshot_create",`{"bot_id":123457,"name":"bad"}`},
 {"bot_create",`{"first_name":"Bad","username":"bad_bot","token":"secret"}`},
 }{if _,err:=c.invoke(bad.name,json.RawMessage(bad.body));err==nil{t.Fatal("accepted",bad)}}
}

func TestMCPReadOnlyAndStrictArguments(t *testing.T){
 h:=httptest.NewServer(runtime.New("123456:local_test","fixture-key"));defer h.Close()
 c,err:=newClient(h.URL,"fixture-key");if err!=nil{t.Fatal(err)}
 c.readOnly=true
 for _,tool:=range c.availableTools(){if !readOnlyTool(tool.Name){t.Fatal("mutation advertised",tool.Name)}}
 if len(c.availableTools())!=6{t.Fatal("unexpected read-only tools")}
 for _,name:=range []string{"message_send","bot_create","scenario_run","snapshot_restore","fault_set","fault_clear"}{
  if _,err=c.invoke(name,json.RawMessage(`{}`));err==nil{t.Fatal("mutation accepted",name)}
 }
 if _,err=c.invoke("messages_list",json.RawMessage(`{}`));err!=nil{t.Fatal(err)}
 c.readOnly=false
 for _,bad:=range []string{
  `{"bot_id":123456,"bot_id":123457}`,
  `{"chat_id":100001,"chat_id":100002}`,
  `{"CHAT_ID":100001}`,
  `{"chat_id":null}`,
 }{if _,err=c.invoke("messages_list",json.RawMessage(bad));err==nil{t.Fatal("ambiguous arguments accepted",bad)}}
 if _,err=c.invoke("scenario_run",json.RawMessage(`{"version":1,"steps":[{"op":"send_message","user_id":100001,"text":"first","text":"second"}]}`));err==nil{t.Fatal("duplicate nested key")}
 if out,err:=c.invoke("messages_list",nil);err!=nil||string(out)!="[]"{t.Fatal(out,err)}
}
func TestMCPTransportBoundary(t *testing.T){
 targetHits:=0
 target:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){targetHits++;w.WriteHeader(200)}));defer target.Close()
 redirect:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,target.URL,http.StatusTemporaryRedirect)}));defer redirect.Close()
 c,err:=newClient(redirect.URL,"fixture-key");if err!=nil{t.Fatal(err)}
 if _,err=c.invoke("messages_list",nil);err==nil||targetHits!=0{t.Fatal("redirect followed")}
 large:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){_,_=w.Write([]byte(strings.Repeat("x",maxResponse+1)))}));defer large.Close()
 c,err=newClient(large.URL,"fixture-key");if err!=nil{t.Fatal(err)}
 if _,err=c.invoke("messages_list",nil);err==nil{t.Fatal("oversized response accepted")}
}
func TestMCPInvalidFrames(t *testing.T){
 h:=httptest.NewServer(runtime.New("123456:local_test","fixture-key"));defer h.Close()
 c,err:=newClient(h.URL,"fixture-key");if err!=nil{t.Fatal(err)}
 frames:=[]string{
  `{"jsonrpc":"2.0","id":1,"method":"ping","method":"initialize"}`,
  `{"jsonrpc":"2.0","id":2,"method":"ping","params":[]}`,
  `{"jsonrpc":"2.0","id":3,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
  `{"jsonrpc":"2.0","id":4,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
  `{"jsonrpc":"2.0","method":"notifications/initialized"}`,
  `{"jsonrpc":"2.0","id":5,"method":"tools/list","params":{"cursor":"unexpected"}}`,
  `{"jsonrpc":"2.0","id":6,"method":"tools/list"}`,
 }
 var out bytes.Buffer
 if err=serve(strings.NewReader(strings.Join(frames,"\n")+"\n"),&out,c);err!=nil{t.Fatal(err)}
 lines:=strings.Split(strings.TrimSpace(out.String()),"\n")
 if len(lines)!=6{t.Fatal(out.String())}
 for i,line:=range lines{var v map[string]any;if json.Unmarshal([]byte(line),&v)!=nil{t.Fatal(line)};wantError:=i==0||i==1||i==2||i==4;if (v["error"]!=nil)!=wantError{t.Fatal(line)}}
}
