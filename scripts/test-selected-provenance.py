"""Review evidence is scoped to selected source packages, never the test corpus."""
import importlib.util
import hashlib
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("inventory", Path(__file__).with_name("license-inventory.py"))
inventory = importlib.util.module_from_spec(spec)
spec.loader.exec_module(inventory)

class SelectedProvenanceTests(unittest.TestCase):
    def test_stdlib_ancestors_and_deduplication(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp) / "go"
            parent = root / "src/vendor/example.org/mod"
            (parent / "a").mkdir(parents=True)
            (parent / "b").mkdir()
            (parent / "testdata").mkdir()
            (parent / "LICENSE").write_bytes(b"vendor license\r\n")
            (parent / "a" / "NOTICE").write_bytes(b"package notice")
            (parent / "testdata" / "COPYING").write_bytes(b"excluded corpus")
            graph = [{"standard": True, "import_path": "vendor/example.org/mod/" + p} for p in ("a", "b")]
            graph.append({"standard": False, "import_path": "unselected"})
            out = Path(tmp) / "evidence"
            rows = inventory.selected_stdlib_notices(root, graph, out)
            self.assertEqual({r["file"] for r in rows}, {"src/vendor/example.org/mod/LICENSE", "src/vendor/example.org/mod/a/NOTICE"})
            self.assertEqual((out / "src/vendor/example.org/mod/LICENSE").read_bytes(), b"vendor license\r\n")
            self.assertEqual(len(rows), 2)

    def test_selected_source_markers_and_hash(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            raw = b"package test\n// GNU Lesser General Public License\n// generated from musl\n"
            (root / "actual.go").write_bytes(raw)
            (root / "ignored_test.go").write_bytes(b"GPL test corpus")
            graph = [{"module": "example.org/mod", "import_path": "example.org/mod", "selected_files": ["actual.go"]}]
            rows = inventory.selected_source_provenance(root, "example.org/mod", graph)
            self.assertEqual(len(rows), 1)
            self.assertEqual(rows[0]["file"], "actual.go")
            self.assertEqual(rows[0]["sha256"], hashlib.sha256(raw).hexdigest())
            self.assertIn("gnu-license", rows[0]["markers"])
            self.assertIn("musl", rows[0]["markers"])
            self.assertNotIn("ignored_test.go", str(rows))

    def test_reject_escaped_paths(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            graph = [{"module": "example.org/mod", "import_path": "example.org/mod", "selected_files": ["../outside.go"]}]
            with self.assertRaises(ValueError):
                inventory.selected_source_provenance(root, "example.org/mod", graph)

if __name__ == "__main__":
    unittest.main()
