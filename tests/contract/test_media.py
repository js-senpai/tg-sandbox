"""Shared multipart, file scope and local-only media contracts."""
import json
import os
import subprocess
import unittest
import urllib.error
import urllib.request

from test_http import startup


@unittest.skipUnless(os.environ.get("TG_SANDBOX_ENGINE"), "Set TG_SANDBOX_ENGINE")
class MediaContract(unittest.TestCase):
    def setUp(self):
        self.process, self.config = startup(json.loads(os.environ["TG_SANDBOX_ENGINE"]))
        self.addCleanup(self.stop)
        self.http = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        self.bot = "/bot" + self.config["bot_token"] + "/"

    def stop(self):
        self.process.terminate()
        try:
            self.process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()
        finally:
            self.process.stdout.close()

    def request(self, path, body=None, content_type=None, control=False):
        headers = {"Authorization": "Bearer " + self.config["control_key"]} if control else {}
        if content_type:
            headers["Content-Type"] = content_type
        req = urllib.request.Request(self.config["api_root"] + path, body, headers)
        try:
            response = self.http.open(req, timeout=5)
        except urllib.error.HTTPError as exc:
            response = exc
        with response:
            raw = response.read()
            return response.status, raw, response.headers

    def json(self, path, data, control=False, status=200):
        code, raw, _ = self.request(path, json.dumps(data).encode(), "application/json", control)
        result = json.loads(raw)
        self.assertEqual(code, status, result)
        return result.get("result")

    def upload(self, path, fields, files, control=False, status=200):
        boundary = "tg-sandbox-contract-boundary"
        parts = []
        for key, value in fields.items():
            parts.append(f'--{boundary}\r\nContent-Disposition: form-data; name="{key}"\r\n\r\n{value}\r\n'.encode())
        for key, (filename, data) in files.items():
            parts.append(f'--{boundary}\r\nContent-Disposition: form-data; name="{key}"; filename="{filename}"\r\nContent-Type: application/octet-stream\r\n\r\n'.encode() + data + b"\r\n")
        parts.append(f"--{boundary}--\r\n".encode())
        code, raw, _ = self.request(path, b"".join(parts), "multipart/form-data; boundary=" + boundary, control)
        result = json.loads(raw)
        self.assertEqual(code, status, result)
        return result.get("result")

    def test_document_roundtrip_and_rejected_external_sources(self):
        doc = b"synthetic document"
        msg = self.upload(self.bot + "sendDocument", {"chat_id": 100001, "caption": "A document"},
                          {"document": ("sample.txt", doc)})
        self.assertEqual(msg["caption"], "A document")
        file_id = msg["document"]["file_id"]
        self.assertEqual(msg["document"]["file_name"], "sample.txt")
        info = self.json(self.bot + "getFile", {"file_id": file_id})
        self.assertEqual(info["file_size"], len(doc))
        route = "/file/bot" + self.config["bot_token"] + "/" + info["file_path"]
        code, raw, headers = self.request(route)
        self.assertEqual((code, raw, headers["Content-Type"]), (200, doc, "application/octet-stream"))
        self.json(self.bot + "sendDocument", {"chat_id": 100001, "document": file_id})
        for source in ("https://example.com/file", "file:///etc/passwd", "../../secret"):
            self.json(self.bot + "sendDocument", {"chat_id": 100001, "document": source}, status=400)
        self.upload(self.bot + "sendDocument", {"chat_id": 100001},
                    {"document": ("../bad.txt", b"bad")}, status=400)
        self.upload(self.bot + "sendDocument", {"chat_id": 100001},
                    {"document": ("large.txt", b"x" * 1048577)}, status=413)

    def test_named_attachments_and_incoming_album(self):
        fields = {"chat_id": 100001, "document": "attach://upload_A"}
        self.upload(self.bot + "sendDocument", fields, {"upload_A": ("a.txt", b"a")})
        self.upload(self.bot + "sendDocument", dict(fields, document="attach://missing"),
                    {"upload_A": ("a.txt", b"a")}, status=400)
        self.upload(self.bot + "sendDocument", fields,
                    {"upload_A": ("a.txt", b"a"), "extra": ("b.txt", b"b")}, status=400)
        media = json.dumps([{"type": "document", "media": "attach://a"},
                            {"type": "document", "media": "attach://b"}])
        album = self.upload("/sandbox/v1/media-groups", {"user_id": 100001, "media": media},
                            {"a": ("a.txt", b"a"), "b": ("b.txt", b"b")}, control=True)
        self.assertEqual(len(album), 2)
        self.assertTrue(album[0]["media_group_id"])
        self.assertEqual(album[0]["media_group_id"], album[1]["media_group_id"])
        updates = self.json(self.bot + "getUpdates", {})
        self.assertEqual([u["message"]["media_group_id"] for u in updates], [album[0]["media_group_id"]] * 2)

    def test_media_caption_formatting(self):
        msg = self.upload(self.bot + "sendDocument", {
            "chat_id": 100001, "caption": "😀 <b>Report</b>", "parse_mode": "HTML"},
            {"document": ("report.txt", b"synthetic report")})
        self.assertEqual(msg["caption"], "😀 Report")
        self.assertEqual(msg["caption_entities"], [{"type": "bold", "offset": 3, "length": 6}])
        data = {"chat_id": 100001, "message_id": msg["message_id"], "caption": "😀 updated",
                "caption_entities": [{"type": "italic", "offset": 3, "length": 7}]}
        updated = self.json(self.bot + "editMessageCaption", data)
        self.assertEqual(updated["caption"], data["caption"])
        self.assertEqual(updated["caption_entities"], data["caption_entities"])
        cleared = self.json(self.bot + "editMessageCaption", {
            "chat_id": 100001, "message_id": msg["message_id"], "caption": "plain"})
        self.assertEqual(cleared["caption"], "plain")
        self.assertNotIn("caption_entities", cleared)

    def test_case_insensitive_multipart_method(self):
        fields = {"chat_id": 100001, "method": "SENDDOCUMENT"}
        files = {"document": ("sample.txt", b"synthetic")}
        message = self.upload(self.bot + "sEnDdOcUmEnT", fields, files)
        self.assertEqual(message["document"]["file_name"], "sample.txt")
        self.upload(self.bot + "sEnDdOcUmEnT", dict(fields, method="SENDPHOTO"), files, status=400)


if __name__ == "__main__":
    unittest.main()
