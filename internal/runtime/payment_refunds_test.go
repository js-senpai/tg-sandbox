package runtime

import (
 "fmt"
 "path/filepath"
 "testing"
)

const paymentClockPath="/sandbox/v1/payments/clock"
func TestStarsRefundAndTransactions(t *testing.T){
 db:=filepath.Join(t.TempDir(),"refund.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 control:=func(path,body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,path,body,want)}
 control(paymentBalancePath,`{"user_id":100001,"balance":100}`,200)
 m:=bot("sendInvoice",`{"chat_id":100001,"title":"Test","description":"Local","payload":"refund-order","currency":"XTR","prices":[{"label":"Product","amount":25}]}`,200)["result"].(map[string]any)
 mid:=int64(m["message_id"].(float64))
 checkout:=fmt.Sprintf(`{"user_id":100001,"message_id":%d}`,mid)
 q:=control(paymentCheckoutPath,checkout,200)["result"].(map[string]any)
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,q["id"]),200)
 updates:=bot("getUpdates",`{}`,200)["result"].([]any)
 charge:=updates[1].(map[string]any)["message"].(map[string]any)["successful_payment"].(map[string]any)["telegram_payment_charge_id"].(string)
 refund:=fmt.Sprintf(`{"user_id":100001,"telegram_payment_charge_id":%q}`,charge)
 wrong:=createAccount(t,h,"Other")
 bot("refundStarPayment",fmt.Sprintf(`{"user_id":%d,"telegram_payment_charge_id":%q}`,wrong,charge),400)
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_refund BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 bot("refundStarPayment",refund,503)
 if h.payments.MerchantBalance!=25||h.payments.Balances[100001]!=75||len(h.updates)!=2{t.Fatal("partial refund")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_refund");err!=nil{t.Fatal(err)}
 bot("refundStarPayment",refund,200)
 bot("refundStarPayment",refund,400)
 control(paymentCheckoutPath,checkout,409)
 if h.payments.MerchantBalance!=0||h.payments.Balances[100001]!=100{t.Fatal("refund balance")}
 u:=bot("getUpdates",`{}`,200)["result"].([]any)
 receipt:=u[2].(map[string]any)["message"].(map[string]any)
 if receipt["refunded_payment"].(map[string]any)["telegram_payment_charge_id"]!=charge{t.Fatal(receipt)}
 bot("deleteMessage",fmt.Sprintf(`{"chat_id":100001,"message_id":%d}`,int64(receipt["message_id"].(float64))),400)
 tx:=bot("getStarTransactions",`{}`,200)["result"].(map[string]any)["transactions"].([]any)
 if len(tx)!=2{t.Fatal(tx)}
 in,out:=tx[0].(map[string]any),tx[1].(map[string]any)
 if in["id"]!=charge||out["id"]!=charge||in["source"]==nil||out["receiver"]==nil||in["amount"]!=float64(25)||out["amount"]!=float64(25){t.Fatal(tx)}
 page:=bot("getStarTransactions",`{"offset":1,"limit":1}`,200)["result"].(map[string]any)["transactions"].([]any)
 if len(page)!=1||page[0].(map[string]any)["receiver"]==nil{t.Fatal(page)}
 bot("getStarTransactions",`{"offset":-1}`,400)
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer h.Close()
 bot("refundStarPayment",refund,400)
 if len(bot("getStarTransactions",`{}`,200)["result"].(map[string]any)["transactions"].([]any))!=2{t.Fatal("lost ledger")}
}

func TestStarsVirtualCheckoutExpiry(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 control:=func(path,body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,path,body,want)}
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 control(paymentBalancePath,`{"user_id":100001,"balance":50}`,200)
 m:=bot("sendInvoice",`{"chat_id":100001,"title":"Test","description":"Local","payload":"expiry-order","currency":"XTR","prices":[{"label":"Product","amount":40}]}`,200)["result"].(map[string]any)
 checkout:=fmt.Sprintf(`{"user_id":100001,"message_id":%d}`,int64(m["message_id"].(float64)))
 q:=control(paymentCheckoutPath,checkout,200)["result"].(map[string]any)
 control(paymentClockPath,`{"advance_seconds":9}`,200)
 control(paymentCheckoutPath,checkout,409)
 control(paymentClockPath,`{"advance_seconds":1}`,200)
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,q["id"]),400)
 if h.reservedStars(100001)!=0||h.payments.Balances[100001]!=50{t.Fatal("expiry funds")}
 q2:=control(paymentCheckoutPath,checkout,200)["result"].(map[string]any)
 if q2["id"]==q["id"]{t.Fatal("reused query")}
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,q2["id"]),200)
 if h.payments.MerchantBalance!=40{t.Fatal("retry settlement")}
}
