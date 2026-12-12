# Product specification

TG Sandbox is a local-first, stateful Telegram Bot API simulator with a Telegram-inspired Studio, native Python and Node.js integrations, a deterministic test SDK and MCP. Developers should change the test endpoint/token, not business logic. No real account, real payment or external Telegram call is required for local runs.

## Scope and priorities
| Milestone | Scope |
| --- | --- |
| P0 proof of concept | getMe, getUpdates, sendMessage, fake tokens, one chat, four real framework examples, npm/PyPI binary packaging spike |
| P1 MVP | Private chats, users, Premium flag, commands, deep links, reply/inline keyboards, callbacks, edit/delete/reply, HTML/MarkdownV2 entities, photos/documents, file download, groups and roles, polling/webhooks, BotFather-style settings, API inspector, strict errors, snapshots, MCP and test runner |
| P2 Business release | User Business switch, bot eligibility, connected accounts, chat selection, BusinessBotRights, 24-hour reply window, business_connection/business_message/edited_business_message/deleted_business_messages, enable/disable transitions; virtual time and negative tests |
| P3 expanded Bot API | Supergroups, channels, permissions, privacy mode, inline queries, topics, join requests, reactions, polls, contacts, location, forwards, media groups, stickers, chat actions, rate limits and network faults |
| P4 Mini Apps and payments | Signed test initData, platform/theme/viewport, WebApp bridge, storage, MainButton/BackButton, virtual invoices, Stars, shipping/pre-checkout, refunds and subscriptions; no money movement |
| P5 advanced | Gifts, stories, paid media, boosts, advanced business automation, passport only with synthetic data, Telegram Login research, feature-specific contract coverage |
| Research only | GramJS, Telethon, Pyrogram, Hydrogram, TDLib via separate MTProto investigation; calls and secret chats excluded |

Business is a product differentiator: include a vertical slice early after P0, before broad API expansion. The UI toggle must cause real state transitions, update delivery and permissions checks, not decorative changes. Distinguish bot configuration, account settings, chat membership and connection-specific rights. Never fabricate Telegram wire fields.

## UX
Studio: account switcher, chat list, messenger, BotFather-style manager, account/group/business settings, inspector, scenarios, network and time controls, Mini App runner and compatibility report. Test fixtures are synthetic, reproducible and isolated. The visual design of the marketing site is separate from the Studio. Public website contains no live control API.

## Quality
Every method has a registry status: unsupported, schema-only, simulated, verified. Unknown behavior is explicit and strict; never silently return success. Version and verify against official documentation and opt-in isolated Telegram test accounts. No blanket parity claim.

References: https://core.telegram.org/bots/api ; https://core.telegram.org/bots/webapps ; https://core.telegram.org/bots/payments-stars ; https://core.telegram.org/api/bots/business ; https://github.com/tdlib/telegram-bot-api .


## Brand and licensing constraints

The Studio, virtual BotFather, simulated Stars and Premium features must use original or licensed generic visuals, synthetic identities and plain-text compatibility labels. No official Telegram or other third-party logos or confusingly similar copies are permitted. Follow [brand and trademark policy](TRADEMARKS.md); Apache-2.0 applies to project code subject to third-party license obligations.
