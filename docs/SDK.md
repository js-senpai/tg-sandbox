# Native SDK development guide

For the new Node.js and Python engines, see [native engine development](NATIVE-ENGINES.md) and the package READMEs. The instructions below describe the historical Go reference and published source wrappers. Their binary arguments do not apply to the new packages.

The native SDKs accept a startup timeout. Node uses milliseconds in `Sandbox.start({timeout: 10000})` and Python uses seconds in `Sandbox.start(timeout=10)`. Both default to 10 seconds. The deadline includes elapsed initialization and bounds readiness checks. Synchronous database initialization cannot be interrupted; if it exceeds the deadline, startup closes the engine and reports a timeout after initialization returns.

Status: development-only, unpublished. The SDKs share the same Go runtime, startup protocol and HTTP Control API. They do not implement Telegram behavior separately. No Telegram account, BotFather token or internet connection to Telegram is needed.

## Source checkout

Build the native executable:
```sh
go build -o sandbox-sdk.exe ./cmd/sandbox
```
Use the explicit executable path in the examples below. Packaged development artifacts can omit the path. Package names are provisional and not published.

### Node.js (22+)

```js
import { Sandbox } from './sdk/node/index.mjs';

const sandbox = await Sandbox.start({ binary: './sandbox-sdk.exe' });
try {
  await sandbox.sendMessage('/start');
  console.log(await sandbox.messages());
} finally {
  await sandbox.stop();
}
```

CommonJS uses require('./sdk/node/index.cjs'). Type declarations are provided. Telegraf constructor options: sandbox.adapters.telegraf(); grammY constructor options: sandbox.adapters.grammy(). Use sandbox.token for the synthetic bot token, never a production token. The adapters do not own the bot lifecycle; start/stop your framework separately.

### Python (3.10+)

Set PYTHONPATH to sdk/python or install an unpublished development wheel in an isolated environment.

```python
from tg_sandbox import Sandbox

with Sandbox.start("./sandbox-sdk.exe") as sandbox:
    sandbox.send_message("/start")
    print(sandbox.messages())
```

The SDK is synchronous. Async applications can use asyncio.to_thread to call SDK operations. sandbox.adapters.aiogram() lazily imports aiogram and constructs an AiohttpSession; the caller owns its lifecycle. sandbox.adapters.ptb() returns base_url and base_file_url options for ApplicationBuilder. Both use sandbox.token.

## Lifecycle and safety

- start launches one independent child on a random IPv4 loopback port; a versioned machine-readable startup record provides API root, synthetic bot token and control key.
- attach validates the loopback origin and both credentials; it verifies readiness, protocol version and actual endpoints. Closing an attached client does not terminate the owner.
- stop/close terminates an owned process and prevents further requests through that client. Explicit lifecycle cleanup is required; no guarantee of cleanup after an abrupt host crash.
- config contains local credentials; never log or commit it. Bot API calls do not follow redirects or use proxy configuration. Only explicit loopback URLs are accepted.
- botApi/bot_api accepts method names and JSON parameters, not arbitrary URLs. Unsupported methods are rejected by the runtime.
- The SDK wraps the local runtime: multiple bots and users, bounded state, optional SQLite, selected local webhook delivery, media, Business, Mini Apps, Stars and test automation. The sections below describe the supported subsets; no full API parity.

## Development packaging spike

```sh
python -m pip install setuptools==75.8.0 wheel==0.45.1
python scripts/package-sdk.py
python scripts/test-installed-sdk.py
```

The script builds a native Go executable with CGO disabled for the host, packages it into the platform-specific npm runtime package and a platform-tagged Python wheel, and produces SHA-256 manifest data in dist/sdk. The offline smoke verifies archive and embedded/installed executable hashes against the manifest as well as the notice bundle. It does not publish. The root npm SDK uses optionalDependencies with OS/CPU selectors; the Python wheel includes the executable. Install both npm tarballs locally with npm install --offline --ignore-scripts and the wheel with pip install --no-index --no-deps. The smoke harness does this in isolated temporary environments. After installation use Sandbox.start() without an executable path.

Native Linux wheel tags are not manylinux certification. macOS and Windows tags are architecture-specific. Actual tested OS/architecture combinations are recorded by CI; additional architectures and release signing are not implied. No public package names or registry release are authorized.

## Verification

```sh
# Set TG_SANDBOX_BINARY to the absolute path of the compiled executable.
node --test sdk/node/test/*.test.cjs
# Set PYTHONPATH=sdk/python (platform-specific shell syntax).
python -m unittest discover -s sdk/python/tests -v
```

See docs/STATUS.md and the CI runs for verified results. Source-only SDK tests check real child processes, attach/stop ownership, isolation, synthetic credential validation and message roundtrips. Native framework lifecycle and callback scenarios through SDK adapters passed for four pinned framework versions on Linux. See docs/COMPATIBILITY.md.


## Simulate an inline button

A bot sends a message with reply_markup.inline_keyboard containing callback_data buttons. The test client selects a real stored button using message ID, zero-based row and column. This enqueues a callback_query update when subscribed. The bot can answer using answerCallbackQuery and the test can inspect the actual stored answer.

Node: await sandbox.clickButton(messageId, 0, 0); await sandbox.callbacks(). Python: sandbox.click_button(message_id, 0, 0); sandbox.callbacks(). The click returns the callback query object. No arbitrary callback data injection. Current slice supports text and show_alert answers; nonzero cache_time, URL/Web App buttons and expiry are unsupported. State can be persisted via the database option. Studio renders supported inline callback buttons.

## Persistent environments and virtual accounts

The default is ephemeral. Start with databasePath (Node) or database_path (Python) to restore a SQLite environment. One active writer per database; state is persisted before mutations are acknowledged. Credentials rotate on restart. SQLite uses schema-v2 relational identities/memberships and a bot registry alongside per-bot domain snapshots; not every entity is relational.

