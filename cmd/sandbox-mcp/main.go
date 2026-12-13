// sandbox-mcp is a bounded, local stdio adapter, not a Telegram runtime.
package main

import (
 "bufio"
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "regexp"
 "strconv"
 "time"
)

const protocolVersion="2025-06-18"
const maxRequest=65536
const maxResponse=256<<10
var localRoot=regexp.MustCompile(`^http://127\.0\.0\.1:([1-9][0-9]{0,4})$`)
type object=map[string]any
type client struct{root,key string;http *http.Client;readOnly bool}
func newClient(root,key string)(*client,error){
 m:=localRoot.FindStringSubmatch(root)
 if m==nil||key==""||len(key)>256{return nil,errors.New("invalid local sandbox configuration")}
 port,_:=strconv.Atoi(m[1]);if port>65535{return nil,errors.New("invalid local sandbox configuration")}
 for _,r:=range key{if r<33||r>126{return nil,errors.New("invalid local sandbox configuration")}}
 transport:=&http.Transport{Proxy:nil,DialContext:(&net.Dialer{Timeout:3*time.Second}).DialContext,DisableKeepAlives:true}
 return &client{root:root,key:key,http:&http.Client{Transport:transport,Timeout:20*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}},nil
}
func(c *client)request(path string,body json.RawMessage)(json.RawMessage,error){
 method:="GET";if body!=nil{method="POST"}
 if len(body)>maxRequest{return nil,errors.New("scenario or arguments too large")}
 req,err:=http.NewRequest(method,c.root+path,bytes.NewReader(body));if err!=nil{return nil,errors.New("invalid local request")}
 if path!="/health"{req.Header.Set("Authorization","Bearer "+c.key)}
 if body!=nil{req.Header.Set("Content-Type","application/json")}
 resp,err:=c.http.Do(req);if err!=nil{return nil,errors.New("local sandbox transport failed")}
 defer resp.Body.Close()
 data,err:=io.ReadAll(io.LimitReader(resp.Body,maxResponse+1))
 if err!=nil||len(data)>maxResponse{return nil,errors.New("sandbox response unavailable or too large")}
 var envelope struct{OK bool `json:"ok"`;Result json.RawMessage `json:"result"`}
 if resp.StatusCode!=200{return nil,fmt.Errorf("sandbox request failed (HTTP %d)",resp.StatusCode)}
 if json.Unmarshal(data,&envelope)!=nil||!envelope.OK||len(envelope.Result)==0{return nil,errors.New("invalid sandbox response")}
 return envelope.Result,nil
}
type tool struct{
 Name string `json:"name"`
 Description string `json:"description"`
 InputSchema object `json:"inputSchema"`
}
func schema(props object,required ...string)object{
 if required==nil{required=[]string{}}
 return object{"type":"object","properties":props,"required":required,"additionalProperties":false}
}
func str()object{return object{"type":"string"}}
func integer(min,max int64)object{return object{"type":"integer","minimum":min,"maximum":max}}
func literal(v string)object{return object{"const":v}}
func planSchema()object{
 uid:=integer(1,9007199254740991)
 row,col:=integer(0,99),integer(0,7)
 text:=object{"type":"string","minLength":1,"maxLength":4096}
 steps:=[]object{
 schema(object{"op":literal("send_message"),"user_id":uid,"text":text},"op","user_id","text"),
 schema(object{"op":literal("expect_message"),"user_id":uid,"text":text,"timeout_ms":integer(0,2000)},"op","user_id","text"),
 schema(object{"op":literal("click_inline"),"row":row,"column":col},"op","row","column"),
 schema(object{"op":literal("press_reply"),"user_id":uid,"row":row,"column":col},"op","user_id","row","column"),
 }
 return schema(object{"version":object{"const":1},"steps":object{"type":"array","minItems":1,"maxItems":32,"items":object{"oneOf":steps}}},"version","steps")
}
func toolsList()[]tool{
 empty:=schema(object{})
 name:=schema(object{"name":object{"type":"string","pattern":"^[A-Za-z0-9_-]{1,64}$"}},"name")
 method:=str();count:=integer(1,100)
 faults:=schema(object{"method":method,"count":count,"kind":object{"enum":[]string{"error","delay","rate_limit"}},"status":object{"enum":[]int{500,503}},"delay_ms":integer(1,2000),"retry_after":integer(1,60)},"method","count","kind")
 list:=[]tool{
 {"health","Read local runtime readiness and protocol version.",empty},
 {"bots_list","List virtual bot profiles without credentials.",empty},
 {"bot_create","Create a synthetic bot and return its profile, without credentials.",schema(object{"first_name":str(),"username":str()},"first_name","username")},
 {"messages_list","Read selected bot history; optional chat ID. Returns an error if history exceeds response limit.",schema(object{"chat_id":object{"type":"integer","minimum":-9007199254740991,"maximum":9007199254740991}})},
 {"message_send","Inject a synthetic private user message in the selected bot.",schema(object{"user_id":integer(1,9007199254740991),"text":str()},"user_id","text")},
 {"scenario_validate","Validate a version-1 plan without executing it.",planSchema()},
 {"scenario_run","Execute a version-1 plan on the selected bot. Earlier successful steps remain on failure.",planSchema()},
 {"snapshot_list","List in-memory environment checkpoints.",empty},
 {"snapshot_create","Capture all bots; stop external clients and polling first.",name},
 {"snapshot_restore","Restore all bots with unchanged topology. Stop external clients first; rewinds offsets and clears fault/URL permissions.",name},
 {"snapshot_delete","Delete a named in-memory checkpoint.",name},
 {"fault_list","List pending selected bot fault rules.",empty},
 {"fault_set","Set a finite selected bot error, delay or rate-limit rule.",faults},
 {"fault_clear","Clear pending selected bot fault rules.",empty},
 }
 for i:=range list{
  if scopedTool(list[i].Name){
   props:=list[i].InputSchema["properties"].(object)
   copyProps:=object{}
   for k,v:=range props{copyProps[k]=v}
   copyProps["bot_id"]=integer(1,9007199254740991)
   copied:=object{}
   for k,v:=range list[i].InputSchema{copied[k]=v}
   copied["properties"]=copyProps
   list[i].InputSchema=copied
  }
 }
 return list
}
func scopedTool(name string)bool{
 switch name{case "messages_list","message_send","scenario_validate","scenario_run","fault_list","fault_set","fault_clear":return true}
 return false
}
func readOnlyTool(name string)bool{
 switch name{case "health","bots_list","messages_list","scenario_validate","snapshot_list","fault_list":return true}
 return false
}
func(c *client)availableTools()[]tool{
 list:=toolsList()
 if !c.readOnly{return list}
 result:=make([]tool,0,6)
 for _,t:=range list{if readOnlyTool(t.Name){result=append(result,t)}}
 return result
}
func(c *client)knownTool(name string)bool{for _,t:=range c.availableTools(){if t.Name==name{return true}};return false}
// Reject duplicate keys recursively before decoding into Go structs/maps.
// Limit nesting independently of the byte cap.
func uniqueJSON(raw []byte)bool{
 d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber()
 var walk func(int)bool
 walk=func(depth int)bool{
  if depth>32{return false}
  tok,err:=d.Token();if err!=nil{return false}
  switch tok{
  case json.Delim('{'):
   seen:=map[string]bool{}
   for d.More(){
    key,err:=d.Token();if err!=nil{return false}
    k,ok:=key.(string);if !ok||seen[k]{return false};seen[k]=true
    if !walk(depth+1){return false}
   }
   end,err:=d.Token();return err==nil&&end==json.Delim('}')
  case json.Delim('['):
   for d.More(){if !walk(depth+1){return false}}
   end,err:=d.Token();return err==nil&&end==json.Delim(']')
  default:return true
  }
 }
 if !walk(0){return false}
 _,err:=d.Token();return err==io.EOF
}
func decodeObject(raw json.RawMessage)(map[string]json.RawMessage,bool){
 var obj map[string]json.RawMessage
 if !uniqueJSON(raw)||json.Unmarshal(raw,&obj)!=nil||obj==nil{return nil,false}
 return obj,true
}
func rpcParams(raw json.RawMessage,allowed ...string)bool{
 if len(raw)==0{return true}
 p,ok:=decodeObject(raw)
 if !ok||!keysAllowed(p,append(allowed,"_meta")...){return false}
 if meta,ok:=p["_meta"];ok{if _,valid:=decodeObject(meta);!valid{return false}}
 return true
}
func validInitialize(raw json.RawMessage)bool{
 if !rpcParams(raw,"protocolVersion","capabilities","clientInfo"){return false}
 p,ok:=decodeObject(raw);if !ok{return false}
 var version string
 if json.Unmarshal(p["protocolVersion"],&version)!=nil||version==""{return false}
 if _,ok:=decodeObject(p["capabilities"]);!ok{return false}
 info,ok:=decodeObject(p["clientInfo"]);if !ok{return false}
 var name,clientVersion string
 return json.Unmarshal(info["name"],&name)==nil&&name!=""&&json.Unmarshal(info["version"],&clientVersion)==nil&&clientVersion!=""
}
func keysAllowed(args map[string]json.RawMessage,allowed ...string)bool{
 for k:=range args{found:=false;for _,v:=range allowed{if k==v{found=true;break}};if !found{return false}}
 return true
}
type publicBot struct{
 ID int64 `json:"id"`
 IsBot bool `json:"is_bot"`
 FirstName string `json:"first_name"`
 Username string `json:"username,omitempty"`
}
func(c *client)invoke(name string,raw json.RawMessage)(json.RawMessage,error){
 if len(raw)==0{raw=json.RawMessage("{}")}
 if !c.knownTool(name){return nil,errors.New("tool unavailable")}
 args,valid:=decodeObject(raw)
 if len(raw)>maxRequest||!valid{return nil,errors.New("invalid tool arguments")}
 base:="/sandbox/v1/"
 invalid:=errors.New("invalid tool arguments")
 if v,ok:=args["bot_id"];ok{
  var id int64
  if !scopedTool(name)||json.Unmarshal(v,&id)!=nil||id<1||id>9007199254740991{return nil,invalid}
  base+="bots/"+strconv.FormatInt(id,10)+"/"
  delete(args,"bot_id")
  var err error
  raw,err=json.Marshal(args);if err!=nil{return nil,invalid}
 }
 switch name{
 case "bots_list":
  if len(args)!=0{return nil,invalid}
  data,err:=c.request(base+"bots",nil);if err!=nil{return nil,err}
  var bots []publicBot
  if json.Unmarshal(data,&bots)!=nil||bots==nil{return nil,errors.New("invalid bot profile response")}
  return json.Marshal(bots)
 case "bot_create":
  if !keysAllowed(args,"first_name","username")||len(args)!=2{return nil,invalid}
  data,err:=c.request(base+"bots",raw);if err!=nil{return nil,err}
  var result struct{Bot publicBot `json:"bot"`}
  if json.Unmarshal(data,&result)!=nil||result.Bot.ID<1{return nil,errors.New("invalid bot profile response")}
  return json.Marshal(result.Bot)
 case "health","snapshot_list","fault_list","fault_clear":
  if len(args)!=0{return nil,invalid}
  switch name{case "health":return c.request("/health",nil);case "snapshot_list":return c.request(base+"snapshots",nil);case "fault_list":return c.request(base+"faults",nil);default:return c.request(base+"faults",json.RawMessage(`{"clear":true}`))}
 case "messages_list":
  if !keysAllowed(args,"chat_id"){return nil,invalid}
  path:=base+"messages"
  if v,ok:=args["chat_id"];ok{var id int64;if json.Unmarshal(v,&id)!=nil||id==0||id>9007199254740991||id< -9007199254740991{return nil,invalid};path+="?chat_id="+url.QueryEscape(strconv.FormatInt(id,10))}
  return c.request(path,nil)
 case "message_send":
  if !keysAllowed(args,"user_id","text")||len(args)!=2{return nil,invalid}
  var id int64;var text string
  if json.Unmarshal(args["user_id"],&id)!=nil||id<1||id>9007199254740991||json.Unmarshal(args["text"],&text)!=nil||text==""{return nil,invalid}
  return c.request(base+"messages",raw)
 case "scenario_validate","scenario_run":
  if !keysAllowed(args,"version","steps")||len(args)!=2{return nil,invalid}
  path:="scenarios/validate";if name=="scenario_run"{path="scenarios/run"};return c.request(base+path,raw)
 case "snapshot_create","snapshot_restore","snapshot_delete":
  if !keysAllowed(args,"name")||len(args)!=1{return nil,invalid}
  var value string;if json.Unmarshal(args["name"],&value)!=nil||value==""{return nil,invalid}
  action:=name[len("snapshot_"):]
  body,_:=json.Marshal(object{"name":value,"action":action})
  return c.request(base+"snapshots",body)
 case "fault_set":
  if !keysAllowed(args,"method","kind","count","status","delay_ms","retry_after"){return nil,invalid}
  return c.request(base+"faults",raw)
 }
 return nil,errors.New("unknown tool")
}
type rpcRequest struct{
 JSONRPC string `json:"jsonrpc"`
 ID json.RawMessage `json:"id"`
 Method string `json:"method"`
 Params json.RawMessage `json:"params"`
}
func rpcError(id json.RawMessage,code int,message string)object{
 if len(id)==0{id=json.RawMessage("null")}
 return object{"jsonrpc":"2.0","id":id,"error":object{"code":code,"message":message}}
}
func rpcResult(id json.RawMessage,value any)object{return object{"jsonrpc":"2.0","id":id,"result":value}}
func validID(id json.RawMessage)bool{
 if len(id)==0{return true}
 var v any;d:=json.NewDecoder(bytes.NewReader(id));d.UseNumber()
 if d.Decode(&v)!=nil{return false}
 switch v.(type){case string,json.Number:return true}
 return false
}
func toolResult(text string,failed bool)object{return object{"content":[]object{{"type":"text","text":text}},"isError":failed}}
func serve(in io.Reader,out io.Writer,c *client)error{
 scanner:=bufio.NewScanner(in);scanner.Buffer(make([]byte,4096),128<<10)
 encoder:=json.NewEncoder(out)
 initialized,ready:=false,false
 for scanner.Scan(){
  line:=scanner.Bytes();var r rpcRequest
  var response object
  if !json.Valid(line){response=rpcError(nil,-32700,"Parse error")
  }else if frame,ok:=decodeObject(line);!ok||!keysAllowed(frame,"jsonrpc","id","method","params")||json.Unmarshal(line,&r)!=nil||r.JSONRPC!="2.0"||r.Method==""||!validID(r.ID){response=rpcError(nil,-32600,"Invalid Request")
  }else if len(r.ID)==0{
   if r.Method=="notifications/initialized"&&initialized&&rpcParams(r.Params){ready=true}
   continue
  }else if r.Method=="initialize"{
   if initialized||!validInitialize(r.Params){response=rpcError(r.ID,-32602,"Invalid initialization")
   }else{initialized=true;response=rpcResult(r.ID,object{"protocolVersion":protocolVersion,"capabilities":object{"tools":object{}},"serverInfo":object{"name":"tg-sandbox","version":"0.0.0-alpha.0"}})}
  }else if r.Method=="ping"{if !rpcParams(r.Params){response=rpcError(r.ID,-32602,"Invalid params")}else{response=rpcResult(r.ID,object{})}
  }else if !ready{response=rpcError(r.ID,-32002,"Server not initialized")
  }else{
   switch r.Method{
   case "tools/list":if !rpcParams(r.Params){response=rpcError(r.ID,-32602,"Invalid params")}else{response=rpcResult(r.ID,object{"tools":c.availableTools()})}
   case "tools/call":
    var p struct{Name string `json:"name"`;Arguments json.RawMessage `json:"arguments"`}
    if !rpcParams(r.Params,"name","arguments")||json.Unmarshal(r.Params,&p)!=nil||!c.knownTool(p.Name){response=rpcError(r.ID,-32602,"Invalid tool name")
    }else{
     result,err:=c.invoke(p.Name,p.Arguments)
     if err!=nil{response=rpcResult(r.ID,toolResult(err.Error(),true))}else{response=rpcResult(r.ID,toolResult(string(result),false))}
    }
   default:response=rpcError(r.ID,-32601,"Method not found")
   }
  }
  if err:=encoder.Encode(response);err!=nil{return err}
 }
 return scanner.Err()
}
func main(){
 c,err:=newClient(os.Getenv("TG_SANDBOX_API_ROOT"),os.Getenv("TG_SANDBOX_CONTROL_KEY"))
 if err!=nil{fmt.Fprintln(os.Stderr,"TG Sandbox MCP: invalid local configuration");os.Exit(1)}
 switch os.Getenv("TG_SANDBOX_MCP_READ_ONLY"){case "","0":case "1":c.readOnly=true;default:fmt.Fprintln(os.Stderr,"TG Sandbox MCP: invalid read-only configuration");os.Exit(1)}
 if err=serve(os.Stdin,os.Stdout,c);err!=nil{fmt.Fprintln(os.Stderr,"TG Sandbox MCP: stdio transport failed");os.Exit(1)}
}
