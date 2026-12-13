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

func TestStarsSubscriptionControlsAndIsolation(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 bot:=func(method,body string,want int)map[string]any{t.Helper();code,res:=call(t,h,"POST",botPath+method,body,"");if code!=want{t.Fatal(method,code,res,want)};return res}
 control:=func(path,body string,want int)map[string]any{t.Helper();return sharedGroupPost(t,h,path,body,want)}
 link:=bot("createInvoiceLink",`{"title":"Membership","description":"Local","payload":"monthly","currency":"XTR","subscription_period":2592000,"prices":[{"label":"Month","amount":10}]}`,200)["result"].(string)
 control(paymentBalancePath,`{"user_id":100001,"balance":25}`,200)
 q:=control("/sandbox/v1/payments/link-checkout",fmt.Sprintf(`{"user_id":100001,"link":%q}`,link),200)["result"].(map[string]any)["pre_checkout_query"].(map[string]any)
 bot("answerPreCheckoutQuery",fmt.Sprintf(`{"pre_checkout_query_id":%q,"ok":true}`,q["id"]),200)
 charge:=h.messages[len(h.messages)-1].SuccessfulPayment.TelegramPaymentChargeID
 path:="/sandbox/v1/payments/subscription"
 read:=fmt.Sprintf(`{"user_id":100001,"telegram_payment_charge_id":%q}`,charge)
 enable:=fmt.Sprintf(`{"user_id":100001,"telegram_payment_charge_id":%q,"auto_renew":true}`,charge)
 edit:=func(cancel bool){bot("editUserStarSubscription",fmt.Sprintf(`{"user_id":100001,"telegram_payment_charge_id":%q,"is_canceled":%t}`,charge,cancel),200)}
 if code,_:=call(t,h,"POST",path,read,"");code!=401{t.Fatal(code)}
 child,_:=addBot(t,h,"Other","subscription_other_bot")
 control(fmt.Sprintf("/sandbox/v1/bots/%d/payments/subscription",child),read,400)
 edit(true);control(path,enable,409);edit(false)
 if control(path,read,200)["result"].(map[string]any)["auto_renew"]!=false{t.Fatal("restored implicitly")}
 control(path,enable,200)
 bot("getUpdates",`{"offset":999,"allowed_updates":["pre_checkout_query"]}`,200)
 if control(paymentClockPath,`{"advance_seconds":2592000}`,200)["result"].(map[string]any)["renewed_subscriptions"]!=float64(1){t.Fatal("renewal")}
 if len(bot("getUpdates",`{}`,200)["result"].([]any))!=0{t.Fatal("ignored message filter")}
 if control(paymentClockPath,`{"advance_seconds":2592000}`,200)["result"].(map[string]any)["ended_subscriptions"]!=float64(1){t.Fatal("expiry")}
 control(path,enable,409)
 if h.payments.Balances[100001]!=5||!h.validPayments(){t.Fatal("ledger")}
}
