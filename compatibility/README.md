# Framework compatibility slice

Initial historical fixture versions: Telegraf 4.16.3, grammY 1.35.0, aiogram 3.18.0, python-telegram-bot 21.11.1. Current security candidate pins aiogram 3.34.0, aiohttp 3.14.5 and python-telegram-bot 22.4; see CI before treating the new versions as verified. This checks real API methods and command-handler dispatch in each framework against the same compiled Go runtime in separate local processes. Additional polling fixtures exercise actual framework-owned polling loops through source SDK adapters, two commands and a callback button with answer and clean shutdown. Full compatibility, latest releases, framework tests using installed artifacts and non-Linux framework CI remain unverified. Transitive lockfiles and OS/version matrix remain release work.

```sh
go build ./cmd/sandbox
npm install --prefix compatibility/node --ignore-scripts --no-audit --no-fund
node scripts/framework-smoke.mjs node
python -m pip install -r compatibility/python/requirements.txt
node scripts/framework-smoke.mjs python
```
No production credentials are used. The runtime binds loopback and never forwards to Telegram. CI installs dependencies from registries; subsequent local execution requires no Telegram account.


Native lifecycle and callback fixtures (POSIX shell, repository root, dependencies installed as above):
```sh
export TG_SANDBOX_BINARY="$PWD/sandbox"
node compatibility/node/polling.mjs telegraf
node compatibility/node/polling.mjs grammy
PYTHONPATH=sdk/python python compatibility/python/polling.py aiogram
PYTHONPATH=sdk/python python compatibility/python/polling.py ptb
```

The native polling fixtures additionally exercise /lifecycle: framework-native reply, edit, delete, text reply keyboard and removal after a real text handler. See docs/COMPATIBILITY.md for verified scope.

## Channel scenario (CI pending)
Pinned Telegraf, grammY, aiogram and python-telegram-bot exercise actual channel_post and edited_channel_post dispatch, sender_chat-only payloads, admin membership lookup, native posting/editing/deletion, title/description changes, acknowledgement, and leaveChat. Harness checks current shared state, history and no delivery after departure. Privacy enabled during channel test. No claims for media channels, complete ChatFullInfo or full Telegram parity.

## Stars payment scenario (CI pending)
Four pinned framework clients create an invoice, handle pre_checkout_query, acknowledge successful_payment, request a full refund, receive refunded_payment and acknowledge the queue. Harness checks both balances and charge identity. Telegraf generic native callApi and grammY raw API exercise newer methods without claiming convenience-wrapper support. No actual payments.

Pinned aiogram does not expose get_my_star_balance (observed CI 49083570463). Python scenarios split settlement and refund; independent harness checks interim merchant and buyer balances via local HTTP, while the pinned clients still execute invoice, answer and refund and dispatch the receipt events. No claim of native balance convenience method support.