Node (development SDK):
```js
const sandbox = await Sandbox.start({binary: './sandbox-sdk.exe', databasePath: './sandbox.sqlite'});
try {
  const alice = await sandbox.createUser({first_name: 'Alice', language_code: 'en', is_premium: true});
  await sandbox.sendMessage('/start', alice.user.id);
  console.log(await sandbox.messages(alice.user.id));
  await sandbox.updateUserSettings(alice.user.id, {blocked: true});
} finally { await sandbox.stop(); }
```
Python:
```python
with Sandbox.start('./sandbox-sdk.exe', database_path='./sandbox.sqlite') as sandbox:
    alice = sandbox.create_user('Alice', language_code='en', is_premium=True)
    user_id = alice['user']['id']
    sandbox.send_message('/start', user_id=user_id)
    print(sandbox.messages(user_id))
    sandbox.update_user_settings(user_id, blocked=True)
```
New users must initiate a private chat; blocked users cannot interact until explicitly unblocked. The default test user 100001 remains pre-started. Without a chat ID, history returns all messages for this sandbox. Account list methods users() return user, started and blocked. Premium is represented in User.is_premium, not a full subscription simulation. Blocking does not generate my_chat_member events yet. Python retries only transient connection reset/abort on read-only calls, at most twice after the first attempt; mutating methods and getUpdates are never automatically retried. Studio provides account selection.

## Message lifecycle and reply keyboards

Bot API supports same-chat text replies (reply_parameters with message_id and optional allow_sending_without_reply; legacy reply_to_message_id), bot-owned editMessageText, editMessageReplyMarkup and private deleteMessage under 48 hours. Inline markup omitted in edit clears it in this slice. The historical reply snapshot contains at most one level. Deleted messages are removed from control history, not from already enqueued updates. User edits and edited_message updates are not implemented. Reply-keyboard-origin message edit restrictions and full Telegram parity are not yet modeled.

Node:
```js
const incoming = await sandbox.sendMessage('Question');
const answer = await sandbox.botApi('sendMessage', {
  chat_id: 100001, text: 'Draft',
  reply_parameters: {message_id: incoming.message_id}
});
await sandbox.botApi('editMessageText', {chat_id: 100001, message_id: answer.message_id, text: 'Updated'});
await sandbox.botApi('deleteMessage', {chat_id: 100001, message_id: answer.message_id});
await sandbox.botApi('sendMessage', {
  chat_id: 100001, text: 'Choose',
  reply_markup: {keyboard: [[{text: 'Yes'}]], one_time_keyboard: true}
});
const keyboard = await sandbox.replyKeyboard(100001);
await sandbox.pressReplyButton(100001, 0, 0);
```
Python equivalent: sandbox.reply_keyboard(chat_id) and sandbox.press_reply_button(chat_id, row, column). Rows and columns are zero-based. Read returns null/None when no keyboard is active. Press enqueues a message update if subscribed, not callback_query. One-time keyboard press marks the keyboard hidden, and another explicit press models reopening it. ReplyKeyboardRemove clears it. Resize is metadata; no complete client visibility simulation, selective, persistent, special contact/location/poll/WebApp buttons or ForceReply. Each chat has independent keyboard state, persisted when SQLite is enabled. The UI is intentionally unchanged.

## Multiple bots in one environment

Node:
```js
const root = await Sandbox.start({binary: './sandbox-sdk.exe', databasePath: './sandbox.sqlite'});
try {
  const support = await root.createBot({first_name: 'Support Bot', username: 'support_test_bot'});
  try {
    await support.sendMessage('/start');
    console.log(await support.messages());
    console.log(await root.listBots());
    // Use support.token and support.adapters.grammy() in your actual bot.
  } finally { await support.stop(); }
} finally { await root.stop(); }
```
Python:
```python
with Sandbox.start('./sandbox-sdk.exe', database_path='./sandbox.sqlite') as root:
    with root.create_bot('Support Bot', 'support_test_bot') as support:
        support.send_message('/start')
        print(support.messages())
        print(root.list_bots())
```
Use root.forBot(botId) or root.for_bot(bot_id) to reconnect to an existing bot, including after restart. The ID is exposed as botId/bot_id. A child client is non-owning. Each bot has its own token, queue, filter, history, users, keyboard and callback state. New virtual user IDs are environment-wide; legacy IDs and fixture user 100001 remain partition-local until eligible explicit linking. Maximum 32 bots including default. Bot deletion, manual token rotation and complete BotFather parity are not claimed. Groups and channels have a separate supported subset. The control key gives access to the entire environment, even through a scoped SDK client. Never expose it to untrusted bot code. Tokens rotate on process restart; list methods return profiles only. Studio provides a bot selector.


## Shared virtual users

New virtual user IDs and usernames are allocated across the environment. Use `await target.attachUser(user.user.id, source.botId)` in Node or `target.attach_user(user['user']['id'], source.bot_id)` in Python. The target starts unblocked and not started; send a virtual message before the bot can reply. Premium changes propagate across linked memberships, while blocking and first contact remain per bot. Existing messages retain historical profile data. The default fixture user remains partition-local. Legacy same-ID collisions are rejected rather than merged; a unique legacy identity can be explicitly promoted. This is still snapshot persistence, not full relational normalization. Account mutation transactions guard the root revision. Back up stopped databases before downgrades.

## Database schema v2
Persistent environments automatically migrate v1 account snapshots into relational identity/membership tables on open. Existing IDs and histories are preserved; ambiguous legacy identities remain separate. Keep a stopped database backup before upgrading. Older development binaries cannot open v2. Message histories, queues and settings remain snapshot-backed. Public SDK calls are unchanged.

## Business connection lifecycle (experimental)

Generic Bot API calls support getBusinessConnection and getMe.can_connect_to_business. Authenticated control endpoints (POST JSON) under /sandbox/v1/business/ or /sandbox/v1/bots/{bot_id}/business/: eligibility {enabled}, accounts {user_id,enabled}, connections {user_id,is_enabled,rights:{can_reply,can_read_messages}}. GET eligibility, accounts (enabled user IDs), connections (list). Enable bot eligibility and owner fixture first, then connect. Disable owner or eligibility to revoke active connections; reconnect explicitly. Poll for business_connection or query by ID. Shared-owner activation and per-bot synthetic connection ID; no real account or full rights support. See the subsequent messaging and native SDK sections.

