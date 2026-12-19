import importlib.util
import unittest
from pathlib import Path
from unittest.mock import patch
from urllib.error import HTTPError

spec = importlib.util.spec_from_file_location(
    "prepare_release", Path(__file__).resolve().parents[1] / "scripts/prepare-engine-release.py")
release = importlib.util.module_from_spec(spec)
spec.loader.exec_module(release)


class ReleasePreparationTests(unittest.TestCase):
    def test_release_all_requires_matching_stable_versions(self):
        self.assertEqual(release.targets("release-all", "", "0.2.1", "0.2.1"), [
            {"tag": "node-v0.2.1", "mode": "publish-npm"},
            {"tag": "python-v0.2.1", "mode": "publish-pypi"}])
        for node, python in [("0.2.1", "0.2.2"), ("01.2.3", "01.2.3"),
                             ("1.2.3rc1", "1.2.3rc1")]:
            with self.assertRaises(ValueError):
                release.targets("release-all", "", node, python)

    def test_single_engine_modes_validate_tags(self):
        self.assertEqual(release.targets("stage-npm", "node-v1.2.3", "1.2.3", "1.2.3"),
                         [{"tag": "node-v1.2.3", "mode": "stage-npm"}])
        self.assertEqual(release.targets("publish-npm", "node-v1.2.3", "1.2.3", "1.2.3"),
                         [{"tag": "node-v1.2.3", "mode": "publish-npm"}])
        for mode, tag in [("publish-npm", "python-v1.2.3"), ("stage-npm", "python-v1.2.3"), ("publish-pypi", "python-v1.2.4"),
                          ("build-only", "node-v1.2.3;echo")]:
            with self.assertRaises(ValueError):
                release.targets(mode, tag, "1.2.3", "1.2.3")

    def test_conflict_is_checked_before_creating_any_tag(self):
        def api(path, token, data=None):
            if path == "git/ref/heads/main":
                return {"object": {"sha": "a" * 40}}
            if path.endswith("node-v1.2.3"):
                raise HTTPError(path, 404, "Not found", {}, None)
            if path.endswith("python-v1.2.3"):
                return {"object": {"type": "commit", "sha": "b" * 40}}
            self.fail("Unexpected write")
        with patch.object(release, "request", side_effect=api):
            with self.assertRaises(ValueError):
                release.ensure_tags(release.targets("release-all", "", "1.2.3", "1.2.3"), "a" * 40, "token")

    def test_matching_annotated_tag_is_preserved(self):
        def api(path, token, data=None):
            self.assertIsNone(data)
            if path == "git/ref/heads/main":
                return {"object": {"sha": "a" * 40}}
            if path.startswith("git/tags/"):
                return {"object": {"type": "commit", "sha": "a" * 40}}
            return {"object": {"type": "tag", "sha": "b" * 40}}
        with patch.object(release, "request", side_effect=api):
            release.ensure_tags([{"tag": "node-v1.2.3"}], "a" * 40, "token")

    def test_main_moved_rejects_tag_creation(self):
        with patch.object(release, "request", return_value={"object": {"sha": "b" * 40}}) as api:
            with self.assertRaises(ValueError):
                release.ensure_tags([{"tag": "node-v1.2.3"}], "a" * 40, "token")
            self.assertEqual(api.call_count, 1)
