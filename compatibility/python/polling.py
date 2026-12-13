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
    await asyncio.to_thread(sandbox.send_message, "/menu")
    async def menu_ready():
        return any(m["text"] == "Choose" for m in await asyncio.to_thread(sandbox.messages))
    await wait_until(menu_ready, task)
    menu = next(m for m in await asyncio.to_thread(sandbox.messages) if m["text"] == "Choose")
    query = await asyncio.to_thread(sandbox.click_button, menu["message_id"], 0, 0)
    async def callback_handled():
        return any(m["text"] == "Callback handled" for m in await asyncio.to_thread(sandbox.messages))
    await wait_until(callback_handled, task)
    answer = next(c for c in await asyncio.to_thread(sandbox.callbacks) if c["id"] == query["id"])
    assert answer["answered"] and answer["text"] == "Confirmed"
    await wait_until(acknowledged, task)
    assert [m["text"] for m in await asyncio.to_thread(sandbox.messages)] == expected + ["/menu", "Choose", "Callback handled"]
    await asyncio.to_thread(sandbox.send_message, "/lifecycle")
    async def keyboard_ready():
        return await asyncio.to_thread(sandbox.reply_keyboard, 100001) is not None
    await wait_until(keyboard_ready, task)
    assert (await asyncio.to_thread(sandbox.reply_keyboard, 100001))["keyboard"] == [["Yes"]]
    assert not any(m["text"] in ("Draft", "Edited") for m in await asyncio.to_thread(sandbox.messages))
    await asyncio.to_thread(sandbox.press_reply_button, 100001, 0, 0)
    async def accepted():
        return any(m["text"] == "Accepted" for m in await asyncio.to_thread(sandbox.messages))
    await wait_until(accepted, task)
    assert await asyncio.to_thread(sandbox.reply_keyboard, 100001) is None
    await wait_until(acknowledged, task)
    plan = {"version": 1, "steps": [
        {"op": "send_message", "user_id": 100001, "text": "/menu"},
        {"op": "expect_message", "user_id": 100001, "text": "Choose", "timeout_ms": 2000},
        {"op": "click_inline", "row": 0, "column": 0},
        {"op": "expect_message", "user_id": 100001, "text": "Callback handled", "timeout_ms": 2000},
        {"op": "send_message", "user_id": 100001, "text": "/lifecycle"},
        {"op": "expect_message", "user_id": 100001, "text": "Pick", "timeout_ms": 2000},
        {"op": "press_reply", "user_id": 100001, "row": 0, "column": 0},
        {"op": "expect_message", "user_id": 100001, "text": "Accepted", "timeout_ms": 2000},
    ]}
    report = await asyncio.to_thread(sandbox.run_scenario, plan)
    assert report["passed"], report
    assert len(report["steps"]) == 8
    assert await asyncio.to_thread(sandbox.reply_keyboard, 100001) is None
    assert (await asyncio.to_thread(sandbox.callbacks))[-1]["answered"]
    await wait_until(acknowledged, task)
    print("native scenario runner passed")

async def rate_limit_retry(sandbox, bot, kind):
    from datetime import timedelta
    await asyncio.to_thread(sandbox.set_fault, {"method": "sendMessage", "kind": "rate_limit", "count": 1, "retry_after": 1})
    if kind == "aiogram":
        from aiogram.exceptions import TelegramRetryAfter as RetryError
    else:
        from telegram.error import RetryAfter as RetryError
    try:
        await bot.send_message(100001, "retry verified")
    except RetryError as exc:
        retry = exc.retry_after
        seconds = retry.total_seconds() if isinstance(retry, timedelta) else retry
        assert seconds == 1
    else:
        raise AssertionError("expected rate limit")
    assert not any(m.get("text") == "retry verified" for m in await asyncio.to_thread(sandbox.messages))
    await asyncio.sleep(seconds)
    await bot.send_message(100001, "retry verified")
    assert sum(m.get("text") == "retry verified" for m in await asyncio.to_thread(sandbox.messages)) == 1
    print(kind + ": native rate limit decoding and explicit retry passed")

