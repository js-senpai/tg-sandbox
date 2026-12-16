package runtime

import (
 "fmt"
 "net/http"
 "time"
)

type RefundedPayment struct{
 Currency string `json:"currency"`
 TotalAmount int64 `json:"total_amount"`
 InvoicePayload string `json:"invoice_payload"`
 TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
 ProviderPaymentChargeID string `json:"provider_payment_charge_id,omitempty"`
}
func(s *server)paymentCharge(mid int64)string{return fmt.Sprintf("sandbox-charge-%d-%d",s.bot.ID,mid)}

// Receipt history is immutable and is the ledger. Startup checks that
// every paid/refunded invoice has precisely the expected receipts.
func(s *server)validPaymentReceipts()bool{
 records:=map[string]InvoiceRecord{}
 for mid,r:=range s.payments.Invoices{records[s.paymentCharge(mid)]=r}
 for charge,v:=range s.payments.Renewals{r:=s.payments.Invoices[v.InvoiceID];r.Status="paid";if v.Refunded{r.Status="refunded"};records[charge]=r}
 paid,refunded:=map[string]bool{},map[string]bool{}
 for _,m:=range s.messages{
  if m.SuccessfulPayment!=nil{
   p:=m.SuccessfulPayment;r,ok:=records[p.TelegramPaymentChargeID]
   if !ok||paid[p.TelegramPaymentChargeID]||m.Chat.ID!=r.UserID||m.From.ID!=r.UserID||p.Currency!="XTR"||p.TotalAmount!=r.Invoice.TotalAmount||p.InvoicePayload!=r.Payload||r.Status!="paid"&&r.Status!="refunded"{return false}
   if r.Period==0{if p.IsRecurring||p.IsFirstRecurring||p.SubscriptionExpirationDate!=0{return false}}else if v,renewal:=s.payments.Renewals[p.TelegramPaymentChargeID];renewal{if !p.IsRecurring||p.IsFirstRecurring||m.Date!=v.Date||p.SubscriptionExpirationDate!=v.Date+r.Period{return false}}else if !p.IsRecurring||!p.IsFirstRecurring||p.SubscriptionExpirationDate!=m.Date+r.Period{return false}
   paid[p.TelegramPaymentChargeID]=true
  }
  if m.RefundedPayment!=nil{
   p:=m.RefundedPayment;r,ok:=records[p.TelegramPaymentChargeID]
   if !ok||!paid[p.TelegramPaymentChargeID]||refunded[p.TelegramPaymentChargeID]||m.Chat.ID!=r.UserID||m.From.ID!=r.UserID||p.Currency!="XTR"||p.TotalAmount!=r.Invoice.TotalAmount||p.InvoicePayload!=r.Payload||r.Status!="refunded"{return false}
   refunded[p.TelegramPaymentChargeID]=true
  }
 }
 for id,r:=range records{if (r.Status=="paid"||r.Status=="refunded")!=paid[id]||(r.Status=="refunded")!=refunded[id]{return false}}
 return true
}

