import unittest
import tempfile
import copy
from pathlib import Path

from tg_sandbox.engine import LocalEngine, ApiError
from tg_sandbox.groups import group_control, group_bot
from tg_sandbox import Sandbox


class GroupEngineTests(unittest.TestCase):
    def setUp(self):
        self.engine = LocalEngine()
        self.addCleanup(self.engine.close)

    def create(self, kind="supergroup"):
        return group_control(self.engine, "POST", "/groups", {
            "title": "Test group", "type": kind, "owner_id": 100001
        })

    def test_group_creation_and_private_owner(self):
        group = self.create()
        chat_id = group["chat"]["id"]
        self.assertLess(chat_id, 0)
        self.assertEqual(group["members"]["100001"]["status"], "creator")
        chat = group_bot(self.engine, "getChat", {"chat_id": chat_id})
        self.assertEqual(chat["type"], "supergroup")
        self.assertTrue(chat["permissions"]["can_send_messages"])
        self.assertEqual(group_bot(self.engine, "getChatMemberCount", {"chat_id": chat_id}), 2)

    def test_group_control_members_include_sparse_rights(self):
        group = self.create()
        gid = group["chat"]["id"]
        self.assertEqual(group["members"]["100001"]["rights"], {})
        self.assertEqual(group["members"]["123456"]["rights"], {})
        updated = group_control(self.engine, "POST", f"/groups/{gid}/members",
                                {"user_id": 123456, "status": "administrator",
                                 "rights": {"can_change_info": True, "can_delete_messages": False}})
        self.assertEqual(updated["members"]["123456"]["rights"], {"can_change_info": True})

    def test_member_cannot_post_to_channel(self):
        chat_id = self.create("channel")["chat"]["id"]
        with self.assertRaises(ApiError) as err:
            group_bot(self.engine, "sendMessage", {"chat_id": chat_id, "text": "blocked"})
        self.assertEqual(err.exception.status, 403)
        self.assertEqual(self.engine.state["messages"], [])

    def test_control_messages_and_membership(self):
        chat_id = self.create()["chat"]["id"]
        msg = group_control(self.engine, "POST", f"/groups/{chat_id}/messages",
                            {"user_id": 100001, "text": "hello"})
        self.assertEqual(msg["text"], "hello")
        self.assertEqual(msg["chat"]["id"], chat_id)
        with self.assertRaises(ApiError):
            group_control(self.engine, "POST", f"/groups/{chat_id}/members",
                          {"user_id": 100001, "status": "left"})

    def test_moderation_rights_and_channel_post(self):
        gid = self.create("channel")["chat"]["id"]
        path = f"/groups/{gid}"
        bot = self.engine.state["bot"]["id"]
        group_control(self.engine, "POST", path + "/members",
                      {"user_id": bot, "status": "administrator",
                       "rights": {"can_post_messages": True, "can_edit_messages": True,
                                  "can_delete_messages": True, "can_change_info": True}})
        msg = group_bot(self.engine, "sendMessage", {"chat_id": gid, "text": "Announcement"})
        self.assertNotIn("from", msg)
        self.assertEqual(msg["sender_chat"]["id"], gid)
        group_bot(self.engine, "setChatTitle", {"chat_id": gid, "title": "New title"})
        self.assertEqual(group_bot(self.engine, "getChat", {"chat_id": gid})["title"], "New title")
        group_bot(self.engine, "editMessageText", {"chat_id": gid, "message_id": msg["message_id"], "text": "Edit"})
        group_bot(self.engine, "deleteMessage", {"chat_id": gid, "message_id": msg["message_id"]})
        self.assertEqual(self.engine.state["messages"], [])

    def test_moderation_preserves_protected_owner_and_restricts_member(self):
        gid = self.create()["chat"]["id"]
        peer = self.engine.control("POST", "/users", {"first_name": "Peer"})["user"]["id"]
        path = f"/groups/{gid}/members"
        group_control(self.engine, "POST", path, {"user_id": peer, "status": "member"})
        group_control(self.engine, "POST", path, {"user_id": 123456, "status": "administrator",
                      "rights": {"can_restrict_members": True}})
        with self.assertRaises(ApiError) as err:
            group_bot(self.engine, "banChatMember", {"chat_id": gid, "user_id": 100001})
        self.assertEqual(err.exception.status, 403)
        group_bot(self.engine, "restrictChatMember",
                  {"chat_id": gid, "user_id": peer, "permissions": {"can_send_messages": False}})
        self.assertEqual(group_bot(self.engine, "getChatMember", {"chat_id": gid, "user_id": peer})["status"], "restricted")
        with self.assertRaises(ApiError):
            group_control(self.engine, "POST", f"/groups/{gid}/messages", {"user_id": peer, "text": "muted"})

    def test_failed_persistence_restores_group(self):
        with tempfile.TemporaryDirectory() as temp:
            engine = LocalEngine(str(Path(temp) / "state.sqlite"))
            try:
                group = group_control(engine, "POST", "/groups",
                                      {"title": "Before", "type": "group", "owner_id": 100001})
                gid = group["chat"]["id"]
                engine.db.execute("CREATE TRIGGER reject_save BEFORE UPDATE ON sandbox_state BEGIN SELECT RAISE(ABORT,'fixture'); END")
                with self.assertRaises(ApiError) as err:
                    group_control(engine, "POST", f"/groups/{gid}/members",
                                  {"user_id": 123456, "status": "left"})
                self.assertEqual(err.exception.status, 503)
                self.assertEqual(group_control(engine, "GET", f"/groups/{gid}", {})["members"]["123456"]["status"], "member")
            finally:
                engine.close()

    def test_privacy_hides_unaddressed_human_edits(self):
        gid = self.create()["chat"]["id"]
        group_control(self.engine, "POST", "/groups/privacy", {"enabled": True})
        msg = group_control(self.engine, "POST", f"/groups/{gid}/messages",
                            {"user_id": 100001, "text": "private text"})
        group_control(self.engine, "POST", f"/groups/{gid}/edit",
                      {"user_id": 100001, "message_id": msg["message_id"], "text": "still private"})
        self.assertEqual(self.engine.state["updates"], [])
        group_control(self.engine, "POST", f"/groups/{gid}/edit",
                      {"user_id": 100001, "message_id": msg["message_id"], "text": "/start"})
        self.assertEqual(self.engine.state["updates"][-1]["edited_message"]["text"], "/start")

    def test_shared_group_projections_and_history(self):
        owner = self.engine.control("POST", "/users", {"first_name": "Owner"})["user"]["id"]
        child_id = self.engine.control("POST", "/bots", {"first_name": "Other", "username": "other_test_bot"})["bot"]["id"]
        child = self.engine.root.partitions[child_id]
        account = self.engine.state["accounts"][str(owner)]
        account["shared_identity"] = True
        child.state["accounts"][str(owner)] = copy.deepcopy(account)
        gid = group_control(self.engine, "POST", "/groups",
                            {"title": "Shared", "type": "supergroup", "owner_id": owner})["chat"]["id"]
        group_control(self.engine, "POST", f"/groups/{gid}/attach", {"bot_id": child_id})
        msg = group_control(self.engine, "POST", f"/groups/{gid}/messages", {"user_id": owner, "text": "hello"})
        self.assertEqual(child.state["messages"][-1], msg)
        reply = group_bot(child, "sendMessage", {"chat_id": gid, "text": "reply"})
        self.assertEqual(self.engine.state["messages"][-1], reply)
        group_bot(child, "deleteMessage", {"chat_id": gid, "message_id": reply["message_id"]})
        self.assertEqual(self.engine.state["messages"], child.state["messages"])

    def test_sdk_group_routes(self):
        with Sandbox.attach(self.engine.config) as sdk:
            group = sdk.create_group("SDK group", "supergroup", 100001)
            gid = group["chat"]["id"]
            message = sdk.inject_group_message(gid, 100001, "hello")
            self.assertEqual(sdk.bot_api("getChat", chat_id=gid)["title"], "SDK group")
            self.assertEqual(sdk.bot_api("getChatMemberCount", chat_id=gid), 2)
            self.assertEqual(sdk.edit_group_message(gid, 100001, message["message_id"], "edited")["text"], "edited")
