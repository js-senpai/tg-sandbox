import importlib.util
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("inventory", Path(__file__).with_name("license-inventory.py"))
inventory = importlib.util.module_from_spec(spec)
spec.loader.exec_module(inventory)

class InventoryTests(unittest.TestCase):
    def test_linked_metadata(self):
        self.assertEqual(inventory.dependencies("binary: go1.27.5\n\tpath\texample\n\tdep\texample.org/module\tv1.0.0\th1:checksum\n"),
                         {"example.org/module": {"version": "v1.0.0", "sum": "h1:checksum"}})
        for info in ("binary: go1.27.5", "binary:\n\tdep\texample.org/module\tv1.0.0\n",
                     "binary:\n\tdep\texample.org/module\tv1.0.0\th1:checksum\n\t=>\t../local\n"):
            with self.assertRaises(ValueError):
                inventory.dependencies(info)

    def test_package_graph_selected_files_only(self):
        raw = '{"ImportPath":"example.org/p","Dir":"/private","GoFiles":["p.go"],"TestGoFiles":["p_test.go"],"EmbedFiles":["testdata/a.txt"],"Module":{"Path":"example.org","Version":"v1.0.0"}}\n{"ImportPath":"fmt","Standard":true,"GoFiles":["print.go"]}'
        rows = inventory.package_graph(raw)
        self.assertEqual(rows[0], {"import_path": "example.org/p", "module": "example.org",
                                  "version": "v1.0.0", "standard": False,
                                  "selected_files": ["p.go", "testdata/a.txt"]})
        self.assertEqual(rows[1]["import_path"], "fmt")
        self.assertNotIn("/private", str(rows))

    def test_candidates_are_exact_bytes(self):
        with tempfile.TemporaryDirectory() as temp:
            source = Path(temp) / "src"
            source.mkdir()
            (source / "LICENSE").write_bytes(b"license\r\n")
            (source / "NOTICE.md").write_bytes(b"notice")
            (source / "source.go").write_bytes(b"not a notice")
            (source / "nested").mkdir()
            (source / "nested" / "COPYING").write_bytes(b"copying")
            dest = Path(temp) / "out"
            records = inventory.copy_candidates(source, dest, recursive=True)
            self.assertEqual({r["file"] for r in records}, {"LICENSE", "NOTICE.md", "nested/COPYING"})
            self.assertEqual((dest / "LICENSE").read_bytes(), b"license\r\n")
            self.assertFalse((dest / "source.go").exists())

    def test_symlink_candidates_are_not_copied(self):
        with tempfile.TemporaryDirectory() as temp:
            source = Path(temp) / "src"
            source.mkdir()
            target = Path(temp) / "private"
            target.write_text("not a module license")
            try:
                (source / "LICENSE").symlink_to(target)
            except OSError:
                self.skipTest("symlinks unavailable")
            self.assertEqual(inventory.copy_candidates(source, Path(temp) / "out", recursive=True), [])

if __name__ == "__main__":
    unittest.main()
