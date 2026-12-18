# Framework compatibility slice

The locked fixtures exercise Telegraf, grammY, aiogram and python-telegram-bot against both standalone engines. Run from the repository root using Node.js 22.13+ and Python 3.12 on Linux for the committed Python lock.

```sh
npm ci --prefix compatibility/node --ignore-scripts --no-audit --no-fund
python -m venv .venv
. .venv/bin/activate
python -m pip install --only-binary=:all: --no-deps -r compatibility/python/requirements-linux-py312.lock
python -m pip check
export PYTHONPATH=sdk/python
for engine in '["node","sdk/node/engine-cli.cjs","-port","0","-json"]' '["python","-m","tg_sandbox.engine_cli"]'; do
  TG_SANDBOX_ENGINE="$engine" node scripts/framework-smoke.mjs node
  TG_SANDBOX_ENGINE="$engine" node scripts/framework-smoke.mjs python
done
node compatibility/node/polling.mjs telegraf
node compatibility/node/polling.mjs grammy
node compatibility/node/multi-bot.mjs
python compatibility/python/polling.py aiogram
python compatibility/python/polling.py ptb
```

The native polling fixtures additionally exercise /lifecycle: framework-native reply, edit, delete, text reply keyboard and removal after a real text handler. See docs/COMPATIBILITY.md for verified scope.

## Channel scenario (selected verified fixture)
Pinned Telegraf, grammY, aiogram and python-telegram-bot exercise actual channel_post and edited_channel_post dispatch, sender_chat-only payloads, admin membership lookup, native posting/editing/deletion, title/description changes, acknowledgement, and leaveChat. Harness checks current shared state, history and no delivery after departure. Privacy enabled during channel test. No claims for media channels, complete ChatFullInfo or full Telegram parity.

## Stars payment scenario (selected verified fixture)
Four pinned framework clients create an invoice, handle pre_checkout_query, acknowledge successful_payment, request a full refund, receive refunded_payment and acknowledge the queue. Harness checks both balances and charge identity. Telegraf generic native callApi and grammY raw API exercise newer methods without claiming convenience-wrapper support. No actual payments.

Pinned aiogram does not expose get_my_star_balance (observed CI 49083570463). Python scenarios split settlement and refund; independent harness checks interim merchant and buyer balances via local HTTP, while the pinned clients still execute invoice, answer and refund and dispatch the receipt events. No claim of native balance convenience method support.
