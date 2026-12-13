import hashlib
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("notices", Path(__file__).with_name("native-notices.py"))
notices = importlib.util.module_from_spec(spec)
spec.loader.exec_module(notices)

class NativeNoticeTests(unittest.TestCase):
    def fixture(self, root):
        root.mkdir()
        (root / "go-toolchain").mkdir()
        (root / "module-000" / "testdata").mkdir(parents=True)
        for name, content in (("go-toolchain/LICENSE", b"go license\r\n"),
                              ("module-000/LICENSE", b"module license\n"),
                              ("module-000/testdata/COPYING", b"test corpus")):
            (root / name).write_bytes(content)
        def row(directory, name):
            raw = (root / directory / name).read_bytes()
            return {"file": name, "sha256": hashlib.sha256(raw).hexdigest(), "bytes": len(raw)}
        obj = {"compiler": "go1.test", "testdata_selected": [], "stdlib_notice_candidates": [],
               "go_toolchain": [row("go-toolchain", "LICENSE")],
               "modules": [{"path": "example.org/mod", "version": "v1.0.0", "sum": "h1:test",
                            "directory": "module-000", "candidates": [row("module-000", "LICENSE"),
                                                                     row("module-000", "testdata/COPYING")]}]}
        return obj

    def test_reviewed_bytes_only(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp) / "source"
            obj = self.fixture(root)
            digest = notices.fingerprint(obj)
            out = Path(temp) / "out"
            result = notices.stage(root, out, obj, digest)
            self.assertEqual((out / "go-toolchain__LICENSE").read_bytes(), b"go license\r\n")
            self.assertEqual((out / "module-000__LICENSE").read_bytes(), b"module license\n")
            self.assertFalse(any("testdata" in p.name for p in out.iterdir()))
            self.assertEqual(set(result), {p.name for p in out.iterdir()})
            manifest = json.loads((out / "inventory.json").read_text())
            self.assertEqual(manifest["modules"][0]["path"], "example.org/mod")

    def test_fail_closed(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp) / "source"
            obj = self.fixture(root)
            digest = notices.fingerprint(obj)
            for invalid in ("fingerprint", "selected-testdata", "changed-bytes"):
                with self.subTest(invalid=invalid):
                    copy = json.loads(json.dumps(obj))
                    expected = digest
                    if invalid == "fingerprint":
                        expected = "0" * 64
                    elif invalid == "selected-testdata":
                        copy["testdata_selected"] = [{"file": "testdata/a"}]
                    else:
                        (root / "module-000/LICENSE").write_bytes(b"changed")
                    out = Path(temp) / invalid
                    with self.assertRaises(ValueError):
                        notices.stage(root, out, copy, expected)
                    self.assertFalse(out.exists())

if __name__ == "__main__":
    unittest.main()