func(s *server)refundStarPayment(w http.ResponseWriter,p map[string]any){
 uid,ok:=intParam(p,"user_id",0);charge,chargeOK:=p["telegram_payment_charge_id"].(string)
 if !ok||uid<1||!chargeOK||charge==""||len(p)!=2{fail(w,400,"Bad Request: invalid refund parameters");return}
 s.mu.Lock();defer s.mu.Unlock()
 var mid int64;var record InvoiceRecord
 for id,r:=range s.payments.Invoices{if r.UserID==uid&&s.paymentCharge(id)==charge&&r.Status=="paid"{mid=id;record=r;break}}
 renewal,isRenewal:=s.payments.Renewals[charge]
 if mid==0&&isRenewal&&!renewal.Refunded{record=s.payments.Invoices[renewal.InvoiceID];if record.UserID==uid{mid=renewal.InvoiceID}}
 if mid==0{fail(w,400,"Bad Request: payment not refundable");return}
 amount:=record.Invoice.TotalAmount
 if s.payments.MerchantBalance<amount||s.payments.Balances[uid]>maxStars-amount||len(s.messages)>=10000||s.messageUpdates&&len(s.updates)>=10000{fail(w,429,"Sandbox refund capacity reached");return}
 before:=s.checkpoint()
 s.payments.MerchantBalance-=amount;s.payments.Balances[uid]+=amount
 if isRenewal{renewal.Refunded=true;s.payments.Renewals[charge]=renewal}else{record.Status="refunded";if record.Period>0{record.Ended=true;record.AutoRenew=false};s.payments.Invoices[mid]=record}
 account:=s.accounts[uid]
 m:=s.addMessage(account.User,account.chat(),"")
 if s.payments.Clock>0{m.Date=s.payments.Clock}
 m.RefundedPayment=&RefundedPayment{Currency:"XTR",TotalAmount:amount,InvoicePayload:record.Payload,TelegramPaymentChargeID:charge}
 s.messages[len(s.messages)-1]=m
 if s.messageUpdates{s.enqueue(Update{Message:&m})}
 if !s.commitState(w,before){return}
 send(w,200,true,"")
}
func(s *server)starTransactions(w http.ResponseWriter,p map[string]any){
 for k:=range p{if k!="offset"&&k!="limit"{fail(w,400,"Bad Request: unsupported transaction parameter");return}}
 offset,ok:=intParam(p,"offset",0);limit,valid:=intParam(p,"limit",100)
 if !ok||!valid||offset<0||limit<1||limit>100{fail(w,400,"Bad Request: invalid transaction pagination");return}
 s.mu.Lock();defer s.mu.Unlock()
 rows:=[]map[string]any{}
 for _,m:=range s.messages{
  var id,payload,direction string;var amount int64
  if r:=m.SuccessfulPayment;r!=nil{id=r.TelegramPaymentChargeID;payload=r.InvoicePayload;amount=r.TotalAmount;direction="source"}else if r:=m.RefundedPayment;r!=nil{id=r.TelegramPaymentChargeID;payload=r.InvoicePayload;amount=r.TotalAmount;direction="receiver"}else{continue}
  if offset>0{offset--;continue}
  rows=append(rows,map[string]any{"id":id,"amount":amount,"date":m.Date,direction:map[string]any{"type":"user","transaction_type":"invoice_payment","user":m.From,"invoice_payload":payload}})
  if int64(len(rows))>=limit{break}
 }
 send(w,200,map[string]any{"transactions":rows},"")
}

func(s *server)controlPaymentClock(w http.ResponseWriter,r *http.Request){
 if r.Method=="GET"{
  s.mu.Lock();defer s.mu.Unlock()
  now:=s.payments.Clock;if now==0{now=time.Now().Unix()}
  send(w,200,map[string]int64{"unix_time":now},"");return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{Advance int64 `json:"advance_seconds"`}
 if !strictJSON(w,r,&p)||p.Advance<1||p.Advance>31622400{fail(w,400,"Bad Request: invalid virtual clock advance");return}
 s.mu.Lock();defer s.mu.Unlock()
 now:=s.payments.Clock;if now==0{now=time.Now().Unix()}
 if now>253402300789-p.Advance{fail(w,400,"Bad Request: virtual clock overflow");return}
 snapshot:=s.capture();before:=&snapshot;now+=p.Advance;s.payments.Clock=now
 expired:=int64(0)
 for mid,record:=range s.payments.Invoices{
  if record.Status=="pending"&&(record.Deadline==0||record.Deadline<=now){
   record.Status="open";record.QueryID="";record.Deadline=0;s.payments.Invoices[mid]=record;expired++
  }
 }
 renewed,ended,ok:=s.renewSubscriptions(now)
 if !ok{s.restore(snapshot);fail(w,429,"Sandbox subscription renewal capacity reached");return}
 if s.store==nil{before=nil}
 if !s.commitState(w,before){return}
 send(w,200,map[string]int64{"unix_time":now,"expired_checkouts":expired,"renewed_subscriptions":renewed,"ended_subscriptions":ended},"")
}