## Business messages (experimental)
POST /sandbox/v1/business/chats with {business_connection_id,chat_id,enabled}; POST /sandbox/v1/business/messages with {business_connection_id,chat_id,text} to simulate a customer. GET /sandbox/v1/business/messages?business_connection_id=... for history. Bot API sendMessage accepts business_connection_id, chat_id and text only in this slice. Requires enabled connection, selected chat, can_reply and incoming activity within 24 simulated hours; sender is the owner and sender_business_bot identifies the bot. POST /sandbox/v1/business/clock with {advance_seconds} (1 to 31622400) to advance deterministic business time, GET clock to inspect. Clock freezes at first incoming message or advance; ordinary messages remain wall-clock based. Paths also support /sandbox/v1/bots/{bot_id}/business/. Ordinary bot history is separate. No outbound echo or full upstream parity; see subsequent mutation section.

## Business message mutations
Bot API: editMessageText with business_connection_id (bot-authored text only, recent chat and can_reply), readBusinessMessage (incoming, recent chat and can_read_messages), deleteBusinessMessages (1–100 distinct known IDs in same chat, under 48 hours and can_delete_sent_messages/can_delete_all_messages). Control API POST business/edit and business/delete simulate incoming customer changes and emit edited_business_message/deleted_business_messages when subscribed; GET business/reads?business_connection_id=... lists marked IDs. Bot mutations do not echo updates in this slice. Read flags are persisted; edits do not extend activity. Unsupported operations remain explicit.

## Native Business SDK

Node:
```js
const owner = await sandbox.createUser({first_name: 'Owner'});
const customer = await sandbox.createUser({first_name: 'Customer'});
await sandbox.setBusinessEligibility(true);
await sandbox.setBusinessAccount(owner.user.id, true);
const connection = await sandbox.setBusinessConnection(owner.user.id, true, {can_reply: true});
await sandbox.selectBusinessChat(connection.id, customer.user.id);
await sandbox.injectBusinessMessage(connection.id, customer.user.id, 'Question');
await sandbox.botApi('sendMessage', {business_connection_id: connection.id, chat_id: customer.user.id, text: 'Answer'});
console.log(await sandbox.businessMessages(connection.id));
await sandbox.advanceBusinessClock(86400);
```
Python:
```python
owner = sandbox.create_user("Owner")["user"]["id"]
customer = sandbox.create_user("Customer")["user"]["id"]
sandbox.set_business_eligibility(True)
sandbox.set_business_account(owner, True)
connection = sandbox.set_business_connection(owner, True, {"can_reply": True})
sandbox.select_business_chat(connection["id"], customer)
sandbox.inject_business_message(connection["id"], customer, "Question")
sandbox.bot_api("sendMessage", business_connection_id=connection["id"], chat_id=customer, text="Answer")
print(sandbox.business_messages(connection["id"]))
sandbox.advance_business_clock(86400)
```
Read-only control helpers expose eligibility, accounts, connections, chats, history, read IDs and clock. Customer edit/delete helpers inject fixture actions, not bot actions. Bot operations use the existing generic bot API call. All control calls use the selected bot scope and authenticated loopback transport; no simulation logic is duplicated in SDKs. Business remains a limited experimental slice.

Business compatibility smoke scenarios previously passed with grammY 1.35.0, aiogram 3.20.0.post0 and python-telegram-bot 22.4. The security candidate uses aiogram 3.34.0 with aiohttp 3.14.5; new regression evidence is pending. Telegraf 4.16.3 is tested for ordinary commands only. See CI for verification status; no full-framework parity claim.

## Global Business owner switch
`setBusinessAccount` / `set_business_account` now updates the Business Mode flag for all memberships of an explicitly shared virtual identity. Newly attached memberships inherit the flag. Disabling revokes active connections atomically across bots; enabling never reconnects automatically. Bot eligibility, rights and selected chats remain separate. The default fixture and unlinked legacy identities remain local. Older divergent snapshots are reconciled on open by preserving enabled owner flags (without creating or reconnecting bots); back up databases before upgrading. A full subscribed queue rejects the entire revocation, as does a failed database transaction.

## Local Webhooks (experimental)
Authorize an exact receiver URL using authenticated POST /sandbox/v1/webhook/allow {url}; GET inspects it; empty URL revokes authorization after deleting webhook. Scoped path /sandbox/v1/bots/{bot_id}/webhook/allow also works. Then Bot API setWebhook with url, optional secret_token, allowed_updates, drop_pending_updates and max_connections=1. Only http://127.0.0.1:PORT/path, ASCII path without dot segments, no credentials/query/fragment. No DNS, proxies, redirects or external network. Receiver gets JSON Update via POST and optional X-Telegram-Bot-Api-Secret-Token header. Return 2xx to acknowledge; otherwise automatic retries (250ms to 5s), timeout 3s. Polling while enabled returns 409; set/delete during in-flight delivery returns 409, retry after delivery settles. getWebhookInfo exposes pending count and sanitized last error, never secret. On durable acknowledgement failure delivery pauses; reopen database and reauthorize. Delivery is at-least-once, deduplicate by update_id. URL/authorization/secret never persisted, queue survives restart; polling available until reconfigured. No direct execution of Bot API methods returned in receiver body. No public HTTPS support or full upstream parity.

