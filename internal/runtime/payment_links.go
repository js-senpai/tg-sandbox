package runtime

import (
 "encoding/json"
 "fmt"
 "net/http"
 "strconv"
 "strings"
 "time"
)
const localInvoicePrefix="https://tg-sandbox.invalid/invoice/"
type InvoiceTemplate struct{
 Invoice Invoice `json:"invoice"`
 Payload string `json:"payload"`
 Period int64 `json:"subscription_period,omitempty"`
}
func parseStarsTemplate(p map[string]any)(Invoice,string,bool){
 title,_:=p["title"].(string);description,_:=p["description"].(string);payload,_:=p["payload"].(string);currency,_:=p["currency"].(string)
 provider,hasProvider:=p["provider_token"];if hasProvider&&provider!=""{return Invoice{},"",false}
 start:="";if v,exists:=p["start_parameter"];exists{var valid bool;start,valid=v.(string);if !valid{return Invoice{},"",false}}
 prices:=p["prices"]
 if v,ok:=prices.(string);ok{d:=json.NewDecoder(strings.NewReader(v));d.UseNumber();if d.Decode(&prices)!=nil||!json.Valid([]byte(v)){return Invoice{},"",false}}
 list,valid:=prices.([]any);if !valid||len(list)!=1{return Invoice{},"",false}
 price,valid:=list[0].(map[string]any)
 amount,amountOK:=intParam(price,"amount",0);label,_:=price["label"].(string)
 invoice:=Invoice{Title:title,Description:description,StartParameter:start,Currency:currency,TotalAmount:amount}
 return invoice,payload,valid&&len(price)==2&&amountOK&&paymentText(label,128)&&validInvoice(invoice,payload)
}
func(s *server)invoiceLink(seq int64)string{return fmt.Sprintf("%s%d-%d",localInvoicePrefix,s.bot.ID,seq)}
func(s *server)validInvoiceLinks()bool{
 p:=s.payments
 if p.NextLink<0||p.NextLink>maxPaymentRecords||int64(len(p.Links))!=p.NextLink{return false}
 for i:=int64(1);i<=p.NextLink;i++{v,ok:=p.Links[s.invoiceLink(i)];if !ok||!validInvoice(v.Invoice,v.Payload)||v.Invoice.StartParameter!=""||!validSubscriptionPeriod(v.Period,v.Invoice.TotalAmount){return false}}
 seen:=map[string]bool{}
 for _,r:=range p.Invoices{
  if r.Link==""{continue}
  v,ok:=p.Links[r.Link];if !ok||v.Invoice!=r.Invoice||v.Payload!=r.Payload||v.Period!=r.Period{return false}
  key:=fmt.Sprintf("%s/%d",r.Link,r.UserID);if seen[key]{return false};seen[key]=true
 }
 return true
}
func(s *server)createInvoiceLink(w http.ResponseWriter,p map[string]any){
 for k:=range p{switch k{case "title","description","payload","currency","prices","provider_token","subscription_period":default:fail(w,400,"Bad Request: unsupported invoice link parameter");return}}
 invoice,payload,valid:=parseStarsTemplate(p)
 period,periodOK:=intParam(p,"subscription_period",0);_,hasPeriod:=p["subscription_period"]
 if !valid||!periodOK||hasPeriod&&period==0||!validSubscriptionPeriod(period,invoice.TotalAmount){fail(w,400,"Bad Request: invalid Stars invoice link");return}
 s.mu.Lock();defer s.mu.Unlock()
 if s.payments.NextLink>=maxPaymentRecords{fail(w,429,"Sandbox invoice link capacity reached");return}
 before:=s.checkpoint()
 s.payments.NextLink++
 link:=s.invoiceLink(s.payments.NextLink)
 if s.payments.Links==nil{s.payments.Links=map[string]InvoiceTemplate{}}
 s.payments.Links[link]=InvoiceTemplate{Invoice:invoice,Payload:payload,Period:period}
 if !s.commitState(w,before){return}
 send(w,200,link,"")
}
func(s *server)controlInvoiceLink(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 if r.URL.Path=="/sandbox/v1/payments/link-status"{s.invoiceLinkStatus(w,r);return}
 var p struct{UserID int64 `json:"user_id"`;Link string `json:"link"`;AppURL *string `json:"app_url"`}
 if !strictJSON(w,r,&p)||p.UserID<1||p.Link==""{fail(w,400,"Bad Request: invalid link checkout");return}
 s.mu.Lock();defer s.mu.Unlock()
 if p.AppURL!=nil&&(s.miniAppAllowed==""||*p.AppURL!=s.miniAppAllowed){fail(w,403,"Forbidden: Mini App destination is not authorized");return}
 template,ok:=s.payments.Links[p.Link];account,exists:=s.accounts[p.UserID]
 if !ok||!exists{fail(w,400,"Bad Request: local invoice link or user not found");return}
 var mid int64;var record InvoiceRecord
 for id,v:=range s.payments.Invoices{if v.UserID==p.UserID&&v.Link==p.Link{mid=id;record=v;break}}
 if mid!=0&&record.Status!="open"||s.preCheckoutUpdatesDisabled{fail(w,409,"Conflict: invoice unavailable or pre-checkout not subscribed");return}
 if !account.Started||account.Blocked||s.payments.Balances[p.UserID]-s.reservedStars(p.UserID)<template.Invoice.TotalAmount{fail(w,403,"Forbidden: insufficient virtual balance or unavailable user");return}
 if len(s.updates)>=10000||s.payments.NextQuery>=1<<53-1||mid==0&&(len(s.messages)>=10000||len(s.payments.Invoices)>=maxPaymentRecords){fail(w,429,"Sandbox checkout capacity reached");return}
 before:=s.checkpoint()
 if mid==0{
  m:=s.addMessage(s.effectiveBot(""),account.chat(),"")
  invoice:=template.Invoice;m.Invoice=&invoice;s.messages[len(s.messages)-1]=m;mid=m.ID
  record=InvoiceRecord{UserID:p.UserID,Invoice:invoice,Payload:template.Payload,Link:p.Link,Period:template.Period}
  if s.payments.Invoices==nil{s.payments.Invoices=map[int64]InvoiceRecord{}}
 }
 if s.payments.Clock==0{s.payments.Clock=time.Now().Unix()}
 s.payments.NextQuery++
 q:=PreCheckoutQuery{ID:fmt.Sprintf("sandbox-checkout-%d-%d",s.bot.ID,s.payments.NextQuery),From:account.User,Currency:"XTR",TotalAmount:record.Invoice.TotalAmount,InvoicePayload:record.Payload}
 record.Status="pending";record.QueryID=q.ID;record.Deadline=s.payments.Clock+10;s.payments.Invoices[mid]=record
 s.enqueue(Update{PreCheckoutQuery:&q})
 if !s.commitState(w,before){return}
 send(w,200,map[string]any{"message_id":mid,"pre_checkout_query":q},"")
}
func(s *server)invoiceLinkStatus(w http.ResponseWriter,r *http.Request){
 var p struct{UserID int64 `json:"user_id"`;MessageID int64 `json:"message_id"`;QueryID string `json:"query_id"`;AppURL *string `json:"app_url"`}
 if !strictJSON(w,r,&p)||p.UserID<1||p.MessageID<1||p.QueryID==""{fail(w,400,"Bad Request: invalid link status");return}
 s.mu.Lock();defer s.mu.Unlock()
 if p.AppURL!=nil&&(s.miniAppAllowed==""||*p.AppURL!=s.miniAppAllowed){fail(w,403,"Forbidden: Mini App destination is not authorized");return}
 record,ok:=s.payments.Invoices[p.MessageID]
 prefix:=fmt.Sprintf("sandbox-checkout-%d-",s.bot.ID)
 seq,err:=strconv.ParseInt(strings.TrimPrefix(p.QueryID,prefix),10,64)
 if !ok||record.Link==""||record.UserID!=p.UserID||!strings.HasPrefix(p.QueryID,prefix)||err!=nil||seq<1||seq>s.payments.NextQuery||p.QueryID!=prefix+strconv.FormatInt(seq,10){fail(w,400,"Bad Request: local invoice attempt not found");return}
 status:="failed"
 if record.QueryID==p.QueryID{switch record.Status{case "pending":status="pending";case "paid","refunded":status="paid"}}
 send(w,200,map[string]string{"status":status},"")
}
