import asyncio
import os
import re
import sys

ROOT = os.environ["TG_TEST_API_ROOT"]
TOKEN = os.environ["TG_TEST_BOT_TOKEN"]
assert re.fullmatch(r"http://127\.0\.0\.1:\d+", ROOT)
assert re.fullmatch(r"123456:[a-f0-9]+", TOKEN)

BUSINESS_ID = os.environ.get("TG_TEST_BUSINESS_ID")

async def aiogram_business():
    from aiogram import Bot, Dispatcher
    from aiogram.client.session.aiohttp import AiohttpSession
    from aiogram.client.telegram import TelegramAPIServer

    async with Bot(token=TOKEN, session=AiohttpSession(api=TelegramAPIServer.from_base(ROOT))) as bot:
        dp = Dispatcher()
        handled = 0

        @dp.business_message()
        async def receive(message):
            nonlocal handled
            assert message.business_connection_id == BUSINESS_ID
            connection = await bot.get_business_connection(BUSINESS_ID)
            assert connection.is_enabled
            assert connection.rights and connection.rights.can_reply
            await bot.send_message(chat_id=message.chat.id, text="business reply from aiogram", business_connection_id=BUSINESS_ID)
            handled += 1

        updates = await bot.get_updates(timeout=1, allowed_updates=["business_message"])
        assert len(updates) == 1
        await dp.feed_update(bot, updates[0])
        assert handled == 1
        await bot.get_updates(offset=updates[0].update_id + 1, timeout=0)

async def ptb_business():
    from telegram import Update
    from telegram.ext import Application, TypeHandler

    app = (Application.builder().token(TOKEN)
           .base_url(ROOT + "/bot")
           .base_file_url(ROOT + "/file/bot").build())
    handled = 0

    async def receive(update, context):
        nonlocal handled
        message = update.business_message
        assert message.business_connection_id == BUSINESS_ID
        connection = await context.bot.get_business_connection(BUSINESS_ID)
        assert connection.is_enabled
        assert connection.rights and connection.rights.can_reply
        await context.bot.send_message(chat_id=message.chat.id, text="business reply from ptb", business_connection_id=BUSINESS_ID)
        handled += 1

    app.add_handler(TypeHandler(Update, receive))
    async with app:
        updates = await app.bot.get_updates(timeout=1, allowed_updates=["business_message"])
        assert len(updates) == 1
        await app.process_update(updates[0])
        assert handled == 1
        await app.bot.get_updates(offset=updates[0].update_id + 1, timeout=0)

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

async def webhook_receiver(dispatch, handled):
    from aiohttp import web
    done = asyncio.Event()
    errors = []

    async def receive(request):
        try:
            assert request.headers.get("X-Telegram-Bot-Api-Secret-Token") == "fixture_secret"
            await dispatch(await request.json())
            assert handled() == 1
            response = web.Response(status=204)
            await response.prepare(request)
            await response.write_eof()
            return response
        except Exception as exc:
            errors.append(exc)
            return web.Response(status=500)
        finally:
            done.set()

    app = web.Application(client_max_size=65536)
    app.router.add_post("/hook", receive)
    runner = web.AppRunner(app)
    await runner.setup()
    try:
        site = web.TCPSite(runner, "127.0.0.1", 0)
        await site.start()
        print("WEBHOOK_READY " + str(runner.addresses[0][1]), flush=True)
        await asyncio.wait_for(done.wait(), timeout=20)
        if errors:
            raise errors[0]
    finally:
        await runner.cleanup()

async def aiogram_webhook():
    from aiogram import Bot, Dispatcher
    from aiogram.client.session.aiohttp import AiohttpSession
    from aiogram.client.telegram import TelegramAPIServer
    from aiogram.filters import CommandStart

    async with Bot(token=TOKEN, session=AiohttpSession(api=TelegramAPIServer.from_base(ROOT))) as bot:
        dp = Dispatcher()
        count = 0

        @dp.message(CommandStart())
        async def start(message):
            nonlocal count
            await message.answer("webhook reply from aiogram")
            count += 1

        async def dispatch(payload):
            await dp.feed_raw_update(bot, payload)

        await webhook_receiver(dispatch, lambda: count)

