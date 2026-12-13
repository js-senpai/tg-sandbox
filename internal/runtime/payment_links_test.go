package runtime
import (
 "fmt"
 "path/filepath"
 "testing"
)
func TestLocalInvoiceLinks(t *testing.T){
 h,err:=Open(filepath.Join(t.TempDir(),"links.sqlite"),"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 body:=`{"title":"Link item","description":"Local","payload":"link-order","currency":"XTR","prices":[{"label":"Item","amount":25}]}`
 link:=bot("createInvoiceLink",body,200)["result"].(string)
 if link!="https://tg-sandbox.invalid/invoice/123456-1"{t.Fatal(link)}
 path:="/sandbox/v1/payments/link-checkout"
 args:=fmt.Sprintf(`{"user_id":100001,"link":%q,"app_url":"http://127.0.0.1:3000/app"}`,link)
 sharedGroupPost(t,h,path,args,403)
 sharedGroupPost(t,h,miniAllowPath,`{"url":"http://127.0.0.1:3000/app"}`,200)
 sharedGroupPost(t,h,path,args,403)
 if len(h.messages)!=0{t.Fatal("failed checkout created invoice")}
 sharedGroupPost(t,h,paymentBalancePath,`{"user_id":100001,"balance":100}`,200)
 res:=sharedGroupPost(t,h,path,args,200)["result"].(map[string]any)
 mid:=int64(res["message_id"].(float64))
 q:=res["pre_checkout_query"].(map[string]any)["id"].(string)
 status:=func(qid string,want string){t.Helper();b:=fmt.Sprintf(`{"user_id":100001,"message_id":%d,"query_id":%q,"app_url":"http://127.0.0.1:3000/app"}`,mid,qid);r:=sharedGroupPost(t,h,"/sandbox/v1/payments/link-status",b,200)["result"].(map[string]any);if r["status"]!=want{t.Fatal(r,want)}}
 status(q,"pending")
 sharedGroupPost(t,h,path,args,409)
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":false,"error_message":"Rejected"}`,q),200)
 status(q,"failed")
 again:=sharedGroupPost(t,h,path,args,200)["result"].(map[string]any)
 if again["message_id"]!=float64(mid){t.Fatal("duplicate invoice")}
 next:=again["pre_checkout_query"].(map[string]any)["id"].(string)
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,next),200)
 status(next,"paid");status(q,"failed")
 sharedGroupPost(t,h,path,args,409)
 child,_:=addBot(t,h,"Other","other_link_bot")
 sharedGroupPost(t,h,fmt.Sprintf("/sandbox/v1/bots/%d/payments/link-checkout",child),fmt.Sprintf(`{"user_id":100001,"link":%q}`,link),400)
}
