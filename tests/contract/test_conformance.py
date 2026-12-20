"""Telegram Bot API wire-level behavior fixtures shared by both engines."""
import unittest
import os
import test_advanced


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class TelegramConformance(unittest.TestCase):
    setUp = test_advanced.AdvancedContract.setUp
    stop = test_advanced.AdvancedContract.stop
    request = test_advanced.AdvancedContract.request
    call = test_advanced.AdvancedContract.call
    ctl = test_advanced.AdvancedContract.ctl
    bot = test_advanced.AdvancedContract.bot
    user = test_advanced.AdvancedContract.user

    def test_default_webhook_update_types_and_missing_text_error(self):
        kinds = self.bot("getWebhookInfo")["allowed_updates"]
        for kind in ("poll", "poll_answer", "inline_query"):
            self.assertIn(kind, kinds)
        for kind in ("chat_member", "message_reaction", "message_reaction_count"):
            self.assertNotIn(kind, kinds)
        status, result = self.request("/bot" + self.config["bot_token"] + "/sendMessage", {})
        self.assertEqual(status, 400)
        self.assertEqual(result["description"], "Bad Request: invalid message entities or parse mode")

    def test_text_formatting_and_explicit_entities(self):
        data = {"chat_id": 100001}
        msg = self.bot("sendMessage", {**data, "parse_mode": "HTML",
                                       "text": "😀 <b>bold</b> &amp; <a href=\"https://example.org\">link</a>"})
        self.assertEqual(msg["text"], "😀 bold & link")
        self.assertEqual(msg["entities"], [
            {"type": "bold", "offset": 3, "length": 4},
            {"type": "text_link", "offset": 10, "length": 4, "url": "https://example.org"},
        ])
        updated = self.bot("editMessageText", {**data, "message_id": msg["message_id"],
            "parse_mode": "MarkdownV2", "text": "😀 *bold* _italic_"})
        self.assertEqual(updated["text"], "😀 bold italic")
        self.assertEqual(updated["entities"], [
            {"type": "bold", "offset": 3, "length": 4},
            {"type": "italic", "offset": 8, "length": 6},
        ])
        explicit = {"type": "underline", "offset": 3, "length": 4}
        sent = self.bot("sendMessage", {**data, "text": "😀 text", "entities": [explicit]})
        self.assertEqual(sent["entities"], [explicit])
        self.bot("sendMessage", {**data, "parse_mode": "HTML", "text": "<b>unclosed"}, 400)
        self.bot("sendMessage", {**data, "text": "😀 text",
                                  "entities": [{"type": "bold", "offset": 1, "length": 1}]}, 400)

    def test_long_invalid_html_tag_is_rejected(self):
        self.bot("sendMessage", {"chat_id": 100001, "parse_mode": "HTML",
                                 "text": "<" + "a" * 10000 + "!>"}, 400)

    def test_formatting_nesting_and_blockquotes(self):
        data = {"chat_id": 100001}
        nested = self.bot("sendMessage", {**data, "parse_mode": "HTML",
                                           "text": "<b>Bold <i>italic</i></b>"})
        self.assertEqual(nested["text"], "Bold italic")
        self.assertEqual(nested["entities"], [{"type": "bold", "offset": 0, "length": 11},
                                              {"type": "italic", "offset": 5, "length": 6}])
        quoted = self.bot("sendMessage", {**data, "parse_mode": "MarkdownV2",
                                           "text": ">Quote first\n>Quote second"})
        self.assertEqual(quoted["text"], "Quote first\nQuote second")
        self.assertEqual(quoted["entities"], [
            {"type": "blockquote", "offset": 0, "length": 24}])
        for malformed in ("<b><code>code</code></b>", "<a href=\"https://example.org\"><a href=\"https://example.net\">x</a></a>",
                          "<b bogus=\"1\">x</b>", "<b>&nbsp;</b>", "<blockquote><blockquote>x</blockquote></blockquote>"):
            self.bot("sendMessage", {**data, "parse_mode": "HTML", "text": malformed}, 400)
        self.bot("sendMessage", {**data, "text": "abcdef", "entities": [
            {"type": "url", "offset": 0, "length": 6}, {"type": "text_link", "offset": 1, "length": 2,
                                                      "url": "https://example.org"}]}, 400)

    def test_business_bot_edit_and_reply_window(self):
        owner, peer = self.user("Owner"), self.user("Customer")
        self.ctl("business/eligibility", {"enabled": True})
        self.ctl("business/accounts", {"user_id": owner, "enabled": True})
        conn = self.ctl("business/connections", {
            "user_id": owner, "is_enabled": True, "rights": {"can_reply": True}})
        data = {"business_connection_id": conn["id"], "chat_id": peer}
        self.ctl("business/chats", {**data, "enabled": True})
        self.ctl("business/messages", {**data, "text": "Question"})
        reply = self.bot("sendMessage", {**data, "text": "Reply"})
        edit = {**data, "message_id": reply["message_id"], "text": "Updated"}
        updated = self.bot("editMessageText", edit)
        self.assertEqual(updated["text"], "Updated")
        self.assertEqual(updated["business_connection_id"], conn["id"])
        self.assertEqual(updated["sender_business_bot"]["id"], 123456)
        self.assertEqual(updated["message_id"], reply["message_id"])
        self.ctl("business/clock", {"advance_seconds": 86400})
        self.bot("editMessageText", {**edit, "text": "Expired"}, 403)

    def test_chat_action_location_contact_and_forward_copy(self):
        data = {"chat_id": 100001}
        self.assertIs(self.bot("sendChatAction", {**data, "action": "typing"}), True)
        self.bot("sendChatAction", {**data, "action": "invalid"}, 400)
        self.bot("sendChatAction", {**data, "action": {}}, 400)
        self.assertEqual(self.ctl("messages"), [])
        location = self.bot("sendLocation", {**data, "latitude": 52.52, "longitude": 13.405})
        self.assertAlmostEqual(location["location"]["latitude"], 52.52)
        self.assertAlmostEqual(location["location"]["longitude"], 13.405)
        self.bot("sendLocation", {**data, "latitude": 101, "longitude": 13.405}, 400)
        venue = self.bot("sendVenue", {**data, "latitude": 52.52, "longitude": 13.405,
                                         "title": "Fixture Venue", "address": "Test Street"})
        self.assertEqual(venue["venue"]["title"], "Fixture Venue")
        self.assertEqual(venue["venue"]["address"], "Test Street")
        self.assertAlmostEqual(venue["venue"]["location"]["latitude"], 52.52)
        self.bot("sendVenue", {**data, "latitude": -100, "longitude": 13.405,
                               "title": "Invalid", "address": "Test Street"}, 400)
        contact = self.bot("sendContact", {**data, "phone_number": "+12025550101",
                                            "first_name": "Fixture", "last_name": "Contact"})
        self.assertEqual(contact["contact"]["phone_number"], "+12025550101")
        self.assertEqual(contact["contact"]["first_name"], "Fixture")
        source = self.ctl("messages", {"text": "Forward this"})
        route = {**data, "from_chat_id": 100001, "message_id": source["message_id"]}
        forwarded = self.bot("forwardMessage", route)
        self.assertEqual(forwarded["text"], source["text"])
        self.assertEqual(forwarded["forward_origin"]["type"], "user")
        self.assertEqual(forwarded["forward_origin"]["sender_user"]["id"], 100001)
        self.assertEqual(forwarded["forward_origin"]["date"], source["date"])
        forwarded_again = self.bot("forwardMessage", {**route, "message_id": forwarded["message_id"]})
        self.assertEqual(forwarded_again["forward_origin"], forwarded["forward_origin"])
        copied = self.bot("copyMessage", route)
        self.assertEqual(set(copied), {"message_id"})
        history = self.ctl("messages")
        copy = next(m for m in history if m["message_id"] == copied["message_id"])
        self.assertEqual(copy["text"], "Forward this")
        self.assertNotIn("forward_origin", copy)

    def test_extra_messages_in_group_and_permission_denials(self):
        owner = self.user("Owner")
        gid = self.ctl("groups", {"title": "Group", "type": "supergroup",
                                  "owner_id": owner})["chat"]["id"]
        data = {"chat_id": gid}
        self.assertIs(self.bot("sendChatAction", {**data, "action": "typing"}), True)
        loc = self.bot("sendLocation", {**data, "latitude": 0, "longitude": 0})
        self.assertEqual(loc["chat"]["id"], gid)
        self.assertEqual(loc["location"], {"latitude": 0, "longitude": 0})
        msg = self.ctl(f"groups/{gid}/messages", {"user_id": owner, "text": "Fixture"})
        cp = self.bot("copyMessage", {"chat_id": 100001, "from_chat_id": gid,
                                      "message_id": msg["message_id"]})
        latest = self.ctl("messages?chat_id=100001")[-1]
        self.assertEqual(latest["message_id"], cp["message_id"])
        self.assertEqual(latest["text"], "Fixture")
        self.bot("leaveChat", data)
        self.bot("sendLocation", {**data, "latitude": 0, "longitude": 0}, 403)


    def test_bulk_forward_and_copy(self):
        first = self.ctl("messages", {"text": "One"})
        second = self.ctl("messages", {"text": "Two"})
        ids = [first["message_id"], second["message_id"]]
        data = {"chat_id": 100001, "from_chat_id": 100001, "message_ids": ids}
        forwarded = self.bot("forwardMessages", data)
        copied = self.bot("copyMessages", data)
        self.assertEqual(len(forwarded), 2)
        self.assertEqual(len(copied), 2)
        self.assertTrue(all(set(entry) == {"message_id"} for entry in forwarded + copied))
        history = {m["message_id"]: m for m in self.ctl("messages")}
        self.assertEqual([history[entry["message_id"]]["text"] for entry in forwarded], ["One", "Two"])
        self.assertEqual([history[entry["message_id"]]["text"] for entry in copied], ["One", "Two"])
        self.assertTrue(all(history[entry["message_id"]]["forward_origin"]["sender_user"]["id"] == 100001
                            for entry in forwarded))
        self.assertTrue(all("forward_origin" not in history[entry["message_id"]] for entry in copied))
        self.bot("forwardMessages", {**data, "message_ids": ids[::-1]}, 400)
        self.bot("copyMessages", {**data, "message_ids": [ids[0], ids[0]]}, 400)

    def test_poll_vote_and_stop(self):
        msg = self.bot("sendPoll", {"chat_id": 100001, "question": "Choose one",
                                  "options": [{"text": "A"}, {"text": "B"}], "is_anonymous": False})
        poll = msg["poll"]
        self.assertEqual(poll["question"], "Choose one")
        self.assertEqual([option["text"] for option in poll["options"]], ["A", "B"])
        self.assertEqual(poll["total_voter_count"], 0)
        self.assertFalse(poll["is_closed"])
        self.ctl("polls/votes", {"user_id": 100001, "poll_id": poll["id"], "option_ids": [2]}, 400)
        self.ctl("polls/votes", {"user_id": 100001, "poll_id": poll["id"], "option_ids": [1]})
        updates = self.bot("getUpdates", {"timeout": 0})
        answers = [update["poll_answer"] for update in updates if "poll_answer" in update]
        self.assertEqual(answers[-1]["poll_id"], poll["id"])
        self.assertEqual(answers[-1]["user"]["id"], 100001)
        self.assertEqual(answers[-1]["option_ids"], [1])
        stopped = self.bot("stopPoll", {"chat_id": 100001, "message_id": msg["message_id"]})
        self.assertEqual(stopped["id"], poll["id"])
        self.assertTrue(stopped["is_closed"])
        self.assertEqual(stopped["total_voter_count"], 1)
        self.assertEqual([option["voter_count"] for option in stopped["options"]], [0, 1])
        self.ctl("polls/votes", {"user_id": 100001, "poll_id": poll["id"], "option_ids": [0]}, 400)

    def test_inline_query_answer(self):
        query = self.ctl("inline-queries", {"user_id": 100001, "query": "test"})
        self.assertEqual(query["query"], "test")
        self.assertEqual(query["from"]["id"], 100001)
        updates = self.bot("getUpdates", {"timeout": 0})
        self.assertIn(query, [update["inline_query"] for update in updates if "inline_query" in update])
        result = {"type": "article", "id": "article-1", "title": "Test",
                  "input_message_content": {"message_text": "Inline answer"}}
        self.assertIs(self.bot("answerInlineQuery", {"inline_query_id": query["id"], "results": [result]}), True)
        self.bot("answerInlineQuery", {"inline_query_id": "missing", "results": [result]}, 400)
        self.bot("answerInlineQuery", {"inline_query_id": query["id"], "results": {}}, 400)

    def test_message_reaction_validation(self):
        msg = self.ctl("messages", {"text": "React to me"})
        data = {"chat_id": 100001, "message_id": msg["message_id"]}
        self.assertIs(self.bot("setMessageReaction", {**data, "reaction": [{"type":"emoji","emoji":"👍"}]}), True)
        self.bot("setMessageReaction", {**data, "reaction": [{"type":"paid"}]}, 400)
        self.bot("setMessageReaction", {**data, "reaction": [{"type":"emoji","emoji":"👍"},
                         {"type":"emoji","emoji":"❤️"}]}, 400)
        self.assertIs(self.bot("setMessageReaction", {**data, "reaction": []}), True)
        updates = self.bot("getUpdates", {"timeout": 0})
        self.assertFalse(any("message_reaction" in update for update in updates))


    def test_non_admin_reaction_updates_are_suppressed(self):
        owner = self.user("Owner")
        gid = self.ctl("groups", {"title": "Reactions", "type": "supergroup",
                                  "owner_id": owner})["chat"]["id"]
        msg = self.bot("sendMessage", {"chat_id": gid, "text": "Test reaction"})
        self.bot("getUpdates", {"allowed_updates": ["message_reaction"], "timeout": 0})
        self.ctl("reactions", {"user_id": owner, "chat_id": gid, "message_id": msg["message_id"],
                                "reaction": [{"type": "emoji", "emoji": "👍"}]})
        updates = self.bot("getUpdates", {"timeout": 0})
        self.assertFalse(any("message_reaction" in update for update in updates))

    def test_user_group_reaction_update(self):
        owner = self.user("Owner")
        gid = self.ctl("groups", {"title": "Reactions", "type": "supergroup",
                                  "owner_id": owner})["chat"]["id"]
        self.ctl(f"groups/{gid}/members", {"user_id": 123456, "status": "administrator",
                                            "rights": {"can_delete_messages": True}})
        msg = self.bot("sendMessage", {"chat_id": gid, "text": "Test reaction"})
        self.bot("getUpdates", {"allowed_updates": ["message_reaction"], "timeout": 0})
        reaction = {"type": "emoji", "emoji": "👍"}
        self.ctl("reactions", {"user_id": owner, "chat_id": gid, "message_id": msg["message_id"],
                                "reaction": [reaction]})
        updates = self.bot("getUpdates", {"timeout": 0})
        change = [u["message_reaction"] for u in updates if "message_reaction" in u][-1]
        self.assertEqual(change["chat"]["id"], gid)
        self.assertEqual(change["message_id"], msg["message_id"])
        self.assertEqual(change["user"]["id"], owner)
        self.assertEqual(change["old_reaction"], [])
        self.assertEqual(change["new_reaction"], [reaction])
        self.ctl("reactions", {"user_id": owner, "chat_id": gid,
                                "message_id": msg["message_id"], "reaction": []})
        updates = self.bot("getUpdates", {"offset": updates[-1]["update_id"] + 1, "timeout": 0})
        change = [u["message_reaction"] for u in updates if "message_reaction" in u][-1]
        self.assertEqual(change["old_reaction"], [reaction])
        self.assertEqual(change["new_reaction"], [])



if __name__ == "__main__":
    unittest.main()