async def ptb_webhook():
    from telegram import Update
    from telegram.ext import Application, CommandHandler

    app = (Application.builder().token(TOKEN)
           .base_url(ROOT + "/bot")
           .base_file_url(ROOT + "/file/bot").build())
    count = 0

    async def start(update, context):
        nonlocal count
        await update.message.reply_text("webhook reply from ptb")
        count += 1

    app.add_handler(CommandHandler("start", start))
    async with app:
        async def dispatch(payload):
            await app.process_update(Update.de_json(payload, app.bot))

        await webhook_receiver(dispatch, lambda: count)

async def media_fixture(kind):
    import base64
    data = b"framework media fixture"
    png = base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGP4z8AAAAMBAQDJ/pLvAAAAAElFTkSuQmCC")
    if kind == "aiogram":
        from aiogram import Bot
        from aiogram.types import BufferedInputFile
        from aiogram.client.session.aiohttp import AiohttpSession
        from aiogram.client.telegram import TelegramAPIServer
        async with Bot(token=TOKEN, session=AiohttpSession(api=TelegramAPIServer.from_base(ROOT))) as bot:
            document = await bot.send_document(100001, BufferedInputFile(data, filename="fixture.txt"))
            photo = await bot.send_photo(100001, BufferedInputFile(png, filename="fixture.png"))
            for file_id, expected in ((document.document.file_id, data), (photo.photo[0].file_id, png)):
                file = await bot.get_file(file_id)
                actual = await bot.download_file(file.file_path)
                assert actual.read() == expected
            reused = await bot.send_document(100001, document.document.file_id, caption="reused")
            assert reused.document.file_id == document.document.file_id
    elif kind == "ptb":
        from telegram import Bot, InputFile
        async with Bot(TOKEN, base_url=ROOT + "/bot", base_file_url=ROOT + "/file/bot") as bot:
            document = await bot.send_document(100001, InputFile(data, filename="fixture.txt"))
            photo = await bot.send_photo(100001, InputFile(png, filename="fixture.png"))
            for file_id, expected in ((document.document.file_id, data), (photo.photo[0].file_id, png)):
                file = await bot.get_file(file_id)
                assert bytes(await file.download_as_bytearray()) == expected
            reused = await bot.send_document(100001, document.document.file_id, caption="reused")
            assert reused.document.file_id == document.document.file_id
    else:
        raise ValueError("Unknown fixture")

async def group_fixture(kind):
    chat_id = int(os.environ["TG_TEST_GROUP_ID"])
    assert chat_id < 0
    handled = 0

    async def receive(bot, message):
        nonlocal handled
        assert message.chat.id == chat_id
        assert message.chat.type == "supergroup"
        assert await bot.get_chat_member_count(chat_id) == 3
        assert (await bot.get_chat_member(chat_id, message.from_user.id)).status == "member"
        if kind == "aiogram":
            from aiogram.types import ReplyParameters
        else:
            from telegram import ReplyParameters
        response = await bot.send_message(chat_id=chat_id, text="group reply from " + kind, reply_parameters=ReplyParameters(message_id=message.message_id))
        await bot.edit_message_text(chat_id=chat_id, message_id=response.message_id, text="edited group reply from " + kind)
        await bot.ban_chat_member(chat_id=chat_id, user_id=message.from_user.id)
        assert (await bot.get_chat_member(chat_id, message.from_user.id)).status == "kicked"
        handled += 1

    if kind == "aiogram":
        from aiogram import Bot, Dispatcher
        from aiogram.client.session.aiohttp import AiohttpSession
        from aiogram.client.telegram import TelegramAPIServer
        from aiogram.filters import CommandStart
        async with Bot(token=TOKEN, session=AiohttpSession(api=TelegramAPIServer.from_base(ROOT))) as bot:
            dp = Dispatcher()

            @dp.message(CommandStart())
            async def start(message):
                await receive(bot, message)

            updates = await bot.get_updates(timeout=1, allowed_updates=["message"])
            assert len(updates) == 1
            await dp.feed_update(bot, updates[0])
            assert handled == 1
            await bot.get_updates(offset=updates[0].update_id + 1, timeout=0)
    elif kind == "ptb":
        from telegram.ext import Application, CommandHandler
        app = (Application.builder().token(TOKEN)
               .base_url(ROOT + "/bot")
               .base_file_url(ROOT + "/file/bot").build())

        async def start(update, context):
            await receive(context.bot, update.message)

        app.add_handler(CommandHandler("start", start))
        async with app:
            updates = await app.bot.get_updates(timeout=1, allowed_updates=["message"])
            assert len(updates) == 1
            await app.process_update(updates[0])
            assert handled == 1
            await app.bot.get_updates(offset=updates[0].update_id + 1, timeout=0)
    else:
        raise ValueError("Unknown fixture")

