package main

import (
 "bytes"
 "encoding/json"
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