## Native webhook helpers
Start your HTTP receiver on literal 127.0.0.1 with an explicit port and path. Authorize it separately before setting the webhook. Node: `await sandbox.allowWebhook(url); await sandbox.setWebhook(url, {secret_token: 'fixture_secret', allowed_updates: ['message']});`. Python: `sandbox.allow_webhook(url); sandbox.set_webhook(url, secret_token='fixture_secret', allowed_updates=['message'])`. Inspect via webhookInfo/webhook_info and webhookAuthorization/webhook_authorization. Delete via deleteWebhook/delete_webhook (optional drop pending flag), then authorize an empty URL to revoke permission. No automatic authorization. Helpers are scoped to the selected bot and do not retry mutations. The receiver is owned by the caller; the SDK does not start one. TypeScript WebhookOptions and WebhookInfo describe the supported subset.

Framework webhook smoke tests use real local HTTP receivers that validate the secret header and invoke each framework's native update dispatcher. This does not imply support for public HTTPS or every framework's production webhook server integration.

## Documents (experimental)
POST multipart/form-data to /bot{token}/sendDocument with chat_id, document file part and optional caption; reuse via JSON {chat_id,document:file_id,caption}. Authenticated multipart POST /sandbox/v1/documents (or scoped /sandbox/v1/bots/{bot_id}/documents) injects an incoming document with optional user_id and caption. getFile accepts file_id and returns file_path; GET /file/bot{token}/{file_path} downloads the original bytes without a guaranteed Content-Disposition header. Max 1 MiB per file, 8 MiB/256 files per bot; filenames cannot contain path separators or control characters. No remote URLs, host filesystem reads, archives, media execution or expiry. Synthetic IDs survive restart; unique IDs cannot be used to download or send. No Business media or caption edits yet.

## Photos and captions (experimental)
Use multipart sendPhoto with chat_id, photo file part and optional caption, or reuse the returned photo file_id. POST authenticated multipart /sandbox/v1/photos (or bot-scoped /sandbox/v1/bots/{bot_id}/photos) injects a photo from optional user_id. Only PNG/JPEG, <=1 MiB, width/height <=4096, <=4 million pixels. Returns a single original PhotoSize; no Telegram-style resizing or recompression. Documents and photos share the existing 8 MiB/256-file per-bot quota. getFile and file download preserve original bytes. Photo and document file IDs are not interchangeable. editMessageCaption accepts chat_id, message_id and optional caption (empty/omitted clears) for own ordinary media only. No URL fetching, Business media, albums or rich captions.

## Native media SDK
Node: `await sandbox.injectDocument(Buffer.from('fixture'), 'sample.txt', {caption:'Incoming'})`, `await sandbox.sendPhoto(chatId, pngBytes, 'sample.png')`, `await sandbox.downloadFile(message.document.file_id)`. Python: `sandbox.inject_document(b'fixture', 'sample.txt', caption='Incoming')`, `sandbox.send_photo(chat_id, png_bytes, 'sample.png')`, `sandbox.download_file(message['document']['file_id'])`. Equivalent injectPhoto/inject_photo, sendDocument/send_document and getFile/get_file helpers. Caller supplies bytes, not a filesystem path or URL. Download returns Buffer/bytes, validates synthetic path and size. Reuse file IDs through generic botApi/bot_api. Shared runtime quotas remain. TypeScript Message.text is optional on media.

Framework media smoke covers native uploads and file lookup in Telegraf, grammY, aiogram and PTB, plus byte-equal download and file_id reuse. Node tests use a direct local HTTP download; Python tests use framework download helpers. CI verification pending.