async def channel_fixture(kind):
    channel_id = int(os.environ["TG_TEST_CHANNEL_ID"])
    assert channel_id < 0
    handled = []

    async def receive(bot, message, edited):
        assert message.chat.id == channel_id
        assert message.chat.type == "channel"
        assert message.sender_chat.id == channel_id
        assert message.from_user is None
        assert message.text == ("Edited announcement" if edited else "Channel announcement")
        handled.append(message.message_id)
        if not edited:
            return
        membership = await bot.get_chat_member(channel_id, 123456)
        assert membership.status == "administrator"
        assert membership.can_post_messages and membership.can_change_info
        response = await bot.send_message(channel_id, "channel reply from " + kind)
        assert response.sender_chat.id == channel_id
        await bot.edit_message_text(chat_id=channel_id, message_id=response.message_id, text="edited channel reply from " + kind)
        temporary = await bot.send_message(channel_id, "temporary channel post")
        await bot.delete_message(channel_id, temporary.message_id)
        await bot.set_chat_title(channel_id, "Renamed by " + kind)
        await bot.set_chat_description(channel_id, "Local description from " + kind)

    async def run(bot, dispatch):
        updates = await bot.get_updates(timeout=1, allowed_updates=["channel_post", "edited_channel_post"])
        assert len(updates) == 2
        for update in updates:
            await dispatch(update)
        assert len(handled) == 2 and handled[0] == handled[1]
        assert not await bot.get_updates(offset=updates[1].update_id + 1, timeout=0)
        await bot.leave_chat(channel_id)

    if kind == "aiogram":
        from aiogram import Bot, Dispatcher
        from aiogram.client.session.aiohttp import AiohttpSession
        from aiogram.client.telegram import TelegramAPIServer
        async with Bot(token=TOKEN, session=AiohttpSession(api=TelegramAPIServer.from_base(ROOT))) as bot:
            dp = Dispatcher()

            @dp.channel_post()
            async def post(message):
                await receive(bot, message, False)

            @dp.edited_channel_post()
            async def edit(message):
                await receive(bot, message, True)

            async def dispatch(update):
                await dp.feed_update(bot, update)

            await run(bot, dispatch)
    elif kind == "ptb":
        from telegram import Update
        from telegram.ext import Application, TypeHandler
        app = (Application.builder().token(TOKEN)
               .base_url(ROOT + "/bot")
               .base_file_url(ROOT + "/file/bot").build())

        async def post(update, context):
            edited = update.edited_channel_post is not None
            await receive(context.bot, update.edited_channel_post if edited else update.channel_post, edited)

        app.add_handler(TypeHandler(Update, post))
        async with app:
            await run(app.bot, app.process_update)
    else:
        raise ValueError("Unknown fixture")

