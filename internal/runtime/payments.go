package runtime

import (
 "fmt"
 "net/http"
 "strings"
 "time"
 "unicode/utf8"
)

const maxStars int64=1000000000
const maxPaymentRecords=1000

type Invoice struct{
 Title string `json:"title"`
 Description string `json:"description"`
 StartParameter string `json:"start_parameter"`
 Currency string `json:"currency"`
 TotalAmount int64 `json:"total_amount"`
}
type SuccessfulPayment struct{
 Currency string `json:"currency"`
 TotalAmount int64 `json:"total_amount"`
 InvoicePayload string `json:"invoice_payload"`
 TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
 ProviderPaymentChargeID string `json:"provider_payment_charge_id"`
 SubscriptionExpirationDate int64 `json:"subscription_expiration_date,omitempty"`
 IsRecurring bool `json:"is_recurring,omitempty"`
 IsFirstRecurring bool `json:"is_first_recurring,omitempty"`
}
type PreCheckoutQuery struct{
 ID string `json:"id"`
 From User `json:"from"`
 Currency string `json:"currency"`
 TotalAmount int64 `json:"total_amount"`
 InvoicePayload string `json:"invoice_payload"`
}
type InvoiceRecord struct{
 UserID int64 `json:"user_id"`
 Invoice Invoice `json:"invoice"`
 Payload string `json:"payload"`
 Status string `json:"status"`
 QueryID string `json:"query_id,omitempty"`
 Deadline int64 `json:"deadline,omitempty"`
 Link string `json:"link,omitempty"`
 Period int64 `json:"subscription_period,omitempty"`
 Expires int64 `json:"subscription_expires,omitempty"`
 BotCanceled bool `json:"bot_canceled,omitempty"`
 AutoRenew bool `json:"auto_renew,omitempty"`
 Ended bool `json:"subscription_ended,omitempty"`
}
type PaymentState struct{
 Balances map[int64]int64 `json:"balances,omitempty"`
 Invoices map[int64]InvoiceRecord `json:"invoices,omitempty"`
 MerchantBalance int64 `json:"merchant_balance,omitempty"`
 NextQuery int64 `json:"next_query,omitempty"`
 Clock int64 `json:"clock,omitempty"`
 Links map[string]InvoiceTemplate `json:"links,omitempty"`
 NextLink int64 `json:"next_link,omitempty"`
 Renewals map[string]RenewalRecord `json:"renewals,omitempty"`
}
func clonePayments(p PaymentState)PaymentState{
 out:=p;out.Balances=make(map[int64]int64,len(p.Balances));out.Invoices=make(map[int64]InvoiceRecord,len(p.Invoices))
 for k,v:=range p.Balances{out.Balances[k]=v};for k,v:=range p.Invoices{out.Invoices[k]=v}
 out.Links=make(map[string]InvoiceTemplate,len(p.Links));for k,v:=range p.Links{out.Links[k]=v}
 out.Renewals=make(map[string]RenewalRecord,len(p.Renewals));for k,v:=range p.Renewals{out.Renewals[k]=v}
 return out
}
func paymentText(v string,max int)bool{return utf8.ValidString(v)&&strings.TrimSpace(v)!=""&&utf8.RuneCountInString(v)<=max}
func validInvoice(i Invoice,payload string)bool{
 return i.Currency=="XTR"&&i.TotalAmount>0&&i.TotalAmount<=maxStars&&paymentText(i.Title,32)&&paymentText(i.Description,255)&&utf8.ValidString(payload)&&len(payload)>=1&&len(payload)<=128&&miniAppStartParam.MatchString(i.StartParameter)&&len(i.StartParameter)<=64
}
func(s *server)reservedStars(uid int64)int64{
 var total int64
 for _,r:=range s.payments.Invoices{if r.UserID==uid&&r.Status=="pending"{total+=r.Invoice.TotalAmount}}
 return total
}
func(s *server)validPayments()bool{
 p:=s.payments
 if len(p.Invoices)>maxPaymentRecords||p.NextQuery<0||p.Clock<0||p.Clock>253402300789||p.MerchantBalance<0||p.MerchantBalance>maxStars{return false}
 var paid int64
 queries:=map[string]bool{}
 for uid,v:=range p.Balances{if _,ok:=s.accounts[uid];!ok||v<0||v>maxStars||s.reservedStars(uid)>v{return false}}
 for id,r:=range p.Invoices{
  if _,ok:=s.accounts[r.UserID];!ok||id<1||!validInvoice(r.Invoice,r.Payload){return false}
  index:=s.messageIndex(r.UserID,id);if index<0||s.messages[index].Invoice==nil||*s.messages[index].Invoice!=r.Invoice{return false}
  switch r.Status{
  case "open":if r.QueryID!=""||r.Deadline!=0{return false}
  case "pending","paid","refunded":
   if r.QueryID==""||queries[r.QueryID]{return false};queries[r.QueryID]=true
   if r.Status=="pending"{if s.reservedStars(r.UserID)>p.Balances[r.UserID]||r.Deadline!=0&&(p.Clock==0||r.Deadline<=p.Clock||r.Deadline-p.Clock>10){return false}}else if r.Deadline!=0{return false}
   if r.Status=="paid"{paid+=r.Invoice.TotalAmount}
  default:return false
  }
 }
 renewalPaid,ok:=s.validSubscriptions()
 return ok&&paid+renewalPaid==p.MerchantBalance&&s.validPaymentReceipts()&&s.validInvoiceLinks()
}
func(s *server)paymentBotMethod(w http.ResponseWriter,r *http.Request,method string){
 p,err:=params(w,r)
 if err!=nil{fail(w,400,"Bad Request: invalid payment parameters");return}
 switch method{
 case "sendInvoice":s.sendInvoice(w,p)
 case "createInvoiceLink":s.createInvoiceLink(w,p)
 case "answerPreCheckoutQuery":s.answerPreCheckout(w,p)
 case "editUserStarSubscription":s.editStarSubscription(w,p)
 case "refundStarPayment":s.refundStarPayment(w,p)
 case "getStarTransactions":s.starTransactions(w,p)
 case "getMyStarBalance":
  if len(p)!=0{fail(w,400,"Bad Request: unsupported balance parameters");return}
  s.mu.Lock();defer s.mu.Unlock();send(w,200,map[string]int64{"amount":s.payments.MerchantBalance},"")
 }
}
func(s *server)sendInvoice(w http.ResponseWriter,p map[string]any){
 for k:=range p{switch k{case "chat_id","title","description","payload","currency","prices","provider_token","start_parameter":default:fail(w,400,"Bad Request: unsupported invoice parameter");return}}
 uid,ok:=intParam(p,"chat_id",0)
 invoice,payload,valid:=parseStarsTemplate(p)
 if !ok||uid<1||!valid{fail(w,400,"Bad Request: invalid Stars invoice");return}
 s.mu.Lock();defer s.mu.Unlock()
 account,exists:=s.accounts[uid]
 if !exists{fail(w,400,"Bad Request: chat not found");return}
 if !account.Started||account.Blocked{fail(w,403,"Forbidden: bot cannot message virtual user");return}
 if len(s.messages)>=10000||len(s.payments.Invoices)>=maxPaymentRecords{fail(w,429,"Sandbox invoice capacity reached");return}
 before:=s.checkpoint()
 m:=s.addMessage(s.effectiveBot(""),account.chat(),"")
 m.Invoice=&invoice;s.messages[len(s.messages)-1]=m
 if s.payments.Invoices==nil{s.payments.Invoices=map[int64]InvoiceRecord{}}
 s.payments.Invoices[m.ID]=InvoiceRecord{UserID:uid,Invoice:invoice,Payload:payload,Status:"open"}
 if !s.commitState(w,before){return}
 send(w,200,m,"")
}
func(s *server)controlPayments(w http.ResponseWriter,r *http.Request){
 if r.URL.Path=="/sandbox/v1/payments/link-checkout"||r.URL.Path=="/sandbox/v1/payments/link-status"{s.controlInvoiceLink(w,r);return}
 if r.URL.Path=="/sandbox/v1/payments/subscription"{s.controlSubscription(w,r);return}
 if r.URL.Path=="/sandbox/v1/payments/clock"{s.controlPaymentClock(w,r);return}
 if r.URL.Path=="/sandbox/v1/payments/balance"{
  var uid,balance int64
  if r.Method=="GET"{
   p,err:=params(w,r);var ok bool;uid,ok=intParam(p,"user_id",0)
   if err!=nil||!ok||uid<1||len(p)!=1{fail(w,400,"Bad Request: invalid balance user");return}
  }else if r.Method=="POST"{
   var p struct{UserID int64 `json:"user_id"`;Balance *int64 `json:"balance"`}
   if !strictJSON(w,r,&p)||p.UserID<1||p.Balance==nil||*p.Balance<0||*p.Balance>maxStars{fail(w,400,"Bad Request: invalid virtual Stars balance");return}
   uid=p.UserID;balance=*p.Balance
  }else{fail(w,405,"Method not allowed");return}
  s.mu.Lock();defer s.mu.Unlock()
  if _,ok:=s.accounts[uid];!ok{fail(w,400,"Bad Request: virtual user not found");return}
  reserved:=s.reservedStars(uid)
  if r.Method=="POST"{
   if balance<reserved{fail(w,409,"Conflict: balance below pending reservations");return}
   before:=s.checkpoint()
   if s.payments.Balances==nil{s.payments.Balances=map[int64]int64{}}
   s.payments.Balances[uid]=balance
   if !s.commitState(w,before){return}
  }
  send(w,200,map[string]int64{"user_id":uid,"balance":s.payments.Balances[uid],"reserved":reserved,"available":s.payments.Balances[uid]-reserved},"");return
 }
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{UserID int64 `json:"user_id"`;MessageID int64 `json:"message_id"`}
 if !strictJSON(w,r,&p)||p.UserID<1||p.MessageID<1{fail(w,400,"Bad Request: invalid checkout");return}
 s.mu.Lock();defer s.mu.Unlock()
 record,ok:=s.payments.Invoices[p.MessageID]
 account,exists:=s.accounts[p.UserID]
 if !ok||!exists||record.UserID!=p.UserID{fail(w,400,"Bad Request: invoice not found");return}
 if record.Status!="open"||s.preCheckoutUpdatesDisabled{fail(w,409,"Conflict: invoice unavailable or pre-checkout not subscribed");return}
 if !account.Started||account.Blocked||s.payments.Balances[p.UserID]-s.reservedStars(p.UserID)<record.Invoice.TotalAmount{fail(w,403,"Forbidden: insufficient virtual balance or unavailable user");return}
 if len(s.updates)>=10000||s.payments.NextQuery>=1<<53-1{fail(w,429,"Sandbox checkout capacity reached");return}
 before:=s.checkpoint()
 if s.payments.Clock==0{s.payments.Clock=time.Now().Unix()}
 s.payments.NextQuery++
 q:=PreCheckoutQuery{ID:fmt.Sprintf("sandbox-checkout-%d-%d",s.bot.ID,s.payments.NextQuery),From:account.User,Currency:"XTR",TotalAmount:record.Invoice.TotalAmount,InvoicePayload:record.Payload}
 record.Status="pending";record.QueryID=q.ID;record.Deadline=s.payments.Clock+10;s.payments.Invoices[p.MessageID]=record
 s.enqueue(Update{PreCheckoutQuery:&q})
 if !s.commitState(w,before){return}
 send(w,200,q,"")
}
func(s *server)answerPreCheckout(w http.ResponseWriter,p map[string]any){
 for k:=range p{if k!="pre_checkout_query_id"&&k!="ok"&&k!="error_message"{fail(w,400,"Bad Request: unsupported checkout parameter");return}}
 id,_:=p["pre_checkout_query_id"].(string);approve,valid:=boolParam(p,"ok");_,hasOK:=p["ok"]
 errorMessage,hasError:=p["error_message"]
 if id==""||!valid||!hasOK||approve&&hasError{fail(w,400,"Bad Request: invalid checkout answer");return}
 if !approve{v,ok:=errorMessage.(string);if !ok||!paymentText(v,256){fail(w,400,"Bad Request: rejection requires error message");return}}
 s.mu.Lock();defer s.mu.Unlock()
 var mid int64;var record InvoiceRecord
 for k,r:=range s.payments.Invoices{if r.QueryID==id&&r.Status=="pending"{mid=k;record=r;break}}
 if mid==0{fail(w,400,"Bad Request: checkout query is not pending");return}
 if !approve{
  before:=s.checkpoint();record.Status="open";record.QueryID="";record.Deadline=0;s.payments.Invoices[mid]=record
  if !s.commitState(w,before){return};send(w,200,true,"");return
 }
 account:=s.accounts[record.UserID];amount:=record.Invoice.TotalAmount
 if account.Blocked||s.payments.Balances[record.UserID]<amount{fail(w,403,"Forbidden: virtual payment unavailable");return}
 if s.payments.MerchantBalance>maxStars-amount||len(s.messages)>=10000||s.messageUpdates&&len(s.updates)>=10000{fail(w,429,"Sandbox payment capacity reached");return}
 if record.Period>0&&s.payments.Clock>maxSubscriptionTime-record.Period{fail(w,400,"Bad Request: subscription clock overflow");return}
 before:=s.checkpoint()
 s.payments.Balances[record.UserID]-=amount;s.payments.MerchantBalance+=amount
 record.Status="paid";record.Deadline=0
 if record.Period>0{record.Expires=s.payments.Clock+record.Period;record.AutoRenew=true}
 s.payments.Invoices[mid]=record
 payment:=SuccessfulPayment{Currency:"XTR",TotalAmount:amount,InvoicePayload:record.Payload,TelegramPaymentChargeID:fmt.Sprintf("sandbox-charge-%d-%d",s.bot.ID,mid),ProviderPaymentChargeID:""}
 if record.Period>0{payment.IsRecurring=true;payment.IsFirstRecurring=true;payment.SubscriptionExpirationDate=record.Expires}
 m:=s.addMessage(account.User,account.chat(),"");m.SuccessfulPayment=&payment;if s.payments.Clock>0{m.Date=s.payments.Clock};s.messages[len(s.messages)-1]=m
 if s.messageUpdates{s.enqueue(Update{Message:&m})}
 if !s.commitState(w,before){return}
 send(w,200,true,"")
}