async def aiogram(sandbox):
    from aiogram import Bot, Dispatcher
    from aiogram.filters import CommandStart, Command
    from aiogram import F
    from aiogram.types import InlineKeyboardMarkup, InlineKeyboardButton, ReplyKeyboardMarkup, KeyboardButton, ReplyKeyboardRemove, ReplyParameters
    ready = asyncio.Event()
    async with Bot(token=sandbox.token, session=sandbox.adapters.aiogram()) as bot:
        dp = Dispatcher()
        @dp.startup()
        async def startup():
            ready.set()
        @dp.message(CommandStart())
        async def start(message):
            await message.answer("reply " + message.text)
        @dp.message(Command("menu"))
        async def menu(message):
            await message.answer("Choose", reply_markup=InlineKeyboardMarkup(inline_keyboard=[[InlineKeyboardButton(text="Confirm", callback_data="confirm")]]))
        @dp.callback_query(F.data == "confirm")
        async def callback(query):
            await query.answer("Confirmed")
            await query.message.answer("Callback handled")
        @dp.message(Command("lifecycle"))
        async def lifecycle(message):
            draft = await message.answer("Draft", reply_parameters=ReplyParameters(message_id=message.message_id))
            await draft.edit_text("Edited")
            await draft.delete()
            await message.answer("Pick", reply_markup=ReplyKeyboardMarkup(keyboard=[[KeyboardButton(text="Yes")]], one_time_keyboard=True))
        @dp.message(F.text == "Yes")
        async def yes(message):
            await message.answer("Accepted", reply_markup=ReplyKeyboardRemove(remove_keyboard=True))
        task = asyncio.create_task(dp.start_polling(
            bot, polling_timeout=1, handle_signals=False,
            allowed_updates=["message", "callback_query"], close_bot_session=False))
        try:
            await asyncio.wait_for(ready.wait(), 8)
            await scenario(sandbox, task)
        finally:
            if not task.done():
                await asyncio.wait_for(dp.stop_polling(), 8)
            await asyncio.wait_for(task, 8)
        await rate_limit_retry(sandbox, bot, 'aiogram')

async def ptb(sandbox):
    from telegram.ext import Application, CommandHandler, CallbackQueryHandler, MessageHandler, filters
    from telegram import InlineKeyboardMarkup, InlineKeyboardButton, ReplyKeyboardMarkup, KeyboardButton, ReplyKeyboardRemove, ReplyParameters
    opts = sandbox.adapters.ptb()
    app = (Application.builder().token(sandbox.token)
           .base_url(opts["base_url"]).base_file_url(opts["base_file_url"]).build())
    errors = []
    async def start(update, context):
        await update.message.reply_text("reply " + update.message.text)
    async def error(update, context):
        errors.append(type(context.error).__name__)
    async def menu(update, context):
        await update.message.reply_text("Choose", reply_markup=InlineKeyboardMarkup([[InlineKeyboardButton("Confirm", callback_data="confirm")]]))
    async def callback(update, context):
        await update.callback_query.answer("Confirmed")
        await update.callback_query.message.reply_text("Callback handled")
    async def lifecycle(update, context):
        draft = await update.message.reply_text("Draft", reply_parameters=ReplyParameters(message_id=update.message.message_id))
        await draft.edit_text("Edited")
        await draft.delete()
        await update.message.reply_text("Pick", reply_markup=ReplyKeyboardMarkup([[KeyboardButton("Yes")]], one_time_keyboard=True))
    async def yes(update, context):
        await update.message.reply_text("Accepted", reply_markup=ReplyKeyboardRemove())
    app.add_handler(CommandHandler("lifecycle", lifecycle))
    app.add_handler(MessageHandler(filters.Regex("^Yes$"), yes))
    app.add_handler(CommandHandler("start", start))
    app.add_handler(CommandHandler("menu", menu))
    app.add_handler(CallbackQueryHandler(callback, pattern="^confirm$"))
    app.add_error_handler(error)
    async with app:
        await app.start()
        try:
            await app.updater.start_polling(timeout=1, bootstrap_retries=0, allowed_updates=["message", "callback_query"])
            await scenario(sandbox)
            assert not errors, errors
        finally:
            if app.updater.running:
                await app.updater.stop()
            await app.stop()
        await rate_limit_retry(sandbox, app.bot, 'ptb')

async def main(kind):
    with Sandbox.start(os.environ["TG_SANDBOX_BINARY"]) as sandbox:
        try:
            await {"aiogram": aiogram, "ptb": ptb}[kind](sandbox)
            assert sandbox.bot_api("getUpdates", timeout=0) == []
        except Exception as exc:
            print(kind + " polling failed: " + str(exc).replace(sandbox.token, "[token]").replace(sandbox.config["control_key"], "[key]"), file=sys.stderr)
            raise SystemExit(1) from None
    print(kind + ": native polling, commands, inline callback, message lifecycle, reply keyboard, acknowledgements and shutdown passed")

if __name__ == "__main__":
    asyncio.run(main(sys.argv[1]))
