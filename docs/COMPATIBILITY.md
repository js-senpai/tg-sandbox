# Compatibility target matrix

All targets are **planned / unverified**. Configurability alone does not imply compatibility. Pin exact framework versions before testing and publish CI evidence per version, platform and transport.

| Ecosystem | Framework | Integration approach |
| --- | --- | --- |
| Node | Telegraf | telegram.apiRoot |
| Node | grammY | client.apiRoot |
| Node | node-telegram-bot-api | baseApiUrl; verify major versions independently |
| Node | NestJS / nestjs-telegraf | Telegraf options through module configuration |
| Node | GramIO | API base URL; verify selected version |
| Python | aiogram 3 | TelegramAPIServer.from_base + AiohttpSession |
| Python | python-telegram-bot | base_url and base_file_url |
| Python | pyTelegramBotAPI / AsyncTeleBot | API helper URL configuration; avoid unsafe global mutation in parallel tests |
| Python | aiogram 2 | legacy session adapter; later |
| Any | Custom HTTP clients | explicit Bot API base URL and test token |
| Research | GramJS, Telethon, Pyrogram, Hydrogram, TDLib | MTProto, not Bot API; no compatibility claim |

Test suite for each: getMe/init, polling and webhook where supported, command, callback, reply/edit/delete, multipart upload and download, error 400/403/429, shutdown and isolated concurrent instances. Business and payment tests only where framework version supports them.

SDK interfaces must be lazy-loaded/optional; never require all frameworks. Document adapter-specific behavior and any unsupported global configuration. Verify sources at pinned versions: https://docs.aiogram.dev/ ; https://docs.python-telegram-bot.org/ ; https://grammy.dev/ ; https://telegraf.js.org/ ; https://gramio.dev/ ; https://pytba.readthedocs.io/ .

