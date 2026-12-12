# Framework compatibility slice

Direct dependencies are pinned: Telegraf 4.16.3, grammY 1.35.0, aiogram 3.18.0, python-telegram-bot 21.11.1. This checks real API methods and command-handler dispatch in each framework against the same compiled Go runtime in separate local processes. It does not yet exercise each framework's continuously running polling lifecycle, full compatibility, latest releases, or packaged SDKs. Transitive lockfiles and OS/version matrix remain release work.

```sh
go build ./cmd/sandbox
npm install --prefix compatibility/node --ignore-scripts --no-audit --no-fund
node scripts/framework-smoke.mjs node
python -m pip install -r compatibility/python/requirements.txt
node scripts/framework-smoke.mjs python
```
No production credentials are used. The runtime binds loopback and never forwards to Telegram. CI installs dependencies from registries; subsequent local execution requires no Telegram account.

