import hashlib
import io
import tarfile
import tempfile
import unittest
import zipfile
from pathlib import Path
from package_integrity import verify_artifacts, verify_installed_binary


class IntegrityTests(unittest.TestCase):
    def fixture(self, root):
        payload = b'fixture runtime'
        for name, native in [('sdk.tgz', False), ('runtime.tgz', True)]:
            with tarfile.open(root / name, 'w:gz') as out:
                member = tarfile.TarInfo('package/bin/sandbox' if native else 'package/index.cjs')
                member.size = len(payload)
                out.addfile(member, io.BytesIO(payload))
        wheel = root / 'tg_sandbox-0.1-py3-none-linux_x86_64.whl'
        with zipfile.ZipFile(wheel, 'w') as out:
            out.writestr('tg_sandbox-0.1.data/purelib/tg_sandbox/bin/sandbox', payload)
        manifest = {'goos': 'linux', 'binary_sha256': hashlib.sha256(payload).hexdigest(),
                    'artifacts': {p.name: hashlib.sha256(p.read_bytes()).hexdigest() for p in root.iterdir()}}
        return manifest, wheel, payload

    def test_valid_archives_and_installed_binary(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            manifest, _, payload = self.fixture(root)
            verify_artifacts(root, manifest)
            installed = root / 'sandbox'
            installed.write_bytes(payload)
            installed.chmod(0o755)
            verify_installed_binary(installed, manifest)
            installed.write_bytes(b'wrong')
            with self.assertRaises(ValueError):
                verify_installed_binary(installed, manifest)

    def test_artifact_set_and_hash(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            manifest, _, _ = self.fixture(root)
            extra = root / 'unexpected.tgz'
            extra.write_bytes(b'extra')
            with self.assertRaises(ValueError):
                verify_artifacts(root, manifest)
            extra.unlink()
            (root / 'sdk.tgz').write_bytes(b'changed')
            with self.assertRaises(ValueError):
                verify_artifacts(root, manifest)

    def test_wheel_binary_mismatch_even_with_updated_archive_hash(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            manifest, wheel, _ = self.fixture(root)
            with zipfile.ZipFile(wheel, 'w') as out:
                out.writestr('tg_sandbox/bin/sandbox', b'wrong')
            manifest['artifacts'][wheel.name] = hashlib.sha256(wheel.read_bytes()).hexdigest()
            with self.assertRaises(ValueError):
                verify_artifacts(root, manifest)

    def test_duplicate_binary_locations(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            manifest, wheel, payload = self.fixture(root)
            with zipfile.ZipFile(wheel, 'a') as out:
                out.writestr('tg_sandbox/bin/sandbox', payload)
            manifest['artifacts'][wheel.name] = hashlib.sha256(wheel.read_bytes()).hexdigest()
            with self.assertRaises(ValueError):
                verify_artifacts(root, manifest)


if __name__ == '__main__':
    unittest.main()
