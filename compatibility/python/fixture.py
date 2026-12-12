import asyncio
import os
import re
import sys

ROOT = os.environ["TG_TEST_API_ROOT"]
TOKEN = os.environ["TG_TEST_BOT_TOKEN"]
assert re.fullmatch(r"http://127\.0\.0\.1:\d+", ROOT)
assert re.fullmatch(r"123456:[a-f0-9]+", TOKEN)

async def aiogram_fixture():
    from aiogram import Bot, Dispatcher
    from aiogram.client.session.aiohttp import AiohttpSession
    from aiogram.client.telegram import TelegramAPIServer
    from aiogram.filters import CommandStart

    session = AiohttpSession(api=TelegramAPIServer.from_base(ROOT))
    async with Bot(token=TOKEN, session=session) as bot:
        dp = Dispatcher()

        @dp.message(CommandStart())
        async def start(message):
            await message.answer("reply from aiogram")

        assert (await bot.get_me()).username == "sandbox_fixture_bot"
        await bot.delete_webhook(drop_pending_updates=False)
        updates = await bot.get_updates(timeout=1, allowed_updates=["message"])
        assert len(updates) == 1
        await dp.feed_update(bot, updates[0])
        await bot.get_updates(offset=updates[0].update_id + 1, timeout=0)

async def ptb_fixture():
    from telegram.ext import Application, CommandHandler

    app = (Application.builder().token(TOKEN)
           .base_url(ROOT + "/bot")
           .base_file_url(ROOT + "/file/bot").build())

    async def start(update, context):
        await update.message.reply_text("reply from ptb")

    app.add_handler(CommandHandler("start", start))
    async with app:
        await app.bot.delete_webhook(drop_pending_updates=False)
        updates = await app.bot.get_updates(timeout=1, allowed_updates=["message"])
        assert len(updates) == 1
        await app.process_update(updates[0])
        await app.bot.get_updates(offset=updates[0].update_id + 1, timeout=0)

if __name__ == "__main__":
    kind = sys.argv[1]
    asyncio.run({"aiogram": aiogram_fixture, "ptb": ptb_fixture}[kind]())
    print(kind + " command dispatch passed")

