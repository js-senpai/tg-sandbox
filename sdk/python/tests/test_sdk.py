import os
import unittest
import tempfile
import json
import sqlite3
import threading
import sqlite3
from contextlib import closing
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from unittest.mock import patch
from http.client import HTTPConnection
from tg_sandbox import Sandbox


class SandboxTests(unittest.TestCase):
    def test_invalid_local_credentials_before_io(self):
        good = dict(protocol_version=1, api_root="http://127.0.0.1:7777", bot_token="123456:"+"a"*48, control_key="local-test")
        Sandbox(good)
        for bad in ({"api_root":good["api_root"]+"\n"}, {"bot_token":good["bot_token"]+"\n"},
                    {"control_key":"has space"}, {"control_key":"line\r\nbreak"}, {"control_key":"nonascii-é"}, {"control_key":"\x7f"}):
            with self.assertRaises(ValueError):
                Sandbox({**good, **bad})

    def test_roundtrip_attach_isolation(self):
        with Sandbox.start() as a:
            first_token = a.token
            with Sandbox.attach(a.config) as b:
                self.assertEqual(a.config["protocol_version"], 1)
                self.assertTrue(b.bot_api("getMe")["is_bot"])
                b.send_message("/start")
                updates = a.bot_api("getUpdates", timeout=0)
                self.assertEqual(updates[0]["message"]["text"], "/start")
                a.bot_api("sendMessage", chat_id=100001, text="Hello")
                self.assertEqual([m["text"] for m in b.messages()], ["/start", "Hello"])
                self.assertEqual(a.adapters.ptb()["base_url"], a.config["api_root"] + "/bot")
                with self.assertRaises(Exception):
                    Sandbox.attach({**a.config, "control_key": "bad"})
                with self.assertRaises(ValueError):
                    Sandbox.attach({**a.config, "api_root": "https://example.com"})
            self.assertEqual(len(a.messages()), 2)
            with Sandbox.start() as c:
                self.assertNotEqual(c.token, first_token)
                self.assertEqual(c.messages(), [])
        a.close()
        with self.assertRaises(RuntimeError):
            a.messages()

    def test_inline_callback(self):
        with Sandbox.start() as s:
            message = s.bot_api("sendMessage", chat_id=100001, text="Choose",
                                reply_markup={"inline_keyboard":[[{"text":"Confirm","callback_data":"confirm"}]]})
            query = s.click_button(message["message_id"], 0, 0)
            self.assertEqual(query["data"], "confirm")
            updates = s.bot_api("getUpdates", timeout=0)
            self.assertEqual(updates[0]["callback_query"]["id"], query["id"])
            s.bot_api("answerCallbackQuery", callback_query_id=query["id"], text="Confirmed")
            self.assertEqual(s.callbacks(), [{"id":query["id"],"answered":True,"text":"Confirmed","show_alert":False}])

    def test_persistent_restart(self):
        with tempfile.TemporaryDirectory() as temp:
            db = Path(temp) / "sandbox.sqlite"
            with Sandbox.start(database_path=db, timeout=60) as s:
                token = s.token
                s.send_message("/start")
                s.bot_api("sendMessage", chat_id=100001, text="Saved")
            with Sandbox.start(database_path=db, timeout=60) as s:
                self.assertEqual(s.token, token)
                from urllib.request import urlopen
                with urlopen(s.api_root + "/bot" + token + "/getMe", timeout=5) as response:
                    self.assertEqual(response.status, 200)
                self.assertEqual([m["text"] for m in s.messages()], ["/start", "Saved"])
                self.assertEqual(s.bot_api("getUpdates")[0]["message"]["text"], "/start")
                s.bot_api("getUpdates", offset=2)
            with Sandbox.start(database_path=db, timeout=60) as s:
                self.assertEqual(s.bot_api("getUpdates"), [])

    def test_legacy_persistent_database_mints_token_once(self):
        with tempfile.TemporaryDirectory() as temp:
            db = Path(temp) / "sandbox.sqlite"
            with Sandbox.start(database_path=db, timeout=60):
                pass
            connection = sqlite3.connect(db)
            payload = json.loads(connection.execute("SELECT payload FROM sandbox_state WHERE id=1").fetchone()[0])
            payload.pop("_credentials", None)
            connection.execute("UPDATE sandbox_state SET payload=? WHERE id=1", (json.dumps(payload),))
            connection.commit()
            connection.close()
            with Sandbox.start(database_path=db, timeout=60) as s:
                first_token = s.token
            with Sandbox.start(database_path=db, timeout=60) as s:
                self.assertEqual(s.token, first_token)

    def test_bot_api_errors_preserve_wire_fields_and_retry_delay(self):
        with Sandbox.start() as s:
            with self.assertRaises(RuntimeError) as invalid:
                s.bot_api("getUpdates", timeout=51)
            self.assertEqual(invalid.exception.status, 400)
            self.assertEqual(invalid.exception.error_code, 400)
            self.assertIn("timeout", invalid.exception.description.lower())
            s.set_fault({"method": "sendMessage", "kind": "rate_limit", "count": 1, "retry_after": 3})
            with self.assertRaises(RuntimeError) as limited:
                s.bot_api("sendMessage", chat_id=100001, text="limited")
            self.assertEqual(limited.exception.status, 429)
            self.assertEqual(limited.exception.error_code, 429)
            self.assertIn("retry after", limited.exception.description.lower())
            self.assertEqual(limited.exception.retry_after, 3)

    def test_virtual_accounts(self):
        with Sandbox.start() as s:
            alice = s.create_user("Alice", is_premium=True, language_code="en")["user"]["id"]
            bob = s.create_user("Bob")["user"]["id"]
            self.assertNotEqual(alice, bob)
            with self.assertRaises(RuntimeError):
                s.bot_api("sendMessage", chat_id=alice, text="early")
            s.send_message("/start", user_id=alice)
            s.send_message("/start", user_id=bob)
            s.bot_api("sendMessage", chat_id=alice, text="Alice only")
            self.assertEqual([m["text"] for m in s.messages(alice)], ["/start", "Alice only"])
            self.assertEqual([m["text"] for m in s.messages(bob)], ["/start"])
            s.update_user_settings(alice, blocked=True, is_premium=False)
            with self.assertRaises(RuntimeError):
                s.send_message("blocked", user_id=alice)
            self.assertTrue(next(a for a in s.users() if a["user"]["id"] == alice)["blocked"])

    def test_retry_only_safe_reads(self):
        with Sandbox.start() as s:
            original = HTTPConnection.request
            reset = ConnectionResetError(10054, "connection reset")
            attempts = 0
            def flaky(*args, **kwargs):
                nonlocal attempts
                attempts += 1
                if attempts == 1:
                    raise reset
                return original(*args, **kwargs)
            with patch.object(HTTPConnection, "request", autospec=True, side_effect=flaky) as read:
                self.assertEqual(s._request("/health")["status"], "ready")
                self.assertEqual(read.call_count, 2)
            with patch.object(HTTPConnection, "request", autospec=True, side_effect=reset) as write:
                with self.assertRaises(RuntimeError):
                    s.send_message("must not retry")
                self.assertEqual(write.call_count, 1)
            with patch.object(HTTPConnection, "request", autospec=True, side_effect=reset) as poll:
                with self.assertRaises(RuntimeError):
                    s.bot_api("getUpdates", offset=2)
                self.assertEqual(poll.call_count, 1)
            self.assertEqual(s.messages(), [])

    def test_message_lifecycle_and_reply_keyboard(self):
        with Sandbox.start() as s:
            incoming = s.send_message("question")
            m = s.bot_api("sendMessage", chat_id=100001, text="draft",
                          reply_parameters={"message_id": incoming["message_id"]})
            self.assertEqual(m["reply_to_message"]["text"], "question")
            edited = s.bot_api("editMessageText", chat_id=100001, message_id=m["message_id"], text="answer")
            self.assertEqual(edited["text"], "answer")
            s.bot_api("deleteMessage", chat_id=100001, message_id=m["message_id"])
            s.bot_api("sendMessage", chat_id=100001, text="Choose",
                      reply_markup={"keyboard":[[{"text":"Yes"}]],"one_time_keyboard":True})
            self.assertEqual(s.reply_keyboard(100001)["keyboard"], [["Yes"]])
            self.assertEqual(s.press_reply_button(100001, 0, 0)["text"], "Yes")
            self.assertTrue(s.reply_keyboard(100001)["hidden"])
            s.bot_api("sendMessage", chat_id=100001, text="Done", reply_markup={"remove_keyboard":True})
            self.assertIsNone(s.reply_keyboard(100001))
            self.assertEqual([m["text"] for m in s.messages()], ["question", "Choose", "Yes", "Done"])

    def test_multi_bot_restart(self):
        with tempfile.TemporaryDirectory() as temp:
            db = Path(temp) / "state.sqlite"
            with Sandbox.start(database_path=db, timeout=60) as root:
                with root.create_bot("Support", "support_test_bot") as bot:
                    bot_id, token = bot.bot_id, bot.token
                    root.send_message("root")
                    bot.send_message("child")
                    self.assertEqual(bot.bot_api("getMe")["username"], "support_test_bot")
                    self.assertEqual(bot.bot_api("getUpdates")[0]["message"]["text"], "child")
                    self.assertEqual(root.bot_api("getUpdates")[0]["message"]["text"], "root")
                    root.bot_api("getUpdates", offset=2)
                    self.assertEqual(len(bot.bot_api("getUpdates")), 1)
                self.assertEqual(len(root.list_bots()), 2)
            with Sandbox.start(database_path=db, timeout=60) as root:
                with root.for_bot(bot_id) as bot:
                    self.assertEqual(bot.token, token)
                    from urllib.request import urlopen
                    with urlopen(root.api_root + "/bot" + token + "/getMe", timeout=5) as response:
                        self.assertEqual(response.status, 200)
                    self.assertEqual([m["text"] for m in bot.messages()], ["child"])
                    self.assertEqual([m["text"] for m in root.messages()], ["root"])

    def test_client_initiates_connection_close(self):
        # urllib forces Connection: close, leaving server-side TCP teardown.
        # The direct transport must read the complete response before closing.
        observed = []
        class Handler(BaseHTTPRequestHandler):
            protocol_version = "HTTP/1.1"
            def do_POST(self):
                body = self.rfile.read(int(self.headers["Content-Length"]))
                observed.append((self.headers.get("Connection"), json.loads(body)))
                raw = b'{"ok":true,"result":{"is_bot":true}}'
                self.send_response(200)
                self.send_header("Content-Length", str(len(raw)))
                self.end_headers()
                self.wfile.write(raw)
            def log_message(self, *args):
                pass
        with ThreadingHTTPServer(("127.0.0.1", 0), Handler) as server:
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                client = Sandbox({"api_root": f"http://127.0.0.1:{server.server_port}",
                                  "bot_token": "123456:" + "a"*48,
                                  "control_key": "test", "protocol_version": 1})
                with client:
                    self.assertTrue(client.bot_api("getMe")["is_bot"])
                    self.assertTrue(client.bot_api("getMe")["is_bot"])
            finally:
                server.shutdown()
                thread.join(timeout=5)
        self.assertEqual(observed, [(None, {}), (None, {})])

    def test_no_redirect_or_proxy(self):
        requests = []
        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):
                requests.append(self.path)
                self.send_response(302)
                self.send_header("Location", "/never")
                self.send_header("Content-Length", "0")
                self.end_headers()
            def log_message(self, *args):
                pass
        with ThreadingHTTPServer(("127.0.0.1", 0), Handler) as server:
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                client = Sandbox({"api_root": f"http://127.0.0.1:{server.server_port}",
                                  "bot_token": "123456:" + "a"*48,
                                  "control_key": "test", "protocol_version": 1})
                with client, patch.dict(os.environ, {"http_proxy": "http://127.0.0.1:1", "no_proxy": ""}):
                    with self.assertRaisesRegex(RuntimeError, "HTTP 302"):
                        client._request("/health")
            finally:
                server.shutdown()
                thread.join(timeout=5)
        self.assertEqual(requests, ["/health"])

    def test_shared_account_membership(self):
        with Sandbox.start() as root:
            with root.create_bot("Support", "shared_test_bot") as child:
                alice = root.create_user("Alice", is_premium=True)["user"]["id"]
                bob = child.create_user("Bob")["user"]["id"]
                self.assertNotEqual(alice, bob)
                attached = child.attach_user(alice, root.bot_id)
                self.assertFalse(attached["started"])
                self.assertTrue(attached["shared_identity"])
                child.send_message("child", user_id=alice)
                child.update_user_settings(alice, blocked=True, is_premium=False)
                member = next(a for a in root.users() if a["user"]["id"] == alice)
                self.assertFalse(member["blocked"])
                self.assertFalse(member["started"])
                self.assertFalse(member["user"].get("is_premium", False))
                root.send_message("root", user_id=alice)
                self.assertEqual([m["text"] for m in root.messages(alice)], ["root"])
                self.assertEqual([m["text"] for m in child.messages(alice)], ["child"])

    def test_bot_api_formatting_and_business_edit(self):
        with Sandbox.start() as root:
            message = root.bot_api("sendMessage", chat_id=100001, text="<b>Hello</b> 😀 <a href='https://example.org'>link</a>", parse_mode="HTML")
            self.assertEqual(message["text"], "Hello 😀 link")
            self.assertEqual(message["entities"], [
                {"type": "bold", "offset": 0, "length": 5},
                {"type": "text_link", "offset": 9, "length": 4, "url": "https://example.org"},
            ])
            edited = root.bot_api("editMessageText", chat_id=100001, message_id=message["message_id"], text="*bold*", parse_mode="MarkdownV2")
            self.assertEqual(edited["entities"], [{"type": "bold", "offset": 0, "length": 4}])
            explicit = root.bot_api("sendMessage", chat_id=100001, text="😀word", entities=[{"type": "italic", "offset": 2, "length": 4}])
            self.assertEqual(explicit["entities"], [{"type": "italic", "offset": 2, "length": 4}])
            with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                root.bot_api("sendMessage", chat_id=100001, text="😀word", entities=[{"type": "italic", "offset": 1, "length": 4}])
            peer = root.create_user("Customer")["user"]["id"]
            root.set_business_eligibility(True)
            root.set_business_account(100001, True)
            conn = root.set_business_connection(100001, True, {"can_reply": True})
            cid = conn["id"]
            root.select_business_chat(cid, peer, True)
            root.inject_business_message(cid, peer, "Question")
            reply = root.bot_api("sendMessage", business_connection_id=cid, chat_id=peer, text="*Answer*", parse_mode="MarkdownV2")
            changed = root.bot_api("editMessageText", business_connection_id=cid, chat_id=peer, message_id=reply["message_id"], text="<i>Changed</i>", parse_mode="HTML")
            self.assertEqual(changed["text"], "Changed")
            self.assertEqual(changed["entities"], [{"type": "italic", "offset": 0, "length": 7}])
            root.advance_business_clock(86400)
            with self.assertRaisesRegex(RuntimeError, "HTTP 403"):
                root.bot_api("editMessageText", business_connection_id=cid, chat_id=peer, message_id=reply["message_id"], text="Expired")


    def test_bot_api_caption_formatting(self):
        with Sandbox.start() as root:
            uploaded = root.send_document(100001, b"file", "test.txt")
            file_id = uploaded["document"]["file_id"]
            message = root.bot_api("sendDocument", chat_id=100001, document=file_id, caption="<b>Caption</b>", parse_mode="HTML")
            self.assertEqual(message["caption"], "Caption")
            self.assertEqual(message["caption_entities"], [{"type": "bold", "offset": 0, "length": 7}])
            edited = root.bot_api("editMessageCaption", chat_id=100001, message_id=message["message_id"], caption="Caption", caption_entities=[{"type": "italic", "offset": 0, "length": 7}])
            self.assertEqual(edited["caption_entities"], [{"type": "italic", "offset": 0, "length": 7}])
            album = root.bot_api("sendMediaGroup", chat_id=100001, media=[
                {"type": "document", "media": file_id, "caption": "*One*", "parse_mode": "MarkdownV2"},
                {"type": "document", "media": file_id, "caption": "Two", "caption_entities": [{"type": "underline", "offset": 0, "length": 3}]},
            ])
            self.assertEqual(album[0]["caption_entities"], [{"type": "bold", "offset": 0, "length": 3}])
            self.assertEqual(album[1]["caption_entities"], [{"type": "underline", "offset": 0, "length": 3}])

    def test_bot_api_typed_media_upload_reuse_and_download(self):
        from tg_sandbox import _multipart
        cases = [
            ("sendVideo", "video", b"\x00\x00\x00\x14ftypisom", "video.mp4"),
            ("sendAudio", "audio", b"ID3sample", "audio.mp3"),
            ("sendVoice", "voice", b"OggSsample", "voice.ogg"),
            ("sendAnimation", "animation", b"GIF89asample", "animation.gif"),
            ("sendVideoNote", "video_note", b"\x00\x00\x00\x14ftypisom", "note.mp4"),
            ("sendSticker", "sticker", b"RIFF\x00\x00\x00\x00WEBPsample", "sticker.webp"),
        ]
        with Sandbox.start() as root:
            for method, kind, data, name in cases:
                with self.subTest(method=method):
                    body, content_type = _multipart(kind, data, name, {"chat_id": 100001})
                    message = root._request_once("/bot" + root.token + "/" + method, body, content_type=content_type)
                    file_id = message[kind]["file_id"]
                    self.assertEqual(root.download_file(file_id), data)
                    self.assertEqual(root.bot_api(method, chat_id=100001, **{kind: file_id})[kind], message[kind])
                    with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                        root.bot_api("sendDocument", chat_id=100001, document=file_id)
                    with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                        root.bot_api(method, chat_id=100001, **{kind: "https://example.org/media"})
                    invalid, invalid_type = _multipart(kind, b"bad bytes", name, {"chat_id": 100001})
                    with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                        root._request_once("/bot" + root.token + "/" + method, invalid, content_type=invalid_type)

    def test_bot_api_video_audio_albums(self):
        from tg_sandbox import _multipart
        with Sandbox.start() as root:
            def upload(method, kind, data, name):
                raw, content_type = _multipart(kind, data, name, {"chat_id": 100001})
                return root._request_once("/bot" + root.token + "/" + method, raw, content_type=content_type)[kind]["file_id"]
            video = upload("sendVideo", "video", b"\x00\x00\x00\x14ftypisom", "clip.mp4")
            audio = upload("sendAudio", "audio", b"ID3sample", "audio.mp3")
            for kind, file_id in (("video", video), ("audio", audio)):
                album = root.bot_api("sendMediaGroup", chat_id=100001, media=[
                    {"type": kind, "media": file_id}, {"type": kind, "media": file_id},
                ])
                self.assertEqual(album[0][kind]["file_id"], file_id)
                self.assertEqual(album[0]["media_group_id"], album[1]["media_group_id"])
            with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                root.bot_api("sendMediaGroup", chat_id=100001, media=[
                    {"type": "video", "media": video}, {"type": "audio", "media": audio},
                ])

    def test_bot_api_methods_are_case_insensitive(self):
        with Sandbox.start() as root:
            self.assertEqual(root.bot_api("GETME"), root.bot_api("getMe"))
            msg = root.bot_api("sendmessage", chat_id=100001, text="hello")
            self.assertEqual(msg["text"], "hello")
            self.assertEqual(root.bot_api("getupdates", timeout=0), [])

    def test_business_owner_enabled_before_attachment(self):
        with tempfile.TemporaryDirectory() as temp:
            db = Path(temp) / "state.sqlite"
            with Sandbox.start(database_path=db, timeout=60) as root:
                owner = root.create_user("Owner")["user"]["id"]
                root.set_business_account(owner, True)
                with root.create_bot("Business", "late_business_bot") as child:
                    child_id = child.bot_id
                    child.attach_user(owner, root.bot_id)
                    with self.assertRaisesRegex(RuntimeError, "HTTP 403"):
                        child.set_business_connection(owner, True)
                    child.set_business_eligibility(True)
                    conn = child.set_business_connection(owner, True)
                    self.assertTrue(conn["is_enabled"])
                    self.assertEqual(root.business_connections(), [])
                    root.set_business_account(owner, False)
                    self.assertFalse(child.business_connections()[0]["is_enabled"])
                    child.set_business_account(owner, True)
                    self.assertIn(owner, root.business_accounts())
                    self.assertTrue(child.set_business_connection(owner, True)["is_enabled"])
            # Emulate persisted data written by an older engine that dropped the projection.
            with closing(sqlite3.connect(db)) as conn, conn:
                payload = json.loads(conn.execute("SELECT payload FROM sandbox_state WHERE id=1").fetchone()[0])
                del payload["partitions"][str(child_id)]["business"]["owners"][str(owner)]
                conn.execute("UPDATE sandbox_state SET payload=? WHERE id=1", (json.dumps(payload),))
            with Sandbox.start(database_path=db, timeout=60) as root:
                with root.for_bot(child_id) as child:
                    self.assertIn(owner, child.business_accounts())
                    self.assertIn(owner, root.business_accounts())
                    self.assertTrue(child.business_connections()[0]["is_enabled"])
                    root.set_business_account(owner, False)
                    self.assertFalse(child.business_connections()[0]["is_enabled"])

    def test_group_url_entities(self):
        with Sandbox.start() as root:
            owner = root.create_user("Owner")["user"]["id"]
            group = root.create_group("Group", "supergroup", owner)
            chat = group["chat"]["id"]
            message = root.inject_group_message(chat, owner, "😀 https://example.com/path.")
            self.assertEqual(message["entities"], [{"type": "url", "offset": 3, "length": 24}])
            edited = root.edit_group_message(chat, owner, message["message_id"], "/start https://example.org")
            self.assertEqual(edited["entities"], [
                {"type": "bot_command", "offset": 0, "length": 6},
                {"type": "url", "offset": 7, "length": 19},
            ])

    def test_business_sdk_lifecycle(self):
        with Sandbox.start() as root:
            with root.create_bot("Business", "business_sdk_bot") as child:
                owner = child.create_user("Owner")["user"]["id"]
                peer = child.create_user("Customer")["user"]["id"]
                child.set_business_eligibility(True)
                child.set_business_account(owner, True)
                conn = child.set_business_connection(owner, True, {"can_reply": True, "can_read_messages": True, "can_delete_sent_messages": True})
                cid = conn["id"]
                child.select_business_chat(cid, peer, True)
                incoming = child.inject_business_message(cid, peer, "Question")
                child.bot_api("readBusinessMessage", business_connection_id=cid, chat_id=peer, message_id=incoming["message_id"])
                self.assertEqual(child.business_reads(cid), [incoming["message_id"]])
                reply = child.bot_api("sendMessage", business_connection_id=cid, chat_id=peer, text="Answer")
                child.edit_business_customer_message(cid, peer, incoming["message_id"], "Updated")
                self.assertEqual([m["text"] for m in child.business_messages(cid)], ["Updated", "Answer"])
                self.assertEqual(child.business_connections()[0]["id"], cid)
                self.assertEqual(child.business_chats()[0]["chat_id"], peer)
                child.advance_business_clock(86400)
                with self.assertRaises(RuntimeError):
                    child.bot_api("sendMessage", business_connection_id=cid, chat_id=peer, text="Expired")
                child.bot_api("deleteBusinessMessages", business_connection_id=cid, message_ids=[reply["message_id"]])
                child.delete_business_customer_messages(cid, peer, [incoming["message_id"]])
                self.assertEqual(child.business_messages(cid), [])
                self.assertEqual(root.business_connections(), [])
                with self.assertRaises(RuntimeError):
                    root.business_messages(cid)

    def test_webhook_sdk_scope(self):
        with Sandbox.start() as root:
            with root.create_bot("Hook", "webhook_sdk_bot") as child:
                url = "http://127.0.0.1:18081/hook"
                with self.assertRaisesRegex(RuntimeError, "HTTP 403"):
                    child.set_webhook(url)
                child.allow_webhook(url)
                self.assertEqual(child.webhook_authorization()["url"], url)
                self.assertEqual(root.webhook_authorization()["url"], "")
                self.assertTrue(child.set_webhook(url, secret_token="fixture_secret", allowed_updates=["message"]))
                info = child.webhook_info()
                self.assertEqual(info["url"], url)
                self.assertNotIn("secret_token", info)
                self.assertEqual(root.webhook_info()["url"], "")
                with self.assertRaisesRegex(RuntimeError, "HTTP 409"):
                    child.bot_api("getUpdates")
                child.delete_webhook()
                child.allow_webhook("")
                self.assertEqual(child.webhook_info()["url"], "")
                self.assertEqual(child.webhook_authorization()["url"], "")

    def test_media_group_sdk(self):
        with Sandbox.start() as root:
            with root.create_bot("Album", "album_sdk_bot") as child:
                items = [{"type": "document", "data": b"first", "filename": "first.txt", "caption": "One"}, {"type": "document", "data": b"second", "filename": "second.txt"}]
                messages = child.inject_media_group(items)
                self.assertEqual(len(messages), 2)
                self.assertEqual(messages[0]["media_group_id"], messages[1]["media_group_id"])
                self.assertEqual(messages[0]["caption"], "One")
                self.assertEqual(child.download_file(messages[1]["document"]["file_id"]), b"second")
                reused = child.send_media_group(100001, [{"type": "document", "file_id": messages[0]["document"]["file_id"]}, items[1]])
                self.assertEqual(len(reused), 2)
                self.assertNotEqual(reused[0]["media_group_id"], messages[0]["media_group_id"])
                with self.assertRaises((ValueError, RuntimeError)):
                    child.inject_media_group(items[:1])
                with self.assertRaises(RuntimeError):
                    root.send_media_group(100001, [{"type": "document", "file_id": m["document"]["file_id"]} for m in messages])
                self.assertEqual(root.messages(), [])
                self.assertEqual(len(child.messages()), 4)

    def test_group_sdk(self):
        with Sandbox.start() as root:
            with root.create_bot("Group", "group_sdk_bot") as child:
                owner = root.create_user("Owner")["user"]["id"]
                peer = root.create_user("Peer")["user"]["id"]
                for uid in (owner, peer):
                    child.attach_user(uid, root.bot_id)
                group = root.create_group("SDK Group", "supergroup", owner)
                chat = group["chat"]["id"]
                self.assertLess(chat, 0)
                self.assertEqual(child.groups(), [])
                root.attach_group(chat, child.bot_id)
                root.set_group_member(chat, peer, "member")
                root.set_group_member(chat, child.bot_id, "administrator", rights={"can_delete_messages": True, "can_restrict_members": True})
                self.assertEqual(root.group(chat), child.group(chat))
                root.set_group_privacy(True)
                self.assertTrue(root.group_privacy()["enabled"])
                self.assertFalse(child.group_privacy()["enabled"])
                message = child.inject_group_message(chat, peer, "original")
                root.edit_group_message(chat, peer, message["message_id"], "edited")
                answer = child.bot_api("sendMessage", chat_id=chat, text="answer", reply_parameters={"message_id": message["message_id"]})
                self.assertEqual(answer["reply_to_message"]["text"], "edited")
                self.assertEqual([m["text"] for m in root.messages(chat)], ["edited", "answer"])
                self.assertEqual(root.messages(chat), child.messages(chat))
                child.bot_api("banChatMember", chat_id=chat, user_id=peer)
                with self.assertRaisesRegex(RuntimeError, "HTTP 403"):
                    root.inject_group_message(chat, peer, "blocked")
                child.bot_api("deleteMessages", chat_id=chat, message_ids=[message["message_id"], answer["message_id"]])
                self.assertEqual(root.messages(chat), [])
                for bad in (100001, "../users"):
                    with self.assertRaises(ValueError):
                        root.group(bad)
                with self.assertRaises(ValueError):
                    root.set_group_privacy("true")

    def test_mini_app_launch(self):
        import hashlib
        import hmac
        from urllib.parse import parse_qsl
        with Sandbox.start() as root:
            url = "http://127.0.0.1:3000/app"
            with self.assertRaisesRegex(RuntimeError, "HTTP 403"):
                root.mini_app_launch(100001, url)
            root.allow_mini_app(url)
            self.assertEqual(root.mini_app_authorization()["url"], url)
            launch = root.mini_app_launch(100001, url, auth_date=1700000000, start_param="test", platform="ios", color_scheme="dark", viewport_height=640, viewport_width=390)
            self.assertEqual(launch["url"], url)
            self.assertEqual(launch["theme_params"]["bg_color"], "#17212b")
            pairs = dict(parse_qsl(launch["init_data"]))
            digest = pairs.pop("hash")
            secret = hmac.new(b"WebAppData", root.token.encode(), hashlib.sha256).digest()
            check = "\n".join(f"{k}={pairs[k]}" for k in sorted(pairs))
            self.assertEqual(digest, hmac.new(secret, check.encode(), hashlib.sha256).hexdigest())
            self.assertEqual(root.mini_app_init_data(100001, auth_date=1700000000, start_param="test")["init_data"], launch["init_data"])
            root.allow_mini_app("")
            with self.assertRaisesRegex(RuntimeError, "HTTP 403"):
                root.mini_app_launch(100001, url)

    def test_mini_app_cloud_storage(self):
        with Sandbox.start() as root:
            url = "http://127.0.0.1:3000/app"
            uid = root.create_user("Storage User")["user"]["id"]
            with root.create_bot("Storage Bot", "storage_sdk_bot") as child:
                child.attach_user(uid, root.bot_id)
                root.allow_mini_app(url)
                child.allow_mini_app(url)
                self.assertTrue(root.mini_app_storage(uid, url, "set", key="answer", value="42"))
                self.assertEqual(root.mini_app_storage(uid, url, "get", keys=["answer", "missing"]), {"answer": "42"})
                self.assertEqual(child.mini_app_storage(uid, url, "get_keys"), [])
                self.assertTrue(root.mini_app_storage(uid, url, "remove", keys=["answer"]))
                self.assertEqual(root.mini_app_storage(uid, url, "get", keys=["answer"]), {})
                self.assertEqual(root.mini_app_storage(uid, url, "get_keys"), [])
                self.assertEqual(root.messages(), [])

    def test_stars_sdk(self):
        with Sandbox.start() as root:
            uid = root.create_user("Buyer")["user"]["id"]
            root.send_message("/start", uid)
            with root.create_bot("Payment", "payment_sdk_bot") as child:
                child.attach_user(uid, root.bot_id)
                self.assertEqual(root.set_stars_balance(uid, 100)["available"], 100)
                self.assertEqual(child.stars_balance(uid)["balance"], 0)
                invoice = root.send_stars_invoice(uid, title="SDK item", description="Local", payload="sdk-order", label="Item", amount=25)
                query = root.checkout_invoice(uid, invoice["message_id"])
                self.assertEqual(root.stars_balance(uid)["reserved"], 25)
                self.assertEqual(root.advance_payment_clock(10)["expired_checkouts"], 1)
                with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                    root.answer_pre_checkout(query["id"], True)
                query = root.checkout_invoice(uid, invoice["message_id"])
                root.answer_pre_checkout(query["id"], True)
                self.assertEqual(root.my_star_balance()["amount"], 25)
                charge = root.messages(uid)[-1]["successful_payment"]["telegram_payment_charge_id"]
                with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                    child.refund_star_payment(uid, charge)
                root.refund_star_payment(uid, charge)
                self.assertEqual(root.stars_balance(uid)["balance"], 100)
                self.assertEqual(len(root.star_transactions()["transactions"]), 2)
                self.assertEqual(root.star_transactions(offset=1, limit=1)["transactions"][0]["receiver"]["user"]["id"], uid)
                self.assertGreater(root.payment_clock()["unix_time"], 0)


    def test_stars_subscription_sdk(self):
        with Sandbox.start() as root:
            uid = 100001
            fields = dict(title="Membership", description="Local", payload="sdk-monthly", label="Month", amount=10)
            with self.assertRaisesRegex(ValueError, "subscription period"):
                root.create_stars_invoice_link(**fields, subscription_period=1)
            root.set_stars_balance(uid, 25)
            link = root.create_stars_invoice_link(**fields, subscription_period=2592000)
            q = root.checkout_invoice_link(uid, link)["pre_checkout_query"]
            root.answer_pre_checkout(q["id"], True)
            receipt = root.messages(uid)[-1]["successful_payment"]
            self.assertTrue(receipt["is_first_recurring"])
            charge = receipt["telegram_payment_charge_id"]
            self.assertTrue(root.star_subscription(uid, charge)["auto_renew"])
            root.edit_user_star_subscription(uid, charge, True)
            with self.assertRaisesRegex(RuntimeError, "HTTP 409"):
                root.set_star_subscription_auto_renew(uid, charge, True)
            root.edit_user_star_subscription(uid, charge, False)
            self.assertFalse(root.star_subscription(uid, charge)["auto_renew"])
            root.set_star_subscription_auto_renew(uid, charge, True)
            self.assertEqual(root.advance_payment_clock(2592000)["renewed_subscriptions"], 1)
            self.assertEqual(root.advance_payment_clock(2592000)["ended_subscriptions"], 1)
            self.assertTrue(root.star_subscription(uid, charge)["ended"])
            self.assertEqual(root.stars_balance(uid)["balance"], 5)
            with self.assertRaisesRegex(RuntimeError, "HTTP 409"):
                root.set_star_subscription_auto_renew(uid, charge, True)


    def test_scenario_sdk(self):
        with Sandbox.start() as root:
            with root.create_bot("Scenario", "scenario_sdk_bot") as child:
                plan = {"version": 1, "steps": [
                    {"op": "send_message", "user_id": 100001, "text": "/start"},
                    {"op": "expect_message", "user_id": 100001, "text": "missing"},
                ]}
                report = child.run_scenario(plan)
                self.assertFalse(report["passed"])
                self.assertEqual(len(report["steps"]), 2)
                self.assertEqual(report["steps"][1]["code"], "message_not_found")
                self.assertEqual([m["text"] for m in child.messages()], ["/start"])
                self.assertEqual(root.messages(), [])
                with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                    child.run_scenario({**plan, "version": 2})
                with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                    child.run_scenario({"version": 1, "steps": [
                        {"op": "send_message", "user_id": 100001, "text": "never"},
                        {"op": "unknown"},
                    ]})
                self.assertEqual(len(child.messages()), 1)


    def test_snapshot_sdk_replay(self):
        with Sandbox.start() as root:
            uid = 100001
            root.set_stars_balance(uid, 80)
            info = root.create_snapshot("baseline")
            self.assertEqual(info["name"], "baseline")
            self.assertGreater(info["bytes"], 0)
            self.assertEqual(root.list_snapshots(), [info])
            plan = {"version": 1, "steps": [
                {"op": "send_message", "user_id": uid, "text": "/start"},
                {"op": "expect_message", "user_id": uid, "text": "missing"},
            ]}

            def replay():
                report = root.run_scenario(plan)
                updates = root.bot_api("getUpdates")
                self.assertEqual(len(updates), 1)
                self.assertEqual(updates[0]["message"]["text"], "/start")
                root.bot_api("getUpdates", offset=updates[0]["update_id"] + 1)
                root.set_stars_balance(uid, 10)
                return report, updates[0]["update_id"], updates[0]["message"]["message_id"]

            first = replay()
            self.assertTrue(root.restore_snapshot("baseline"))
            self.assertEqual(root.messages(), [])
            self.assertEqual(root.bot_api("getUpdates"), [])
            self.assertEqual(root.stars_balance(uid)["balance"], 80)
            self.assertEqual(replay(), first)
            with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                root.create_snapshot("../bad")
            with self.assertRaisesRegex(RuntimeError, "HTTP 409"):
                root.create_snapshot("baseline")
            self.assertTrue(root.delete_snapshot("baseline"))
            self.assertEqual(root.list_snapshots(), [])
            with self.assertRaisesRegex(RuntimeError, "HTTP 404"):
                root.restore_snapshot("baseline")
            with root.create_bot("Snapshot", "snapshot_sdk_bot") as child:
                with self.assertRaisesRegex(RuntimeError, "HTTP 404"):
                    child.list_snapshots()
                root.create_snapshot("multi")
                child.send_message("child later")
                root.restore_snapshot("multi")
                self.assertEqual(child.messages(), [])


    def test_scenario_json_portability(self):
        with Sandbox.start() as root:
            plan = {"version": 1, "steps": [
                {"op": "send_message", "user_id": 100001, "text": "Привет 👋"},
                {"op": "expect_message", "user_id": 100001, "text": "missing", "timeout_ms": 0},
            ]}
            self.assertEqual(root.validate_scenario(plan), plan)
            document = root.export_scenario(plan)
            self.assertEqual(json.loads(document), plan)
            self.assertEqual(root.import_scenario(document), plan)
            self.assertEqual(root.messages(), [])
            for bad in ("{", '{"version":2,"steps":[]}', document + "{}", " " * 65537 + document):
                with self.assertRaisesRegex((RuntimeError, ValueError), "HTTP 400|scenario document"):
                    root.import_scenario(bad)
            with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                root.export_scenario({"version": 1, "steps": [{"op": "fetch", "url": "https://example.com"}]})
            self.assertFalse(root.run_scenario(root.import_scenario(document))["passed"])
            self.assertEqual(root.messages()[0]["text"], "Привет 👋")


    def test_fault_sdk_rate_limit(self):
        with Sandbox.start() as root:
            with root.create_bot("Fault", "fault_sdk_bot") as child:
                rule = {"method": "sendMessage", "kind": "rate_limit", "count": 2, "retry_after": 1}
                self.assertEqual(child.set_fault(rule), rule)
                self.assertEqual(child.list_faults(), [rule])
                self.assertEqual(root.list_faults(), [])
                with self.assertRaises(RuntimeError) as caught:
                    child.bot_api("sendMessage", chat_id=100001, text="limited")
                self.assertEqual(caught.exception.status, 429)
                self.assertEqual(caught.exception.retry_after, 1)
                self.assertEqual(child.list_faults()[0]["count"], 1)
                self.assertEqual(child.messages(), [])
                root.bot_api("sendMessage", chat_id=100001, text="root ok")
                self.assertTrue(child.clear_faults())
                child.bot_api("sendMessage", chat_id=100001, text="child ok")
                self.assertEqual(child.list_faults(), [])
                with self.assertRaisesRegex(RuntimeError, "HTTP 400"):
                    child.set_fault({**rule, "retry_after": 0})

    def test_start_rejects_binary_argument(self):
        with self.assertRaises(TypeError):
            Sandbox.start(binary="missing-sandbox-runtime.invalid")

if __name__ == "__main__":
    unittest.main()

