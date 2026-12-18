"""Synthetic Stars invoices, balances and checkout fixtures."""
import json
from .json_boundary import loads as load_wire_json
import re
import time

from .engine import ApiError, bad, integer, boolean, clone

MAX_STARS = 1000000000
PERIOD = 2592000


def text(value, limit):
    return isinstance(value, str) and bool(value.strip()) and len(value) <= limit


def template(p, link=False):
    allowed = {"title", "description", "payload", "currency", "prices", "provider_token"}
    allowed |= {"subscription_period"} if link else {"chat_id", "start_parameter"}
    if set(p) - allowed or p.get("currency") != "XTR" or p.get("provider_token", "") != "":
        bad("invalid Stars invoice")
    prices = p.get("prices")
    if isinstance(prices, str):
        prices = load_wire_json(prices)
    if not isinstance(prices, list) or len(prices) != 1 or not isinstance(prices[0], dict) or set(prices[0]) != {"label", "amount"}:
        bad("invalid Stars invoice")
    amount = integer(prices[0]["amount"])
    payload, start = p.get("payload"), p.get("start_parameter", "")
    if (not text(p.get("title"), 32) or not text(p.get("description"), 255) or not text(prices[0]["label"], 128)
            or not isinstance(payload, str) or not 1 <= len(payload.encode()) <= 128
            or not isinstance(start, str) or not re.fullmatch(r"[A-Za-z0-9_-]{0,64}", start)
            or not 1 <= amount <= MAX_STARS):
        bad("invalid Stars invoice")
    period = integer(p.get("subscription_period", 0))
    if period and (period != PERIOD or amount > 10000):
        bad("invalid Stars invoice link")
    return {"title": p["title"], "description": p["description"], "start_parameter": start,
            "currency": "XTR", "total_amount": amount}, payload, period


def reserved(state, uid):
    return sum(r["invoice"]["total_amount"] for r in state["invoices"].values()
               if r["user_id"] == uid and r["status"] == "pending")


