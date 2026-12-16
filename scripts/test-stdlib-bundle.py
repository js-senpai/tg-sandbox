import copy
import hashlib
import importlib.util
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("notices", Path(__file__).with_name("native-notices.py"))
notices = importlib.util.module_from_spec(spec)
spec.loader.exec_module(notices)

class SelectedStdlibBundleTests(unittest.TestCase):
    def fixture(self, root):
        name = "src/vendor/golang.org/x/net/LICENSE"
        path = root / "stdlib-review" / name
        path.parent.mkdir(parents=True)
        raw = b"example notice\r\n"
        path.write_bytes(raw)
        return {"compiler": "go1.test", "testdata_selected": [], "go_toolchain": [], "modules": [],
                "stdlib_notice_candidates": [{"file": name, "sha256": hashlib.sha256(raw).hexdigest(), "bytes": len(raw)}]}

    def test_selected_notice_preserved(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp) / "source"
            obj = self.fixture(root)
            out = Path(temp) / "out"
            result = notices.stage(root, out, obj, notices.fingerprint(obj))
            name = "stdlib-review__src__vendor__golang.org__x__net__LICENSE"
            self.assertIn(name, result)
            self.assertEqual((out / name).read_bytes(), b"example notice\r\n")

    def test_candidate_changes_fail_closed(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp) / "source"
            obj = self.fixture(root)
            digest = notices.fingerprint(obj)
            for change in ("missing-field", "missing-row", "duplicate", "changed-hash", "changed-bytes"):
                with self.subTest(change=change):
                    candidate = copy.deepcopy(obj)
                    if change == "missing-field":
                        del candidate["stdlib_notice_candidates"]
                    elif change == "missing-row":
                        candidate["stdlib_notice_candidates"] = []
                    elif change == "duplicate":
                        candidate["stdlib_notice_candidates"] *= 2
                    elif change == "changed-hash":
                        candidate["stdlib_notice_candidates"][0]["sha256"] = "0" * 64
                    else:
                        (root / "stdlib-review" / obj["stdlib_notice_candidates"][0]["file"]).write_bytes(b"tampered bytes\n")
                    out = Path(temp) / change
                    with self.assertRaises((ValueError, KeyError)):
                        notices.stage(root, out, candidate, digest)
                    self.assertFalse(out.exists())

if __name__ == "__main__":
    unittest.main()