## Media groups (experimental)
Bot API sendMediaGroup accepts chat_id and media array (JSON or serialized form), 2–10 photos or 2–10 documents. Items use type, media (scoped file_id or attach://name), optional caption. Multipart files must match exact referenced part names; unknown, unused and duplicate parts rejected. Direct single-file sendPhoto/sendDocument also support named attachments. POST authenticated multipart /sandbox/v1/media-groups (or /sandbox/v1/bots/{bot_id}/media-groups) with optional user_id and media JSON injects an incoming uploaded album; each item emits a message update when subscribed. Return ordered Messages with shared media_group_id. All items commit together; unchanged file quotas, no external URLs, Business or mixed document/photo groups. Node Message has optional media_group_id; generic bot API can reuse known IDs. Native group upload helpers planned.

## Native album helpers
Node: `await sandbox.injectMediaGroup([{type:'document',bytes:Buffer.from('one'),filename:'one.txt'},{type:'document',bytes:Buffer.from('two'),filename:'two.txt'}])`; `sendMediaGroup(chatId, items)` also accepts `{type:'document',fileId}` entries. Python: `sandbox.inject_media_group([{'type':'document','data':b'one','filename':'one.txt'},{'type':'document','data':b'two','filename':'two.txt'}])`; `send_media_group(chat_id, items)` also accepts `file_id`. Both accept optional caption per item, incoming optional userId/user_id. No paths or URL inputs. Telegraf multipart method must match route; PTB encoded token colon is allowed only in otherwise canonical file paths. CI pending.

## Group fixtures (experimental)
Authenticated POST /sandbox/v1/groups {title,type:'group'|'supergroup',owner_id}, GET lists groups; GET /groups/{chat_id} inspects. POST /groups/{chat_id}/members {user_id,status:'member'|'administrator'|'left',can_send_messages?}; owner immutable, current bot initially member. POST /groups/{chat_id}/messages {user_id,text} injects text from permitted existing member. Same routes under /sandbox/v1/bots/{bot_id}/groups. Bot API getChat, getChatMember, getChatMemberCount, getChatAdministrators and plain sendMessage with reply_parameters supported for negative IDs. GET /sandbox/v1/messages?chat_id=... filters group history. No private-start side effect. Group fixture remains local to one bot; bot absent means no new updates. All incoming group text delivered while joined and message filter enabled (privacy mode not implemented). getChat returns basic Chat projection, not complete ChatFullInfo; role metadata only. No group media/markup, admin API actions or membership updates yet.

## Group membership updates and privacy
Role transitions after fixture creation emit my_chat_member for the selected bot (default enabled) or chat_member for human members when the bot is an administrator and explicitly subscribed. Owner is the synthetic actor. No events for unchanged role or local send-permission-only change. Both filters work with getUpdates/setWebhook; empty allowed_updates excludes chat_member. Authenticated GET/POST /sandbox/v1/groups/privacy {enabled:bool} (also bot-scoped) changes per-bot privacy; default disabled preserves legacy behavior. getMe.can_read_all_group_messages reflects the setting. With privacy enabled a non-admin joined bot sees unaddressed commands, commands addressed to its username (case-insensitive), and replies to its own messages; admins see all. Group incoming messages accept optional reply_to_message_id in the same chat; filtered messages remain in fixture history. Simplified one-bot routing, not full Telegram privacy parity. Settings persist in SQLite.

## Shared group fixtures
POST authenticated /sandbox/v1/groups/{chat_id}/attach {bot_id} (also scoped source routes) links a group to another bot. Before attach, each human in the group must have an explicit shared identity attached to the target bot. Default or ambiguous legacy users cannot be shared. Group ID and ordered chat history are copied, old updates are not replayed. The target receives its join event when subscribed. All linked bots share membership changes and message IDs, but polling/webhooks, privacy and update filters are independent. Bot messages do not generate bot-to-bot updates. Leaving retains historical fixture access but disallows bot queries/sends. No implicit rejoin on repeated attach; use membership control. No detach/delete or group media/moderation in this slice.

## Group moderation (experimental)
Control POST /groups/{chat_id}/members can grant `rights:{can_restrict_members:true,can_promote_members:true}` only with administrator status. Existing administrators have neither right by default. Bot API banChatMember/unbanChatMember, restrictChatMember (supergroup), promoteChatMember (supergroup), setChatPermissions support a strict subset. Only known human group members are targets; owner, bots and protected admins rejected. Permissions accepts only `{can_send_messages: boolean}`; false restricts text, true lifts individual restriction but still respects group defaults. Admins bypass default text restriction. Promotion supports only the two modeled rights, can grant only owned rights, and demote only admins appointed by the acting bot; all false demotes. Permanent only (`until_date:0` or omitted), ban retains history (no revoke_messages support); unban leaves user out until explicit rejoin. Bot actor appears in membership events. Other rights, media permissions and timed restrictions are unsupported. Shared groups commit all replicas together.

## Group message mutations
Use editMessageText for own bot text, authenticated POST /groups/{chat_id}/edit {user_id,message_id,text} for a human's own message while allowed to send. Incoming edits use independently sticky edited_message subscription (default enabled), current privacy filter and current membership; no bot-to-bot edit events. Control membership rights can_delete_messages enables admin deletion; otherwise bots delete only their own messages. deleteMessage and group-only deleteMessages accept existing same-chat IDs, 48h limit; batch 1–100 distinct known IDs, stricter than Telegram's skip-missing behavior, all or nothing. Queued historical snapshots and replies unchanged. No group markup or media mutations.

## Native group SDK
Node: `createGroup(title, type, ownerId)`, `groups()`, `group(chatId)`, `attachGroup(chatId, botId)`, `setGroupMember(chatId, userId, status, {canSendMessages, rights})`, `groupPrivacy()`, `setGroupPrivacy(enabled)`, `injectGroupMessage(chatId, userId, text, {replyToMessageId})`, `editGroupMessage(chatId, userId, messageId, text)`. Python: `create_group`, `groups`, `group`, `attach_group`, `set_group_member` (keyword `can_send_messages`, `rights`), `group_privacy`, `set_group_privacy`, `inject_group_message` (keyword `reply_to_message_id`), `edit_group_message`. Group IDs are negative safe integers; messages(chatId)/messages(chat_id) now supports signed nonzero IDs. Explicitly attach shared human identities before attaching groups. Moderation and bot sends use botApi/bot_api. Runtime owns all permissions and shared state.

Group framework smoke adds command dispatch, member lookup/count, same-chat reply, bot text edit, authorized ban and acknowledgement through the four pinned frameworks. Telegraf count uses callApi('getChatMemberCount') because its older convenience method uses a legacy name. CI verification pending.

## Channels (experimental)
Use createGroup(title, 'channel', ownerId) / create_group(title, 'channel', owner_id), or POST /groups with type channel. Existing attach/group/member/history helpers work on channel IDs. Subscribers cannot publish. Owner fixture and administrators with can_post_messages may send text; can_edit_messages permits edits of channel posts, can_delete_messages required for bot deletions. Human fixture /messages and /edit inject channel_post / edited_channel_post respectively; ordinary group privacy does not apply. Channel posts have sender_chat and no from. Node Message.from is now optional; User type exported. Separate sticky update subscriptions (default enabled); no bot-to-bot echoes. Channel replies, media, comments, signatures, channel promotion API and own-post edit/delete exceptions are not implemented. Ban/unban uses existing permanent human-target subset. No external network.

## Chat administration
Use generic botApi/bot_api with setChatTitle {chat_id,title}, setChatDescription {chat_id,description?}, leaveChat {chat_id}. Title/description require explicit administrator can_change_info (grant through group control rights). Title 1–128, description 0–255 Unicode code points; empty/omitted description clears. getChat includes current nonempty description, old message snapshots retain historical chat titles. leaveChat changes bot membership to left in all shared replicas and emits my_chat_member when subscribed; history remains in control plane, no new updates to departed bot, repeated leave is a no-op. Channel promoteChatMember supports can_post_messages, can_edit_messages, can_change_info and existing scoped rights only when owned by promoting bot; no promotion of bots or protected admins. No service messages or username lookup. CI pending.

## Channel compatibility evidence
Native channel framework tests added for Telegraf, grammY, aiogram and PTB (CI pending). Covers channel and edited-channel updates, posting/editing/deletion, metadata and departure, not all Bot API methods.

## Mini App init data fixture
POST /sandbox/v1/mini-app/init-data (or /sandbox/v1/bots/{bot_id}/mini-app/init-data) with authenticated control key and JSON {user_id,auth_date?,start_param?}. Returns {init_data:string} signed using the selected synthetic bot token and documented WebAppData HMAC algorithm. user_id must exist in that bot partition; auth_date defaults to current Unix seconds, explicit positive timestamps enable expiry tests; start_param accepts up to 512 ASCII letters/digits/underscore/hyphen. No state change, external calls, real Telegram trust or Ed25519 signature. Validate against the local synthetic token in your own backend. Browser launch/bridge and SDK convenience methods are future work. CI pending.

## Mini App launch manifests
Node: `await sandbox.allowMiniApp('http://127.0.0.1:3000/app')`, then `await sandbox.miniAppLaunch(100001,'http://127.0.0.1:3000/app',{platform:'ios',colorScheme:'dark',viewportHeight:640,viewportWidth:390})`. Python: `sandbox.allow_mini_app(url)` and `sandbox.mini_app_launch(100001,url,platform='ios',color_scheme='dark',viewport_height=640,viewport_width=390)`. Both expose init-data helpers and authorization read/revoke (empty URL). The runtime validates exact canonical HTTP 127.0.0.1:port/path, no credentials, DNS, query, fragment, redirects or escaped paths. POST /mini-app/launch requires current authorization; GET/POST /mini-app/allow is independent of webhooks. Default web/light/640x390, platform web/ios/android/tdesktop/macos, viewport dimensions 1–4096. Returns manifest only; no network fetch, browser launch or network isolation promise. Do not send control credentials to application. Authorization resets on restart. CI pending.

## Explicit browser bridge (experimental)
Import `installWebApp` from `tg-sandbox/webapp` in a browser ESM/bundler development build. Pass the launch manifest only (never token/control key). Install at its exact approved local URL before app initialization; refuses an existing Telegram namespace. `window.Telegram.WebApp` exposes initData, initDataUnsafe (untrusted, validate backend), platform, themeParams/colorScheme, viewportHeight/viewportStableHeight/isExpanded, ready/expand/close, MainButton/BackButton, onEvent/offEvent and sendData. Returned host controls setTheme/setViewport/clickMainButton/clickBackButton/state/dispose. No actual UI chrome or navigation; test host supplies it. `sendData` hands 1–4096 UTF-8 bytes synchronously to explicitly provided onSendData callback, then closes simulated state. Host callback must enqueue synchronously; actual network delivery is a separate trusted test-host operation, not acknowledged by bridge. For a keyboard Web App data fixture, call Node `submitMiniAppData(userId,url,data,buttonText)` or Python `submit_mini_app_data(user_id,url,data,button_text)` from trusted host; scoped authenticated POST /mini-app/data creates ordinary message.web_app_data, not a session proof. No credentials in browser. No automatic runner, external network sandbox, full version parity or cloud storage. CI pending.

## CloudStorage fixture
`window.Telegram.WebApp.CloudStorage` provides setItem/getItem/getItems/removeItem/removeItems/getKeys with callback semantics, via explicit onStorage transport in installWebApp. Trusted host binds selected bot/user and approved URL, then invokes Node `miniAppStorage(userId,url,operation)` or Python `mini_app_storage(user_id,url,operation,**fields)`. Node accepts an operation object such as `{operation:'set',key:'answer',value:'42'}`. Python takes the operation name as a string and fields as keyword arguments, for example `sandbox.mini_app_storage(user_id, url, "set", key="answer", value="42")`. Use `"get"` or `"remove"` with `keys=[...]`, and `"get_keys"` without fields. Missing keys return empty strings, sorted key listing. Keys 1–128 ASCII alphanumeric/underscore/hyphen, values up to 4096 Unicode code points, 1024 keys per user; extra local caps 1 MiB raw bytes per bot and 128 keys per batch. Persistent in SQLite; allowlist resets on restart. No external cloud, no credentials in app, no update delivery or private contact side effects. Browser host must bind scope; do not expose Control API to app. CI pending.

## Optional browser runner (experimental)
Supply your own Playwright Chromium Browser to `launchMiniAppBrowser` from `tg-sandbox/browser` (Node ESM; no automatic installation). First call `await sandbox.allowMiniApp(url)` for a local app on a different origin from runtime. Then `const session=await launchMiniAppBrowser(sandbox,browser,{userId:100001,url,buttonText:'Open',launchOptions:{platform:'ios'}})`. Runner injects WebApp before app scripts, supplies CloudStorage and sendData host transports bound to user/bot/URL. Use session.page for Playwright actions, session.state/setTheme/setViewport/clickMainButton/clickBackButton for simulated chrome. After sendData, `await session.flushData()` returns actual persisted service message or throws. Finally `await session.close()` and close caller-owned browser separately. Context blocks service workers and WebSockets, routes intercepted HTTP to approved app origin only, rejects redirects and further navigations. Trusted local fixtures only: not a hostile-code network sandbox, cannot constrain browser internals, same-origin server egress, or caller modifications to Playwright context. No credentials in manifest or page bindings. Browser CI pending.

## Virtual Stars payments (experimental)
Use Bot API sendInvoice with positive private chat_id, title, description, payload, currency XTR, one prices entry {label,amount}, optional empty provider_token and start_parameter. User must have started chat. Authenticated GET /sandbox/v1/payments/balance?user_id=... and POST same path {user_id,balance} control synthetic funds per bot; balance response includes reserved and available. POST /sandbox/v1/payments/checkout {user_id,message_id} reserves funds and emits pre_checkout_query (must be subscribed). answerPreCheckoutQuery {pre_checkout_query_id,ok,error_message?} approves atomically or rejects/releases reservation for retry; approve produces message.successful_payment only if message updates subscribed. getMyStarBalance returns integer virtual amount. Single-use invoice, no expiry, no real money, no external provider, no shipping or subscription. Max 1000 invoices/bot, max 1 billion synthetic Stars per balance. Scoped equivalents under /sandbox/v1/bots/{id}. CI pending.

## Virtual refunds and checkout time
Bot API `refundStarPayment` accepts user_id and telegram_payment_charge_id of an existing paid invoice; full refund restores synthetic buyer funds, debits merchant, emits message.refunded_payment when subscribed. Repeated refund and paying a refunded invoice rejected. `getStarTransactions` returns chronological receipts (offset >=0, limit 1–100) with positive amount, source for purchase and receiver for refund, same charge ID. GET/POST `/sandbox/v1/payments/clock` (scoped equivalent) reads virtual unix_time or advances {advance_seconds:1..31622400}; clock freezes on first checkout or explicit advance, pending deadline 10 virtual seconds, expiry frees reserve and allows retry. No wall-clock timeout/background worker; advance explicitly in tests. Legacy pending records without deadline expire on first advance. CI pending.

## Native payment helpers
Node `setStarsBalance(userId,100)`, `starsBalance(userId)`, `sendStarsInvoice(userId,{title,description,payload,label,amount})`, `checkoutInvoice(userId,messageId)`, `answerPreCheckout(id,true)`, `myStarBalance()`, `refundStarPayment(userId,chargeId)`, `starTransactions({offset,limit})`, `paymentClock()`, `advancePaymentClock(seconds)`. Python equivalents `set_stars_balance`, `stars_balance`, `send_stars_invoice` (keyword fields), `checkout_invoice`, `answer_pre_checkout`, `my_star_balance`, `refund_star_payment`, `star_transactions`, `payment_clock`, `advance_payment_clock`. Control helpers use selected bot scope; no duplicated payment engine. All amounts synthetic integer XTR. CI pending.

## Synthetic invoice links
`createStarsInvoiceLink({title,description,payload,label,amount})` returns a nonresolving reserved .invalid URL; never navigate to it. `checkoutInvoiceLink(userId,link,appUrl?)` atomically creates a private invoice/reserves funds and emits checkout, requires started unblocked user; rejected/expired attempts retry the same invoice, paid/refunded cannot be paid twice. `invoiceLinkStatus(userId,messageId,queryId,appUrl?)` reports pending/paid/failed; prior replaced attempts report failed (status is not an authorization capability). Python snake_case equivalents. Optional appUrl requires current exact allowlist. WebApp openInvoice(link,callback?) calls explicit async onInvoice host handler, reports status via invoiceClosed and callback; does not navigate or settle by itself. Browser runner: opt in with `onInvoiceCheckout: async ({link,messageId,preCheckoutQuery}) => { /* drive the bot or explicitly answer checkout */ }` in launch options. The page can only pass a synthetic invoice link, not user/bot/URL or credentials. The runner reserves virtual funds and emits the checkout update, calls the trusted host, then reads the actual attempt status for `invoiceClosed` and callback. No implicit approval or URL navigation; without the option, no invoice host transport is installed. If the handler returns without settlement, status is pending; if it throws, the runner still queries runtime status. One active checkout and 128 attempted bindings per session; close does not cancel a persisted reservation (use explicit rejection or virtual expiry). Trusted local fixtures only, not a hostile-code sandbox. Chromium regression added; CI pending.

## Recurring virtual Stars (experimental)
Bot API createInvoiceLink accepts subscription_period=2592000 with 1–10000 XTR. Initial checkout emits recurring and first-recurring flags and expiration; subsequent successful_payment receipts use unique synthetic charges and recurring flag. Advance the virtual payment clock to renew due subscriptions; cancellation, unavailable account or insufficient unreserved balance ends them at expiry. Bot API editUserStarSubscription uses first charge ID and is_canceled. Clearing bot cancellation permits explicit user re-enable; it does not enable renewal itself. Authenticated POST /sandbox/v1/payments/subscription (also bot-scoped) takes user_id, telegram_payment_charge_id and optional auto_renew to read or change local renewal settings. Renewal refunds credit the user without changing entitlement; refund of initial payment ends renewal (local policy). All charges are synthetic and persisted; no background billing, grace period, subscription update event or upstream parity claim. CI pending.

Native subscription helpers: Node `createStarsInvoiceLink({...options,subscriptionPeriod:2592000})`, `starSubscription(userId,firstChargeId)`, `editUserStarSubscription(userId,firstChargeId,isCanceled)`, `setStarSubscriptionAutoRenew(userId,firstChargeId,autoRenew)`. Python equivalents `create_stars_invoice_link(...,subscription_period=2592000)`, `star_subscription`, `edit_user_star_subscription`, `set_star_subscription_auto_renew`. Omit period for ordinary invoice links. Clock advance returns renewed_subscriptions and ended_subscriptions counts. Use the first payment charge ID, not a subsequent renewal charge. Bot uncancel only permits explicit user re-enable before expiry. SDK CI pending.

## Scenario runner v1 (experimental)
Authenticated POST /sandbox/v1/scenarios/run or /sandbox/v1/bots/{bot_id}/scenarios/run with JSON {version:1,steps:[{op:'send_message',user_id:100001,text:'/start'},{op:'expect_message',user_id:100001,text:'Hello',timeout_ms:2000},{op:'click_inline',row:0,column:0}]}. Additional operation press_reply takes user_id,row,column. Coordinates zero-based. Expect matches exact private bot text with ID greater than the starting/last matched cursor; consumes matches in increasing ID order. Inline click targets the last matched message. Omitted timeout means immediate assertion. Maximum 32 steps, 2000 ms per expectation and 10000 ms combined timeout budget, 64 KiB request. Full schema validated before execution. Result {version:1,passed,steps:[{index,op,passed,message_id?,code?,http_status?}]}; index zero-based. HTTP 200 for executed plans including failed assertions; 400 invalid schema, 409 concurrent scenario, 401 unauthorized. No arbitrary requests, external commands, paths, URL, bot token or response text returned. Earlier successful actions remain on failure; concurrent bot activity is permitted and may affect results. Use a dedicated runtime for reproducible fixtures. No whole-run rollback, virtual-clock waits, snapshot replay, or SDK convenience methods yet. CI pending.

SDK: Node `await sandbox.runScenario({version:1,steps:[...]})`; Python `sandbox.run_scenario({'version':1,'steps':[...]})` (synchronous; use asyncio.to_thread when running an async bot). Both return the runtime report, including passed=false for failed assertions; invalid schema/transport errors throw. The same JSON wire names are used in both SDKs; no client-side interpretation or mutation retry. TypeScript exports ScenarioStep, ScenarioPlan, ScenarioStepReport and ScenarioReport. Native polling fixtures now execute an eight-step menu/callback/reply-keyboard scenario. CI pending.

## Snapshot and restore v1 (experimental)
Authenticated root-only GET /sandbox/v1/snapshots lists {name,bytes}. POST same endpoint {action:'create'|'restore'|'delete',name:'baseline'} creates a named checkpoint (returns metadata), restores or deletes it (returns true). Names 1–64 ASCII letters/digits/underscore/hyphen. No raw snapshot export, filesystem path or overwrite. Maximum four checkpoints and 64 MiB total serialized state. All current bot partitions are captured together. Restore requires the identical bot ID set; adding a bot after capture makes that checkpoint incompatible (409). Stop all external bot processes and active polling/webhooks/scenarios before capture or restore. The active-poll guard cannot detect a client between requests. Restore rewinds message/update IDs, accounts, domain settings, queues, media and balances, revokes webhook/Mini App URL authorizations, preserves runtime credentials and persists atomically if SQLite enabled. Restart external bot clients and reset their offsets after restore. Does not capture external bot database/process or wall-clock timing. Checkpoint names/data exist only in runtime memory; the restored SQLite state survives restart. CI pending.

Native snapshot helpers: Node `listSnapshots()`, `createSnapshot(name)`, `restoreSnapshot(name)`, `deleteSnapshot(name)`; Python `list_snapshots()`, `create_snapshot(name)`, `restore_snapshot(name)`, `delete_snapshot(name)`. Use the root SDK and stop external bot clients before capturing/restoring. Save a baseline, run a scenario, stop polling, restore, reset client offsets/state, and run again. Replay preserves message/update IDs and logical state, not wall-clock timestamps or external app state. The Node SDK exports SnapshotInfo; Python returns the same wire dictionaries. Mutation requests are not retried. CI pending.

### Multi-bot snapshot extension
Root snapshot methods now capture the whole fixed-topology environment, including shared identities/groups and independent per-bot queues and balances. Existing SDK calls are unchanged. Child clients cannot administer snapshots. All partitions must be quiescent; bot IDs and tokens are retained, and adding a bot after capture prevents restore. All SQLite revisions and relational rows commit in one transaction. No topology recreation, cross-process export, or external app state capture. CI pending.

## Portable scenario documents
The version-1 scenario plan is a portable JSON document. Authenticated POST /sandbox/v1/scenarios/validate (also bot-scoped) validates and normalizes a plan without executing it or changing state. The same parser and 64 KiB/32-step/wait-budget limits apply to run and validate; user IDs must be positive safe integers. Node `validateScenario(plan)`, `importScenario(jsonText)`, `exportScenario(plan)`; Python `validate_scenario(plan)`, `import_scenario(json_text)`, `export_scenario(plan)`. Export returns formatted JSON text, import returns a validated plan; the SDK does not read/write files or fetch URLs. Optional unset fields are omitted. JSON formatting need not be identical between languages. User IDs/text remain fixture-specific; do not embed real credentials or personal data. Example: `const plan = await sandbox.importScenario(document); const report = await sandbox.runScenario(plan);`. CI pending.

## Bot API fault injection v1 (experimental)
Authenticated GET /sandbox/v1/faults (also /sandbox/v1/bots/{bot_id}/faults) lists remaining rules; POST {method:'sendMessage',kind:'error',count:2,status:503} fails the next two authenticated calls before mutation. Status 500 or 503; POST {method:'getMe',kind:'delay',count:1,delay_ms:100} delays dispatch by 1–2000 ms, cancels before dispatch on disconnected request. Count 1–100. Only implemented allowlisted Bot API methods, one rule per method (duplicate 409); POST {clear:true} clears pending rules. Counts consumed by arrival at the fault hook, including invalid method parameters; concurrent order follows lock acquisition, not client timestamp. In-flight delay cannot be undone by clear. Rules are in-memory and not snapshot state; successful restore clears them, and capture/restore rejects active delayed requests. No post-commit failures, raw socket disconnects, 429 or automatic retries yet. No external requests or fault injection into control plane. SDK wrappers planned. CI pending.

### Finite rate-limit rules and SDK
POST fault rule {method:'sendMessage',kind:'rate_limit',count:2,retry_after:1} returns 429 before mutation for the next two calls, with Telegram-shaped parameters.retry_after and HTTP Retry-After (seconds, 1–60). It is a finite scripted response, not a time-window rate limiter; the caller decides when to retry. Node `listFaults()`, `setFault(rule)`, `clearFaults()`; Python `list_faults()`, `set_fault(rule)`, `clear_faults()`. Node HTTP errors expose status and optional retryAfter; Python RuntimeError exposes status and optional retry_after. No automatic mutation retry. Native framework fixtures check rate limit exception metadata and explicitly wait/retry, verifying a single successful message. CI pending.

## Project license and development artifact retention

Original TG Sandbox code is Apache-2.0. Native npm and wheel components also have separate third-party license obligations. Packaging includes LICENSE and a scoped PROJECT-LICENSE.md plus existing notice bundles. In the public repository, packaging CI verifies builds and offline installation on runners and uploads only SHA-256 SDK manifests (not newly built native package archives) until public distribution is cleared. Existing historical artifacts are not a private channel. No public release authorized.

## Polling and private chats

An active long poll holds the polling lock for its bot. A second getUpdates request while that poll is active returns 409. Requests with timeout=0 can finish before another request starts, so both may return the same unacknowledged updates. Advance the offset to acknowledge updates.

getChat also accepts a private chat ID and returns its basic chat projection. Group and channel management methods still require the appropriate group or channel.