def payment_control(engine, verb, path, p):
    s = engine.state["payments"]
    accounts = engine.state["accounts"]
    if path == "clock":
        now = s["clock"] or int(time.time())
        if verb == "GET":
            return {"unix_time": now}
        advance = integer(p.get("advance_seconds", 0))
        if verb != "POST" or not 1 <= advance <= 31622400 or now + advance > 253402300789:
            bad("invalid virtual clock advance")
        s["clock"] = now + advance
        expired = 0
        for r in s["invoices"].values():
            if r["status"] == "pending" and r["deadline"] <= s["clock"]:
                r["status"] = "open"
                for k in ("query_id", "deadline"):
                    r.pop(k, None)
                expired += 1
        renewed = ended = 0
        while True:
            due = [(r["expires"], int(mid), mid, r) for mid, r in s["invoices"].items()
                   if r.get("period") and r["status"] == "paid" and not r.get("ended") and r["expires"] <= s["clock"]]
            if not due:
                break
            date, _, mid, r = min(due)
            uid, amount = r["user_id"], r["invoice"]["total_amount"]
            account = accounts[str(uid)]
            balance = s["balances"].get(str(uid), 0)
            if not r.get("auto_renew") or r.get("bot_canceled") or account["blocked"] or not account["started"] or balance - reserved(s, uid) < amount:
                r.update(ended=True, auto_renew=False)
                ended += 1
                continue
            if (date > 253402300789 - r["period"] or s["merchant"] > MAX_STARS - amount
                    or len(s.get("renewals", {})) >= 1000 or len(engine.state["messages"]) >= 10000
                    or len(engine.state["updates"]) >= 10000):
                raise ApiError(429, "Sandbox subscription renewal capacity reached")
            charge = f"sandbox-renewal-{engine.state['bot']['id']}-{mid}-{date}"
            s.setdefault("renewals", {})[charge] = {"invoice_id": mid, "date": date, "refunded": False}
            s["balances"][str(uid)] = balance - amount
            s["merchant"] += amount
            r["expires"] += r["period"]
            msg = engine.message(account["user"], engine.chat(account), "")
            msg.pop("text", None)
            msg["date"] = date
            msg["successful_payment"] = {"currency": "XTR", "total_amount": amount, "invoice_payload": r["payload"],
                                         "telegram_payment_charge_id": charge, "provider_payment_charge_id": "",
                                         "is_recurring": True, "subscription_expiration_date": r["expires"]}
            engine.enqueue("message", msg)
            renewed += 1
        return {"unix_time": s["clock"], "expired_checkouts": expired, "renewed_subscriptions": renewed, "ended_subscriptions": ended}
    uid = integer(p.get("user_id", 0))
    account = accounts.get(str(uid))
    if not account:
        bad("virtual user not found")
    if path == "balance":
        balance = s["balances"].get(str(uid), 0)
        held = reserved(s, uid)
        if verb == "POST":
            balance = integer(p.get("balance", -1))
            if not 0 <= balance <= MAX_STARS:
                bad("invalid virtual Stars balance")
            if balance < held:
                raise ApiError(409, "Conflict: balance below pending reservations")
            s["balances"][str(uid)] = balance
        elif verb != "GET":
            raise ApiError(405, "Method not allowed")
        return {"user_id": uid, "balance": balance, "reserved": held, "available": balance - held}
    if verb != "POST":
        raise ApiError(405, "Method not allowed")
    if path in ("checkout", "link-checkout"):
        if p.get("app_url") is not None and p["app_url"] != engine.mini_app_allowed:
            raise ApiError(403, "Forbidden: Mini App destination is not authorized")
        if path == "link-checkout":
            link = p.get("link")
            t = s["links"].get(link)
            if not t:
                bad("local invoice link or user not found")
            rec = next((r for r in s["invoices"].values() if r.get("link") == link and r["user_id"] == uid), None)
            if rec is None:
                if (not account["started"] or account["blocked"] or s["balances"].get(str(uid), 0)
                        - reserved(s, uid) < t["invoice"]["total_amount"]):
                    raise ApiError(403, "Forbidden: insufficient virtual balance or unavailable user")
                invoice = clone(t["invoice"])
                msg = engine.message(engine.state["bot"], engine.chat(account), "")
                msg.pop("text", None)
                msg["invoice"] = invoice
                rec = {"user_id": uid, "invoice": invoice, "payload": t["payload"], "status": "open",
                       "link": link, "period": t["period"]}
                s["invoices"][str(msg["message_id"])] = rec
            mid = next(k for k, v in s["invoices"].items() if v is rec)
        else:
            mid = str(integer(p.get("message_id", 0)))
            rec = s["invoices"].get(mid)
        if not rec or rec["user_id"] != uid:
            bad("invoice not found")
        if rec["status"] != "open":
            raise ApiError(409, "Conflict: invoice unavailable or pre-checkout not subscribed")
        amount = rec["invoice"]["total_amount"]
        if not account["started"] or account["blocked"] or s["balances"].get(str(uid), 0) - reserved(s, uid) < amount:
            raise ApiError(403, "Forbidden: insufficient virtual balance or unavailable user")
        s["clock"] = s["clock"] or int(time.time())
        s["next_query"] += 1
        q = {"id": f"sandbox-checkout-{engine.state['bot']['id']}-{s['next_query']}",
             "from": clone(account["user"]), "currency": "XTR", "total_amount": amount, "invoice_payload": rec["payload"]}
        rec.update(status="pending", query_id=q["id"], deadline=s["clock"] + 10)
        engine.enqueue("pre_checkout_query", q)
        return q if path == "checkout" else {"message_id": int(mid), "pre_checkout_query": q}
    if path == "link-status":
        rec = s["invoices"].get(str(integer(p.get("message_id", 0))))
        if not rec or rec["user_id"] != uid or not rec.get("link"):
            bad("local invoice attempt not found")
        status = "failed"
        if rec.get("query_id") == p.get("query_id"):
            status = "pending" if rec["status"] == "pending" else "paid" if rec["status"] in ("paid", "refunded") else "failed"
        return {"status": status}
    if path == "subscription":
        charge = p.get("telegram_payment_charge_id")
        rec = next((r for mid, r in s["invoices"].items() if charge == f"sandbox-charge-{engine.state['bot']['id']}-{mid}" and r["user_id"] == uid and r.get("period")), None)
        if rec is None:
            bad("subscription not found")
        if "auto_renew" in p:
            if type(p["auto_renew"]) is not bool:
                bad("invalid subscription")
            if rec.get("ended") or p["auto_renew"] and rec.get("bot_canceled"):
                raise ApiError(409, "Conflict: subscription cannot be re-enabled")
            rec["auto_renew"] = p["auto_renew"]
            return True
        return {"user_id": uid, "telegram_payment_charge_id": charge, "subscription_period": rec["period"],
                "expires_at": rec.get("expires", 0), "auto_renew": rec.get("auto_renew", False),
                "bot_canceled": rec.get("bot_canceled", False), "ended": rec.get("ended", False)}
    raise ApiError(404, "Unknown control method")


