package runtime
import("fmt";"path/filepath";"testing")
func TestStarsRecurringSubscription(t *testing.T){
 db:=filepath.Join(t.TempDir(),"subscriptions.sqlite")
 h,err:=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)};defer func(){h.Close()}()
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 control:=func(path,body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,path,body,want)}
 invoice:=func(period,amount int)string{return fmt.Sprintf(`{"title":"Membership","description":"Local subscription","payload":"monthly","currency":"XTR","subscription_period":%d,"prices":[{"label":"Month","amount":%d}]}`,period,amount)}
 bot("createInvoiceLink",invoice(1,10),400)
 bot("createInvoiceLink",invoice(2592000,10001),400)
 link:=bot("createInvoiceLink",invoice(2592000,10),200)["result"].(string)
 control(paymentBalancePath,`{"user_id":100001,"balance":35}`,200)
 q:=control("/sandbox/v1/payments/link-checkout",fmt.Sprintf(`{"user_id":100001,"link":%q}`,link),200)["result"].(map[string]any)["pre_checkout_query"].(map[string]any)
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,q["id"]),200)
 first:=h.messages[len(h.messages)-1].SuccessfulPayment
 if first==nil{t.Fatal("missing first receipt")}
 charge:=first.TelegramPaymentChargeID
 updates:=bot("getUpdates",`{}`,200)["result"].([]any)
 receipt:=updates[len(updates)-1].(map[string]any)["message"].(map[string]any)["successful_payment"].(map[string]any)
 expiry:=receipt["subscription_expiration_date"]
 if receipt["is_recurring"]!=true||receipt["is_first_recurring"]!=true||expiry!=float64(h.payments.Clock+2592000){t.Fatal(receipt)}
 control(paymentClockPath,`{"advance_seconds":2591999}`,200)
 if h.payments.MerchantBalance!=10{t.Fatal("early renewal")}
 if _,err=h.store.db.Exec("CREATE TRIGGER reject_renew BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END");err!=nil{t.Fatal(err)}
 control(paymentClockPath,`{"advance_seconds":1}`,503)
 if h.payments.MerchantBalance!=10||h.payments.Balances[100001]!=25{t.Fatal("partial renewal")}
 if _,err=h.store.db.Exec("DROP TRIGGER reject_renew");err!=nil{t.Fatal(err)}
 control(paymentClockPath,`{"advance_seconds":1}`,200)
 if h.payments.MerchantBalance!=20||h.payments.Balances[100001]!=15{t.Fatal("renewal balance")}
 renewal:=h.messages[len(h.messages)-1].SuccessfulPayment
 if renewal==nil||renewal.TelegramPaymentChargeID==charge{t.Fatal("renewal receipt")}
 renewalCharge:=renewal.TelegramPaymentChargeID
 updates=bot("getUpdates",`{}`,200)["result"].([]any)
 receipt=updates[len(updates)-1].(map[string]any)["message"].(map[string]any)["successful_payment"].(map[string]any)
 if receipt["is_recurring"]!=true||receipt["is_first_recurring"]!=nil||receipt["subscription_expiration_date"]!=expiry.(float64)+2592000{t.Fatal(receipt)}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
 refund:=fmt.Sprintf(`{"user_id":100001,"telegram_payment_charge_id":%q}`,renewalCharge)
 bot("refundStarPayment",refund,200);bot("refundStarPayment",refund,400)
 cancel:=fmt.Sprintf(`{"user_id":100001,"telegram_payment_charge_id":%q,"is_canceled":true}`,charge)
 bot("editUserStarSubscription",cancel,200)
 control(paymentClockPath,`{"advance_seconds":2592000}`,200)
 if h.payments.MerchantBalance!=10||h.payments.Balances[100001]!=25{t.Fatal("cancelled subscription renewed")}
 if err=h.Close();err!=nil{t.Fatal(err)}
 h,err=Open(db,"123456:local_test",controlKey);if err!=nil{t.Fatal(err)}
}
