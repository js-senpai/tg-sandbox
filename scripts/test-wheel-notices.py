"""Exercise the native wheel notice verifier on valid and malformed archives."""
import hashlib
import importlib.util
from pathlib import Path
import tempfile
import unittest
import zipfile

spec = importlib.util.spec_from_file_location("installed_sdk", Path(__file__).with_name("test-installed-sdk.py"))
installed_sdk = importlib.util.module_from_spec(spec)
spec.loader.exec_module(installed_sdk)

class WheelNoticeTests(unittest.TestCase):
    def test_exact_installed_location_and_bytes(self):
        expected = {"inventory.json": hashlib.sha256(b"notice").hexdigest()}
        with tempfile.TemporaryDirectory() as tmp:
            wheel = Path(tmp) / "tg_sandbox-0.0.0a0-py3-none-linux_x86_64.whl"
            for prefix in ("", "tg_sandbox-0.0.0a0.data/purelib/", "tg_sandbox-0.0.0a0.data/platlib/"):
                with self.subTest(prefix=prefix):
                    with zipfile.ZipFile(wheel, "w") as archive:
                        archive.writestr(prefix + "tg_sandbox/third_party_notices/inventory.json", b"notice")
                    installed_sdk.verify_wheel_notices(wheel, expected)

    def test_missing_duplicate_wrong_location_or_bytes(self):
        expected = {"inventory.json": hashlib.sha256(b"notice").hexdigest()}
        root = "tg_sandbox/third_party_notices/inventory.json"
        with tempfile.TemporaryDirectory() as tmp:
            wheel = Path(tmp) / "tg_sandbox-0.0.0a0-py3-none-linux_x86_64.whl"
            for entries in (
                [],
                [(root, b"changed")],
                [(root, b"notice"), ("tg_sandbox-0.0.0a0.data/purelib/" + root, b"notice")],
                [("wrong-0.0.0a0.data/purelib/" + root, b"notice")],
                [("tg_sandbox-0.0.0a0.data/scripts/" + root, b"notice")],
                [(root, b"notice"), ("tg_sandbox/third_party_notices/extra.txt", b"extra")],
                [(root, b"notice"), ("tg_sandbox/third_party_notices/../extra.txt", b"extra")],
            ):
                with self.subTest(entries=entries):
                    with zipfile.ZipFile(wheel, "w") as archive:
                        for name, raw in entries:
                            archive.writestr(name, raw)
                    with self.assertRaises(AssertionError):
                        installed_sdk.verify_wheel_notices(wheel, expected)

if __name__ == "__main__":
    unittest.main()
