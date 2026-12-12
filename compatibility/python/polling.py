"""Exercise native framework polling loops through the public source SDK."""
import asyncio
import os
import sys
from tg_sandbox import Sandbox

async def wait_until(check, task=None):
    async with asyncio.timeout(12):
        while True:
            if task is not None and task.done():
                task.result()
                raise RuntimeError("Polling stopped prematurely")
            if await check():
                return
            await asyncio.sleep(0.04)

async def scenario(sandbox, task=None):
    async def acknowledged():
        info = await asyncio.to_thread(sandbox.bot_api, "getWebhookInfo")
        return info["pending_update_count"] == 0

    expected = []
    for text in ("/start first", "/start second"):
        await asyncio.to_thread(sandbox.send_message, text)
        reply = "reply " + text
        async def replied():
            messages = await asyncio.to_thread(sandbox.messages)
            return any(m["from"]["is_bot"] and m["text"] == reply for m in messages)
        await wait_until(replied, task)
        expected.extend([text, reply])
    await wait_until(acknowledged, task)
    assert [m["text"] for m in await asyncio.to_thread(sandbox.messages)] == expected

async def aiogram(sandbox):
    from aiogram import Bot, Dispatcher
    from aiogram.filters import CommandStart
    ready = asyncio.Event()
    async with Bot(token=sandbox.token, session=sandbox.adapters.aiogram()) as bot:
        dp = Dispatcher()
        @dp.startup()
        async def startup():
            ready.set()
        @dp.message(CommandStart())
        async def start(message):
            await message.answer("reply " + message.text)
        task = asyncio.create_task(dp.start_polling(
            bot, polling_timeout=1, handle_signals=False,
            allowed_updates=["message"], close_bot_session=False))
        try:
            await asyncio.wait_for(ready.wait(), 8)
            await scenario(sandbox, task)
        finally:
            if not task.done():
                await asyncio.wait_for(dp.stop_polling(), 8)
            await asyncio.wait_for(task, 8)

async def ptb(sandbox):
    from telegram.ext import Application, CommandHandler
    opts = sandbox.adapters.ptb()
    app = (Application.builder().token(sandbox.token)
           .base_url(opts["base_url"]).base_file_url(opts["base_file_url"]).build())
    errors = []
    async def start(update, context):
        await update.message.reply_text("reply " + update.message.text)
    async def error(update, context):
        errors.append(type(context.error).__name__)
    app.add_handler(CommandHandler("start", start))
    app.add_error_handler(error)
    async with app:
        await app.start()
        try:
            await app.updater.start_polling(timeout=1, bootstrap_retries=0, allowed_updates=["message"])
            await scenario(sandbox)
            assert not errors, errors
        finally:
            if app.updater.running:
                await app.updater.stop()
            await app.stop()

async def main(kind):
    with Sandbox.start(os.environ["TG_SANDBOX_BINARY"]) as sandbox:
        try:
            await {"aiogram": aiogram, "ptb": ptb}[kind](sandbox)
            assert sandbox.bot_api("getUpdates", timeout=0) == []
        except Exception as exc:
            print(kind + " polling failed: " + str(exc).replace(sandbox.token, "[token]").replace(sandbox.config["control_key"], "[key]"), file=sys.stderr)
            raise SystemExit(1) from None
    print(kind + ": native polling, two commands, acknowledgements and shutdown passed")

if __name__ == "__main__":
    asyncio.run(main(sys.argv[1]))