def payment_bot(engine, method, p):
    s = engine.state["payments"]
    accounts = engine.state["accounts"]
    bot_id = engine.state["bot"]["id"]
    if method in ("sendInvoice", "createInvoiceLink"):
        invoice, payload, period = template(p, link=method == "createInvoiceLink")
        if method == "createInvoiceLink":
            if s["next_link"] >= 1000:
                raise ApiError(429, "Sandbox invoice link capacity reached")
            s["next_link"] += 1
            link = f"https://tg-sandbox.invalid/invoice/{bot_id}-{s['next_link']}"
            s["links"][link] = {"invoice": invoice, "payload": payload, "period": period}
            return link
        uid = integer(p.get("chat_id", 0))
        account = accounts.get(str(uid))
        if not account:
            bad("chat not found")
        if not account["started"] or account["blocked"]:
            raise ApiError(403, "Forbidden: bot cannot message virtual user")
        if len(s["invoices"]) >= 1000:
            raise ApiError(429, "Sandbox invoice capacity reached")
        msg = engine.message(engine.state["bot"], engine.chat(account), "")
        msg.pop("text", None)
        msg["invoice"] = invoice
        s["invoices"][str(msg["message_id"])] = {"user_id": uid, "invoice": invoice, "payload": payload, "status": "open"}
        return msg
    if method == "getMyStarBalance":
        if p:
            bad("unsupported balance parameters")
        return {"amount": s["merchant"]}
    if method == "answerPreCheckoutQuery":
        query = p.get("pre_checkout_query_id")
        approve = boolean(p.get("ok"))
        if type(approve) is not bool or approve and "error_message" in p or not approve and not text(p.get("error_message"), 256):
            bad("invalid checkout answer")
        mid, rec = next(((mid, r) for mid, r in s["invoices"].items() if r.get("query_id") == query and r["status"] == "pending"), (None, None))
        if not rec:
            bad("checkout query is not pending")
        if not approve:
            rec["status"] = "open"
            rec.pop("query_id", None)
            rec.pop("deadline", None)
            return True
        uid, amount = rec["user_id"], rec["invoice"]["total_amount"]
        account = accounts[str(uid)]
        balance = s["balances"].get(str(uid), 0)
        if account["blocked"] or balance < amount:
            raise ApiError(403, "Forbidden: virtual payment unavailable")
        if s["merchant"] > MAX_STARS - amount:
            raise ApiError(429, "Sandbox payment capacity reached")
        s["balances"][str(uid)] = balance - amount
        s["merchant"] += amount
        rec["status"] = "paid"
        rec.pop("deadline", None)
        payment = {"currency": "XTR", "total_amount": amount, "invoice_payload": rec["payload"],
                   "telegram_payment_charge_id": f"sandbox-charge-{bot_id}-{mid}", "provider_payment_charge_id": ""}
        if rec.get("period"):
            rec.update(expires=s["clock"] + rec["period"], auto_renew=True)
            payment.update(is_recurring=True, is_first_recurring=True, subscription_expiration_date=rec["expires"])
        msg = engine.message(account["user"], engine.chat(account), "")
        msg.pop("text", None)
        msg["date"] = s["clock"] or msg["date"]
        msg["successful_payment"] = payment
        engine.enqueue("message", msg)
        return True
    if method == "refundStarPayment":
        uid = integer(p.get("user_id", 0))
        charge = p.get("telegram_payment_charge_id")
        rec = next((r for mid, r in s["invoices"].items() if charge == f"sandbox-charge-{bot_id}-{mid}" and r["user_id"] == uid and r["status"] == "paid"), None)
        renewal = s.get("renewals", {}).get(charge)
        if not rec and renewal and not renewal["refunded"]:
            candidate = s["invoices"].get(renewal["invoice_id"])
            if candidate and candidate["user_id"] == uid:
                rec = candidate
        if not rec:
            bad("payment not refundable")
        amount = rec["invoice"]["total_amount"]
        if s["merchant"] < amount or s["balances"].get(str(uid), 0) > MAX_STARS - amount:
            raise ApiError(429, "Sandbox refund capacity reached")
        s["merchant"] -= amount
        s["balances"][str(uid)] = s["balances"].get(str(uid), 0) + amount
        if renewal:
            renewal["refunded"] = True
        else:
            rec["status"] = "refunded"
            if rec.get("period"):
                rec.update(ended=True, auto_renew=False)
        account = accounts[str(uid)]
        msg = engine.message(account["user"], engine.chat(account), "")
        msg.pop("text", None)
        msg["refunded_payment"] = {"currency": "XTR", "total_amount": amount, "invoice_payload": rec["payload"],
                                   "telegram_payment_charge_id": charge}
        if s["clock"]:
            msg["date"] = s["clock"]
        engine.enqueue("message", msg)
        return True
    if method == "getStarTransactions":
        offset, limit = integer(p.get("offset", 0)), integer(p.get("limit", 100))
        if offset < 0 or not 1 <= limit <= 100:
            bad("invalid transaction pagination")
        rows = []
        for msg in engine.state["messages"]:
            payment = msg.get("successful_payment") or msg.get("refunded_payment")
            if payment:
                direction = "source" if "successful_payment" in msg else "receiver"
                rows.append({"id": payment["telegram_payment_charge_id"], "amount": payment["total_amount"], "date": msg["date"],
                             direction: {"type": "user", "transaction_type": "invoice_payment", "user": msg["from"],
                                         "invoice_payload": payment["invoice_payload"]}})
        return {"transactions": rows[offset:offset + limit]}
    if method == "editUserStarSubscription":
        uid, charge, cancel = integer(p.get("user_id", 0)), p.get("telegram_payment_charge_id"), boolean(p.get("is_canceled"))
        rec = next((r for mid, r in s["invoices"].items() if charge == f"sandbox-charge-{bot_id}-{mid}" and r["user_id"] == uid and r.get("period") and r["status"] == "paid"), None)
        if not rec or type(cancel) is not bool:
            bad("subscription not found")
        if rec.get("ended"):
            bad("active subscription not found")
        rec["bot_canceled"] = cancel
        if cancel:
            rec["auto_renew"] = False
        return True
    raise ApiError(404, "Not Found: method not implemented")
