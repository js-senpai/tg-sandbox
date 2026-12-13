package runtime

import (
 "fmt"
 "net/http"
)

const subscriptionPeriod int64=2592000
const maxSubscriptionTime int64=253402300789

type RenewalRecord struct{
 InvoiceID int64 `json:"invoice_id"`
 Date int64 `json:"date"`
 Refunded bool `json:"refunded,omitempty"`
}
func validSubscriptionPeriod(period,amount int64)bool{return period==0||period==subscriptionPeriod&&amount<=10000}
func(s *server)renewalCharge(mid,date int64)string{return fmt.Sprintf("sandbox-renewal-%d-%d-%d",s.bot.ID,mid,date)}
func(s *server)validSubscriptions()(int64,bool){
 var total int64
 if len(s.payments.Renewals)>maxPaymentRecords{return 0,false}
 for _,r:=range s.payments.Invoices{
  if !validSubscriptionPeriod(r.Period,r.Invoice.TotalAmount){return 0,false}
  if r.Period==0{if r.Expires!=0||r.AutoRenew||r.BotCanceled||r.Ended{return 0,false};continue}
  if r.Link==""{return 0,false}
  if r.Status=="open"||r.Status=="pending"{if r.Expires!=0||r.AutoRenew||r.BotCanceled||r.Ended{return 0,false};continue}
  if r.Expires<r.Period||r.Expires>maxSubscriptionTime||r.AutoRenew&&(r.BotCanceled||r.Ended)||r.Status=="refunded"&&!r.Ended||!r.Ended&&r.Expires<=s.payments.Clock{return 0,false}
 }
 for charge,v:=range s.payments.Renewals{
  r,ok:=s.payments.Invoices[v.InvoiceID]
  if !ok||r.Period!=subscriptionPeriod||r.Status!="paid"&&r.Status!="refunded"||v.Date<1||v.Date>s.payments.Clock||v.Date>r.Expires-r.Period||charge!=s.renewalCharge(v.InvoiceID,v.Date){return 0,false}
  if !v.Refunded{total+=r.Invoice.TotalAmount}
 }
 return total,true
}
// Process due periods in chronological order, breaking ties by invoice ID.
// No wall-clock job and no external network; the caller advances virtual time.
func(s *server)renewSubscriptions(now int64)(renewed,ended int64,ok bool){
 for{
  var mid int64;var r InvoiceRecord
  for id,v:=range s.payments.Invoices{if v.Period>0&&v.Status=="paid"&&!v.Ended&&v.Expires<=now&&(mid==0||v.Expires<r.Expires||v.Expires==r.Expires&&id<mid){mid=id;r=v}}
  if mid==0{return renewed,ended,true}
  account:=s.accounts[r.UserID];amount:=r.Invoice.TotalAmount
  if !r.AutoRenew||r.BotCanceled||account.Blocked||!account.Started||s.payments.Balances[r.UserID]-s.reservedStars(r.UserID)<amount{
   r.Ended=true;r.AutoRenew=false;s.payments.Invoices[mid]=r;ended++;continue
  }
  if r.Expires>maxSubscriptionTime-r.Period||len(s.payments.Renewals)>=maxPaymentRecords||s.payments.MerchantBalance>maxStars-amount||len(s.messages)>=10000||s.messageUpdates&&len(s.updates)>=10000{return 0,0,false}
  date:=r.Expires;charge:=s.renewalCharge(mid,date)
  if s.payments.Renewals==nil{s.payments.Renewals=map[string]RenewalRecord{}}
  if _,exists:=s.payments.Renewals[charge];exists{return 0,0,false}
  s.payments.Renewals[charge]=RenewalRecord{InvoiceID:mid,Date:date}
  s.payments.Balances[r.UserID]-=amount;s.payments.MerchantBalance+=amount
  r.Expires+=r.Period;s.payments.Invoices[mid]=r
  payment:=SuccessfulPayment{Currency:"XTR",TotalAmount:amount,InvoicePayload:r.Payload,TelegramPaymentChargeID:charge,IsRecurring:true,SubscriptionExpirationDate:r.Expires}
  m:=s.addMessage(account.User,account.chat(),"");m.Date=date;m.SuccessfulPayment=&payment;s.messages[len(s.messages)-1]=m
  if s.messageUpdates{s.enqueue(Update{Message:&m})}
  renewed++
 }
}
func(s *server)findSubscription(uid int64,charge string)(int64,InvoiceRecord){
 for mid,r:=range s.payments.Invoices{if r.UserID==uid&&r.Period>0&&r.Status=="paid"&&s.paymentCharge(mid)==charge{return mid,r}}
 return 0,InvoiceRecord{}
}
func(s *server)editStarSubscription(w http.ResponseWriter,p map[string]any){
 uid,ok:=intParam(p,"user_id",0);charge,chargeOK:=p["telegram_payment_charge_id"].(string);cancel,valid:=boolParam(p,"is_canceled")
 if !ok||uid<1||!chargeOK||charge==""||!valid||len(p)!=3||p["is_canceled"]==nil{fail(w,400,"Bad Request: invalid subscription parameters");return}
 s.mu.Lock();defer s.mu.Unlock()
 mid,r:=s.findSubscription(uid,charge)
 if mid==0||r.Ended{fail(w,400,"Bad Request: active subscription not found");return}
 before:=s.checkpoint();r.BotCanceled=cancel;if cancel{r.AutoRenew=false};s.payments.Invoices[mid]=r
 if !s.commitState(w,before){return};send(w,200,true,"")
}
func(s *server)controlSubscription(w http.ResponseWriter,req *http.Request){
 if req.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{UserID int64 `json:"user_id"`;Charge string `json:"telegram_payment_charge_id"`;AutoRenew *bool `json:"auto_renew"`}
 if !strictJSON(w,req,&p)||p.UserID<1||p.Charge==""{fail(w,400,"Bad Request: invalid subscription query");return}
 s.mu.Lock();defer s.mu.Unlock()
 mid,r:=s.findSubscription(p.UserID,p.Charge)
 if mid==0{fail(w,400,"Bad Request: subscription not found");return}
 if p.AutoRenew!=nil{
  if r.Ended||*p.AutoRenew&&r.BotCanceled{fail(w,409,"Conflict: subscription cannot be re-enabled");return}
  before:=s.checkpoint();r.AutoRenew=*p.AutoRenew;s.payments.Invoices[mid]=r
  if !s.commitState(w,before){return}
 }
 send(w,200,map[string]any{"user_id":r.UserID,"telegram_payment_charge_id":p.Charge,"subscription_period":r.Period,"expires_at":r.Expires,"auto_renew":r.AutoRenew,"bot_canceled":r.BotCanceled,"ended":r.Ended},"")
}
