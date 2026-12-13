package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

const paymentBalancePath="/sandbox/v1/payments/balance"
const paymentCheckoutPath="/sandbox/v1/payments/checkout"
func TestStarsCheckoutLifecycle(t *testing.T){
 db:=filepath.Join(t.TempDir(),"stars.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 uid:=createAccount(t,h,"Buyer")
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 control:=func(path,body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,path,body,want)}
 invoice:=fmt.Sprintf(`{"chat_id":%d,"title":"Test product","description":"Local only","payload":"order-1","currency":"XTR","provider_token":"","prices":[{"label":"Product","amount":25}]}`,uid)
 bot("sendInvoice",invoice,403)
 control("/sandbox/v1/messages",fmt.Sprintf(`{"user_id":%d,"text":"/start"}`,uid),200)
 bot("getUpdates",`{"offset":999,"allowed_updates":["pre_checkout_query","message"]}`,200)
 m:=bot("sendInvoice",invoice,200)["result"].(map[string]any)
 if m["invoice"].(map[string]any)["total_amount"]!=float64(25){t.Fatal(m)}
 checkout:=fmt.Sprintf(`{"user_id":%d,"message_id":%d}`,uid,int64(m["message_id"].(float64)))
 control(paymentCheckoutPath,checkout,403)
 if code,_:=call(t,h,"POST",paymentBalancePath,fmt.Sprintf(`{"user_id":%d,"balance":100}`,uid),"");code!=401{t.Fatal(code)}
 control(paymentBalancePath,fmt.Sprintf(`{"user_id":%d,"balance":100}`,uid),200)
 q:=control(paymentCheckoutPath,checkout,200)["result"].(map[string]any)
 qid:=q["id"].(string)
 if q["invoice_payload"]!="order-1"||q["currency"]!="XTR"||q["total_amount"]!=float64(25){t.Fatal(q)}
 control(paymentCheckoutPath,checkout,409)
 answer:=fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,qid)
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_payment BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 bot("answerPreCheckoutQuery",answer,503)
 if _,err=h.store.db.Exec("DROP TRIGGER reject_payment");err!=nil{t.Fatal(err)}
 bot("answerPreCheckoutQuery",answer,200)
 bot("answerPreCheckoutQuery",answer,400)
 updates:=bot("getUpdates",`{}`,200)["result"].([]any)
 if len(updates)!=2||updates[0].(map[string]any)["pre_checkout_query"]==nil{t.Fatal(updates)}
 paid:=updates[1].(map[string]any)["message"].(map[string]any)["successful_payment"].(map[string]any)
 if paid["invoice_payload"]!="order-1"||paid["total_amount"]!=float64(25)||paid["telegram_payment_charge_id"]==""{t.Fatal(paid)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 code,res:=call(t,h,"GET",fmt.Sprintf("%s?user_id=%d",paymentBalancePath,uid),"",controlKey)
 if code!=200||res["result"].(map[string]any)["balance"]!=float64(75){t.Fatal(code,res)}
 if bot("getMyStarBalance",`{}`,200)["result"].(map[string]any)["amount"]!=float64(25){t.Fatal("merchant balance")}
 control(paymentCheckoutPath,checkout,409)
}
func TestStarsRejectionAndSubscriptionFilter(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 control:=func(path,body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,path,body,want)}
 bot("sendInvoice",`{"chat_id":100001,"title":"Bad","description":"Bad","payload":"bad","currency":"USD","prices":[{"label":"Bad","amount":5}]}`,400)
 bot("sendInvoice",`{"chat_id":100001,"title":"Bad","description":"Bad","payload":"bad","currency":"XTR","prices":[{"label":"Bad","amount":0}]}`,400)
 control(paymentBalancePath,`{"user_id":100001,"balance":30}`,200)
 body:=`{"chat_id":100001,"title":"Test","description":"Test","payload":"order","currency":"XTR","prices":[{"label":"Product","amount":20}]}`
 m:=bot("sendInvoice",body,200)["result"].(map[string]any)
 checkout:=fmt.Sprintf(`{"user_id":100001,"message_id":%d}`,int64(m["message_id"].(float64)))
 bot("getUpdates",`{"allowed_updates":["message"]}`,200)
 control(paymentCheckoutPath,checkout,409)
 bot("getUpdates",`{"allowed_updates":["pre_checkout_query"]}`,200)
 q:=control(paymentCheckoutPath,checkout,200)["result"].(map[string]any)
 reject:=fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":false,"error_message":"Rejected locally"}`,q["id"])
 bot("answerPreCheckoutQuery",reject,200)
 code,res:=call(t,h,"GET",paymentBalancePath+"?user_id=100001","",controlKey)
 if code!=200||res["result"].(map[string]any)["balance"]!=float64(30){t.Fatal(code,res)}
 q=control(paymentCheckoutPath,checkout,200)["result"].(map[string]any)
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,q["id"]),200)
 if len(bot("getUpdates",`{}`,200)["result"].([]any))!=2{t.Fatal("successful_payment ignored filter")}
}