async def payment_fixture(kind):
    phase = os.environ["TG_TEST_PAYMENT"]
    handled = []
    recurring = phase in ("subscription-first", "subscription-renewal")
    first = phase == "subscription-first"

    async def receive(bot, update):
        if update.pre_checkout_query:
            if recurring:
                assert first
                q = update.pre_checkout_query
                assert q.invoice_payload == "framework-monthly" and q.total_amount == 10 and q.currency == "XTR"
                await bot.answer_pre_checkout_query(q.id, True)
                handled.append("checkout")
                return
            q = update.pre_checkout_query
            assert q.invoice_payload == "framework-order" and q.total_amount == 25
            await bot.answer_pre_checkout_query(q.id, True)
            handled.append("checkout")
        elif update.message and update.message.successful_payment:
            p = update.message.successful_payment
            if recurring:
                assert update.message.chat.id == 100001
                assert p.total_amount == 10 and p.currency == "XTR" and p.invoice_payload == "framework-monthly"
                assert p.is_recurring is True and bool(p.is_first_recurring) == first
                expiry = p.subscription_expiration_date
                # aiogram and PTB deserialize Unix dates into datetime objects.
                assert int(expiry.timestamp() if hasattr(expiry, "timestamp") else expiry) == int(os.environ["TG_TEST_SUBSCRIPTION_EXPIRY"])
                handled.append("receipt")
                return
            assert p.total_amount == 25
            # The pinned aiogram release lacks get_my_star_balance.
            # The harness verifies the settled balance before the refund phase.
            handled.append("paid")
        elif update.message and update.message.refunded_payment:
            assert update.message.refunded_payment.total_amount == 25
            handled.append("refunded")

    async def run(bot, dispatch, price):
        if phase == "invoice":
            m = await bot.send_invoice(chat_id=100001, title="Framework item", description="Local only", payload="framework-order", currency="XTR", provider_token="", prices=[price])
            assert m.invoice.currency == "XTR"
            return
        if recurring:
            expected = ["checkout", "receipt"] if first else ["receipt"]
        elif phase == "refund":
            await bot.refund_star_payment(user_id=100001, telegram_payment_charge_id=os.environ["TG_TEST_PAYMENT_CHARGE"])
            expected = ["refunded"]
        else:
            expected = ["checkout", "paid"]
        offset = 0
        for _ in expected:
            updates = await bot.get_updates(offset=offset, timeout=1, allowed_updates=["message", "pre_checkout_query"])
            assert len(updates) == 1
            await dispatch(updates[0])
            offset = updates[0].update_id + 1
        assert handled == expected
        assert not await bot.get_updates(offset=offset, timeout=0)

    if kind == "aiogram":
        from aiogram import Bot, Dispatcher
        from aiogram.types import LabeledPrice
        from aiogram.client.session.aiohttp import AiohttpSession
        from aiogram.client.telegram import TelegramAPIServer
        async with Bot(token=TOKEN, session=AiohttpSession(api=TelegramAPIServer.from_base(ROOT))) as bot:
            dp = Dispatcher()

            @dp.pre_checkout_query()
            async def checkout(query, event_update):
                await receive(bot, event_update)

            @dp.message()
            async def receipt(message, event_update):
                await receive(bot, event_update)

            async def dispatch(update):
                await dp.feed_update(bot, update)

            await run(bot, dispatch, LabeledPrice(label="Item", amount=25))
    elif kind == "ptb":
        from telegram import Update, LabeledPrice
        from telegram.ext import Application, TypeHandler
        app = (Application.builder().token(TOKEN)
               .base_url(ROOT + "/bot")
               .base_file_url(ROOT + "/file/bot").build())

        async def dispatch(update, context):
            await receive(context.bot, update)

        app.add_handler(TypeHandler(Update, dispatch))
        async with app:
            await run(app.bot, app.process_update, LabeledPrice("Item", 25))
    else:
        raise ValueError("Unknown fixture")

if __name__ == "__main__":
    kind = sys.argv[1]
    fixtures = {"aiogram": aiogram_business, "ptb": ptb_business} if BUSINESS_ID else {"aiogram": aiogram_fixture, "ptb": ptb_fixture}
    if os.environ.get("TG_TEST_WEBHOOK") == "1":
        fixtures = {"aiogram": aiogram_webhook, "ptb": ptb_webhook}
    if os.environ.get("TG_TEST_PAYMENT"):
        asyncio.run(payment_fixture(kind))
    elif os.environ.get("TG_TEST_CHANNEL_ID"):
        asyncio.run(channel_fixture(kind))
    elif os.environ.get("TG_TEST_GROUP_ID"):
        asyncio.run(group_fixture(kind))
    elif os.environ.get("TG_TEST_MEDIA") == "1":
        asyncio.run(media_fixture(kind))
    else:
        asyncio.run(fixtures[kind]())
    print(kind + " command dispatch passed")

