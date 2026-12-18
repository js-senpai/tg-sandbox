'use strict';
function create(ctx){
 const {clone,fail,bad,idOK,number,only,account,message,enqueue,bot}=ctx;
 const now=()=>Math.floor(Date.now()/1000),max=1000000000,period=2592000;
 const validText=(s,n)=>typeof s==='string'&&s.trim()!==''&&Array.from(s).length<=n;
 const state=p=>p.payments??={balances:{},invoices:{},links:{},renewals:{},merchant:0,nextQuery:0,nextLink:0,clock:0};
 const reserved=(s,id)=>Object.values(s.invoices).filter(r=>r.user===id&&r.status==='pending').reduce((a,r)=>a+r.invoice.total_amount,0);
 const charge=(p,id)=>'sandbox-charge-'+p.bot.id+'-'+id;
 function chat(u){return {id:u.id,type:'private',first_name:u.first_name,...(u.username?{username:u.username}:{})}}
 function template(q){
  let prices=q.prices;if(typeof prices==='string'){try{prices=JSON.parse(prices)}catch{bad('invalid Stars invoice')}}
  if(q.currency!=='XTR'||q.provider_token!==undefined&&q.provider_token!==''||!validText(q.title,32)||!validText(q.description,255)||typeof q.payload!=='string'||!Buffer.byteLength(q.payload)||Buffer.byteLength(q.payload)>128||q.start_parameter!==undefined&&(typeof q.start_parameter!=='string'||!/^[A-Za-z0-9_-]{0,64}$/.test(q.start_parameter))||!Array.isArray(prices)||prices.length!==1||!prices[0]||Object.keys(prices[0]).length!==2||!validText(prices[0].label,128)||!idOK(prices[0].amount)||prices[0].amount>max)bad('invalid Stars invoice');
  return {invoice:{title:q.title,description:q.description,start_parameter:q.start_parameter??'',currency:'XTR',total_amount:prices[0].amount},payload:q.payload};
 }
 function addInvoice(p,s,id,t){
  const a=account(p,id);if(!a.started||a.blocked)fail(403,'Forbidden: bot cannot message virtual user');
  if(Object.keys(s.invoices).length>=1000)fail(429,'Sandbox invoice capacity reached');
  const m=message(p,bot(p),chat(a.user));m.invoice=clone(t.invoice);
  s.invoices[m.message_id]={...clone(t),user:id,status:'open'};return m;
 }
 function checkout(p,s,id,mid){
  const a=account(p,id),r=s.invoices[mid];
  if(!r||r.user!==id)bad('invoice not found');
  if(r.status!=='open'||p.allowed.pre_checkout_query===false)fail(409,'Conflict: invoice unavailable or pre-checkout not subscribed');
  if(!a.started||a.blocked||(s.balances[id]??0)-reserved(s,id)<r.invoice.total_amount)fail(403,'Forbidden: insufficient virtual balance or unavailable user');
  s.clock||=now();
  const query={id:'sandbox-checkout-'+p.bot.id+'-'+(++s.nextQuery),from:clone(a.user),currency:'XTR',total_amount:r.invoice.total_amount,invoice_payload:r.payload};
  r.status='pending';r.query=query.id;r.deadline=s.clock+10;enqueue(p,'pre_checkout_query',query);return query;
 }
 function receipt(p,s,r,id,date,recurring,first,chargeId){
  const a=account(p,r.user);
  const m=message(p,a.user,chat(a.user));m.date=date;
  m.successful_payment={currency:'XTR',total_amount:r.invoice.total_amount,invoice_payload:r.payload,telegram_payment_charge_id:chargeId,provider_payment_charge_id:'',...(recurring?{is_recurring:true,subscription_expiration_date:r.expires}:{}),...(first?{is_first_recurring:true}:{})};
  enqueue(p,'message',m);
 }
 function botCall(p,method,q){
  if(!['sendInvoice','createInvoiceLink','answerPreCheckoutQuery','getMyStarBalance','refundStarPayment','getStarTransactions','editUserStarSubscription'].includes(method))return;
  const s=state(p);
  if(method==='sendInvoice'){
   if(!only(q,['chat_id','title','description','payload','currency','prices','provider_token','start_parameter']))bad('unsupported invoice parameter');
   const t=template(q),id=number(q.chat_id);if(!idOK(id))bad('invalid Stars invoice');return addInvoice(p,s,id,t);
  }
  if(method==='createInvoiceLink'){
   if(!only(q,['title','description','payload','currency','prices','provider_token','subscription_period']))bad('unsupported invoice link parameter');
   const t=template(q),n=q.subscription_period??0;
   if(q.subscription_period!==undefined&&(n!==period||t.invoice.total_amount>10000))bad('invalid Stars invoice link');
   if(n)t.period=n;
   const link='https://tg-sandbox.invalid/invoice/'+p.bot.id+'-'+(++s.nextLink);s.links[link]=t;return link;
  }
  if(method==='getMyStarBalance'){if(Object.keys(q).length)bad('unsupported balance parameters');return {amount:s.merchant}}
  if(method==='answerPreCheckoutQuery'){
   if(!only(q,['pre_checkout_query_id','ok','error_message'])||typeof q.ok!=='boolean'||q.ok&&q.error_message!==undefined||!q.ok&&!validText(q.error_message,256))bad('invalid checkout answer');
   const entry=Object.entries(s.invoices).find(([,r])=>r.query===q.pre_checkout_query_id&&r.status==='pending');if(!entry)bad('checkout query is not pending');
   const [id,r]=entry;if(!q.ok){r.status='open';delete r.query;delete r.deadline;return true}
   const a=account(p,r.user),amount=r.invoice.total_amount;if(a.blocked||(s.balances[r.user]??0)<amount)fail(403,'Forbidden: virtual payment unavailable');
   if(s.merchant>max-amount)fail(429,'Sandbox payment capacity reached');
   s.balances[r.user]-=amount;s.merchant+=amount;r.status='paid';delete r.deadline;
   if(r.period){r.expires=s.clock+r.period;r.auto=true}
   receipt(p,s,r,id,s.clock||now(),!!r.period,!!r.period,charge(p,id));return true;
  }
  if(method==='refundStarPayment'){
   const id=number(q.user_id),c=q.telegram_payment_charge_id;
   if(!idOK(id)||typeof c!=='string'||Object.keys(q).length!==2)bad('invalid refund parameters');
   let entry=Object.entries(s.invoices).find(([mid,r])=>r.user===id&&r.status==='paid'&&charge(p,mid)===c);
   const renewal=s.renewals[c];if(!entry&&renewal&&!renewal.refunded){const r=s.invoices[renewal.invoice];if(r.user===id)entry=[renewal.invoice,r]}
   if(!entry)bad('payment not refundable');const [,r]=entry,amount=r.invoice.total_amount;
   if(s.merchant<amount||(s.balances[id]??0)>max-amount)fail(429,'Sandbox refund capacity reached');
   s.merchant-=amount;s.balances[id]=(s.balances[id]??0)+amount;
   if(renewal)renewal.refunded=true;else {r.status='refunded';if(r.period){r.ended=true;r.auto=false}}
   const a=account(p,id),m=message(p,a.user,chat(a.user));m.date=s.clock||now();
   m.refunded_payment={currency:'XTR',total_amount:amount,invoice_payload:r.payload,telegram_payment_charge_id:c};enqueue(p,'message',m);return true;
  }
  if(method==='getStarTransactions'){
   const offset=number(q.offset),limit=number(q.limit,100);if(!Number.isSafeInteger(offset)||offset<0||!idOK(limit)||limit>100)bad('invalid transaction pagination');
   return {transactions:p.messages.filter(m=>m.successful_payment||m.refunded_payment).map(m=>{
    const r=m.successful_payment??m.refunded_payment;
    return {id:r.telegram_payment_charge_id,amount:r.total_amount,date:m.date,[m.successful_payment?'source':'receiver']:{type:'user',transaction_type:'invoice_payment',user:m.from,invoice_payload:r.invoice_payload}};
   }).slice(offset,offset+limit)};
  }
  if(method==='editUserStarSubscription'){
   const id=number(q.user_id),c=q.telegram_payment_charge_id,r=Object.entries(s.invoices).find(([mid,r])=>r.user===id&&r.period&&r.status==='paid'&&charge(p,mid)===c)?.[1];
   if(!r||r.ended||typeof q.is_canceled!=='boolean')bad('active subscription not found');
   r.botCanceled=q.is_canceled;if(q.is_canceled)r.auto=false;return true;
  }
 }
 function control(p,route,q,method){
  if(!route.startsWith('payments/'))return;
  const s=state(p),op=route.slice(9);
  if(op==='balance'){
   const id=number(q.user_id);account(p,id);const r=reserved(s,id);
   if(method==='POST'){
    if(!Number.isSafeInteger(q.balance)||q.balance<0||q.balance>max)bad('invalid virtual Stars balance');
    if(q.balance<r)fail(409,'Conflict: balance below pending reservations');s.balances[id]=q.balance;
   }
   const balance=s.balances[id]??0;return {user_id:id,balance,reserved:r,available:balance-r};
  }
  if(op==='checkout')return checkout(p,s,q.user_id,q.message_id);
  if(op==='clock'){
   if(method==='GET')return {unix_time:s.clock||now()};
   if(!idOK(q.advance_seconds)||q.advance_seconds>31622400)bad('invalid virtual clock advance');
   s.clock=(s.clock||now())+q.advance_seconds;let expired=0,renewed=0,ended=0;
   for(const r of Object.values(s.invoices))if(r.status==='pending'&&r.deadline<=s.clock){r.status='open';delete r.query;delete r.deadline;expired++}
   for(;;){
    const entry=Object.entries(s.invoices).filter(([,r])=>r.period&&r.status==='paid'&&!r.ended&&r.expires<=s.clock).sort((a,b)=>a[1].expires-b[1].expires||+a[0]-+b[0])[0];if(!entry)break;
    const [mid,r]=entry,a=account(p,r.user),amount=r.invoice.total_amount;
    if(!r.auto||r.botCanceled||a.blocked||!a.started||(s.balances[r.user]??0)-reserved(s,r.user)<amount){r.ended=true;r.auto=false;ended++;continue}
    if(s.merchant>max-amount||Object.keys(s.renewals).length>=1000)fail(429,'Sandbox subscription renewal capacity reached');
    const date=r.expires,c='sandbox-renewal-'+p.bot.id+'-'+mid+'-'+date;
    s.renewals[c]={invoice:mid,date};s.balances[r.user]-=amount;s.merchant+=amount;r.expires+=r.period;receipt(p,s,r,mid,date,true,false,c);renewed++;
   }
   return {unix_time:s.clock,expired_checkouts:expired,renewed_subscriptions:renewed,ended_subscriptions:ended};
  }
  if(op==='subscription'){
   const id=q.user_id,c=q.telegram_payment_charge_id,r=Object.entries(s.invoices).find(([mid,r])=>r.user===id&&r.period&&r.status==='paid'&&charge(p,mid)===c)?.[1];
   if(!r)bad('subscription not found');
   if(q.auto_renew!==undefined){if(typeof q.auto_renew!=='boolean')bad('invalid subscription query');if(r.ended||q.auto_renew&&r.botCanceled)fail(409,'Conflict: subscription cannot be re-enabled');r.auto=q.auto_renew}
   return {user_id:id,telegram_payment_charge_id:c,subscription_period:r.period,expires_at:r.expires,auto_renew:!!r.auto,bot_canceled:!!r.botCanceled,ended:!!r.ended};
  }
  if(op==='link-checkout'){
   if(q.app_url!==undefined&&(!p.miniAppAllowed||q.app_url!==p.miniAppAllowed))fail(403,'Forbidden: Mini App destination is not authorized');
   const t=s.links[q.link];if(!t)bad('local invoice link or user not found');
   let entry=Object.entries(s.invoices).find(([,r])=>r.user===q.user_id&&r.link===q.link);
   if(!entry){const m=addInvoice(p,s,q.user_id,{...t,link:q.link});entry=[m.message_id,s.invoices[m.message_id]]}
   return {message_id:+entry[0],pre_checkout_query:checkout(p,s,q.user_id,+entry[0])};
  }
  if(op==='link-status'){
   if(q.app_url!==undefined&&(!p.miniAppAllowed||q.app_url!==p.miniAppAllowed))fail(403,'Forbidden: Mini App destination is not authorized');
   const r=s.invoices[q.message_id];if(!r||!r.link||r.user!==q.user_id||typeof q.query_id!=='string'||!q.query_id.startsWith('sandbox-checkout-'+p.bot.id+'-'))bad('local invoice attempt not found');
   return {status:r.query===q.query_id?(r.status==='pending'?'pending':['paid','refunded'].includes(r.status)?'paid':'failed'):'failed'};
  }
  fail(404,'Unknown control method');
 }
 return {bot:botCall,control};
}
module.exports={create};
