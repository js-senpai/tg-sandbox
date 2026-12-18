# Local development

Use Node.js 22.13 or newer with `node:sqlite`, or Python 3.10 or newer with `sqlite3`. From the repository root, start one engine on an available loopback port:

```sh
node sdk/node/engine-cli.cjs -port 0 -json
PYTHONPATH=sdk/python python -m tg_sandbox.engine_cli
```

Use the printed local API origin with `/studio/` to open Studio. Keep the synthetic bot token and control key private. Send a message from Studio and use your bot's local API configuration to receive and answer it.

Use `-db /path/to/state.sqlite` with Node.js or `--db /path/to/state.sqlite` with Python for optional persistence. Use a private directory and one active writer per database. Each engine uses its own storage format. For historical databases use the [matching source release](https://github.com/js-senpai/tg-sandbox/releases).

See [native engine development](NATIVE-ENGINES.md) for SDK examples, test commands and release preparation.
